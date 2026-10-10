package pages

import (
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"codeberg.org/gothub/gothub/utils"
	"github.com/gocolly/colly"
	"github.com/gofiber/fiber/v2"
)

type Release struct {
	Name           string
	Link           string
	ReleasedOn     string
	ReleasedBy     string
	ReleasedByLink string
	CommitSince    string
	Tree           string
	Commit         string
	ReleaseContent string
	Type           string
	Contributors   []string
	AssetCount     string
	Assets         []Assets
	TotalReactions string
	Reactions      []Reactions
}
type Assets struct {
	Name string
	Link string
	Size string
}
type Reactions struct {
	Name  string
	Count string
}

func ReleaseView(c *fiber.Ctx) error {
	var releaseArray []Release

	resp, statusErr := http.Get("https://github.com/" + c.Params("user") + "/" + c.Params("repo") + "/releases/" + c.Params("release"))
	if statusErr != nil {
		log.Println(statusErr)
	}
	if resp.StatusCode == 404 {
		// I need a better way to do this
		return c.Status(404).Render("error", fiber.Map{
			"title": "Error",
			"error": "Release" + c.Params("release") + "not found",
		})
	}

	// Scraping
	Scrape := Release{}

	UserAgent, ok := os.LookupEnv("GOTHUB_USER_AGENT")
	if !ok {
		UserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/110.0.0.0 Safari/537.36"
	}

	sc := colly.NewCollector(colly.AllowedDomains("github.com"), colly.UserAgent(UserAgent))
	sc.OnHTML("div.Box-body", func(e *colly.HTMLElement) {
		Scrape.ReleasedBy = e.ChildText("a.text-bold")
		Scrape.ReleasedByLink = userLink(e.ChildAttr("a.text-bold", "href"))
		dateString := e.ChildAttr("relative-time", "datetime")
		parsedDate, parsedDateError := time.Parse(time.RFC3339, dateString)
		if parsedDateError == nil {
			Scrape.ReleasedOn = parsedDate.Local().Format("2 Jan 2006 15:04:05 MST")
		}
		Scrape.CommitSince = strings.TrimSuffix(e.ChildText("div[data-turbo-frame] a[href*='/"+c.Params("user")+"/"+c.Params("repo")+"/compare/']"), " commits")
		Scrape.Tree = e.ChildAttr("a[href*='/"+c.Params("user")+"/"+c.Params("repo")+"/tree/']", "href")
		Scrape.Commit = e.ChildAttr("a[href*='/"+c.Params("user")+"/"+c.Params("repo")+"/commit/']", "href")
	})
	sc.OnHTML("div.flex-1 span.Label--large", func(e *colly.HTMLElement) {
		Scrape.Type = e.Text
	})
	sc.OnHTML("div.Box-body div.markdown-body", func(e *colly.HTMLElement) {
		Content, _ := e.DOM.Html()
		Scrape.ReleaseContent = strings.Replace(strings.Replace(strings.Replace(strings.Replace(string(utils.UGCPolicy().SanitizeBytes([]byte(Content))), "https://github.com", "", -1), "user-content-", "", -1), "https://camo.githubusercontent.com", "/camo", -1), "https://raw.githubusercontent.com", "/raw", -1)
	})
	// Check if the release notes are in <pre> form if it isn't markdown
	if Scrape.ReleaseContent == "" {
		sc.OnHTML("div.Box-body > pre", func(e *colly.HTMLElement) {
			Content, _ := e.DOM.Html()
			Scrape.ReleaseContent = "<pre>" + strings.Replace(strings.Replace(strings.Replace(strings.Replace(string(utils.UGCPolicy().SanitizeBytes([]byte(Content))), "https://github.com", "", -1), "user-content-", "", -1), "https://camo.githubusercontent.com", "/camo", -1), "https://raw.githubusercontent.com", "/raw", -1) + "</pre>"
		})
	}
	sc.OnHTML("div.Box-footer", func(e *colly.HTMLElement) {
		Scrape.AssetCount = e.ChildText("details summary span.Counter")
		Scrape.TotalReactions = strings.TrimSuffix(e.ChildText("div.comment-reactions div.color-fg-muted"), " people reacted")
		e.ForEach("ul li", func(i int, el *colly.HTMLElement) {
			contributor := strings.TrimPrefix(el.ChildAttr("a img", "alt"), "@")
			if contributor != "" {
				Scrape.Contributors = append(Scrape.Contributors, contributor)
			}
		})
		e.ForEach("div.js-comment-reactions-options button", func(i int, el *colly.HTMLElement) {
			Scrape.Reactions = append(Scrape.Reactions, Reactions{
				Name:  el.ChildText("g-emoji"),
				Count: el.ChildText("span.js-discussion-reaction-group-count"),
			})
		})
	})
	sc.Visit("https://github.com/" + c.Params("user") + "/" + c.Params("repo") + "/releases/" + c.Params("release"))
	// Scrape assets from the fragment page
	sc2 := colly.NewCollector(colly.AllowedDomains("github.com"), colly.UserAgent(UserAgent))
	sc2.OnHTML("ul", func(e *colly.HTMLElement) {
		e.ForEach("li", func(i int, el *colly.HTMLElement) {
			Scrape.Assets = append(Scrape.Assets, Assets{
				Name: el.ChildText("a span"),
				Link: el.ChildAttr("a", "href"),
				Size: el.ChildText(".Box-row > :last-child > :nth-child(2)"),
			})
		})
	})
	sc2.Visit("https://github.com/" + c.Params("user") + "/" + c.Params("repo") + "/releases/expanded_assets/" + c.Params("release"))

	// Set name of release
	Scrape.Name = c.Params("release")

	// Add scrape-based info to releaseArray
	releaseArray = append(releaseArray, Scrape)

	return c.Render("release", fiber.Map{
		"title":   "Release " + c.Params("release") + " for " + c.Params("user") + "/" + c.Params("repo"),
		"release": releaseArray,
	})
}

// Bots release under /apps/<name>, which GotHub has no page for.
func userLink(href string) string {
	if strings.HasPrefix(href, "/apps/") {
		return ""
	}
	return href
}
