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

func ReleasesView(c *fiber.Ctx) error {
	var releaseList []Release

	branchExists := ""
	if strings.Count(c.Params("branch"), "")-1 > 0 {
		branchExists = "/tree/" + c.Params("branch")
	}
	repoUrl := strings.TrimSuffix(c.Params("repo"), ".git")
	resp, statusErr := http.Get("https://github.com/" + c.Params("user") + "/" + repoUrl + "/releases")
	if statusErr != nil {
		log.Println(statusErr)
	}
	if resp.StatusCode == 404 {
		// I need a better way to do this
		return c.Status(404).Render("error", fiber.Map{
			"title": "Error",
			"error": "Releases for " + c.Params("user") + "/" + repoUrl + branchExists + " not found",
		})
	}

	// Scraping

	UserAgent, ok := os.LookupEnv("GOTHUB_USER_AGENT")
	if !ok {
		UserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/110.0.0.0 Safari/537.36"
	}

	sc := colly.NewCollector(colly.AllowedDomains("github.com"), colly.UserAgent(UserAgent))

	sc.OnHTML("div[class='d-flex flex-column flex-md-row tmp-my-5 flex-justify-center']", func(e *colly.HTMLElement) {
		release := Release{}

		release.Name = e.ChildText(".Link--primary")
		release.Link = e.ChildAttr(".Link--primary", "href")
		dateString := e.ChildAttr("div.mb-2.f4.tmp-mr-3.tmp-mr-md-0.col-12.tmp-pt-1.tmp-pt-sm-0 relative-time", "datetime")
		parsedDate, parsedDateError := time.Parse(time.RFC3339, dateString)
		if parsedDateError == nil {
			release.ReleasedOn = parsedDate.Local().Format("2 Jan 2006 15:04:05 MST")
		}
		release.ReleasedBy = e.ChildText("img.avatar + a")

		release.Tree = e.ChildAttr("a[href*='/"+c.Params("user")+"/"+c.Params("repo")+"/tree/']", "href")
		release.Commit = e.ChildAttr("a[href*='/"+c.Params("user")+"/"+c.Params("repo")+"/commit/']", "href")
		release.Type = e.ChildText("[data-pjax='#repo-content-pjax-container'] .Label--large")

		// Not sure if there's a quicker/nicer way to get this html
		Content, _ := e.DOM.Find(".Box-body div[class='markdown-body tmp-my-3']").First().Html()

		// Run content through html sanitizer. Link replacement based off `release.go`.
		sanitised := strings.Replace(strings.Replace(strings.Replace(strings.Replace(string(utils.UGCPolicy().SanitizeBytes([]byte(Content))), "https://github.com", "", -1), "user-content-", "", -1), "https://camo.githubusercontent.com", "/camo", -1), "https://raw.githubusercontent.com", "/raw", -1)

		release.ReleaseContent = sanitised

		// Scrape assets from the fragment page
		sc2 := colly.NewCollector(colly.AllowedDomains("github.com"), colly.UserAgent(UserAgent))
		sc2.OnHTML("ul", func(e *colly.HTMLElement) {
			e.ForEach("li", func(i int, el *colly.HTMLElement) {
				assetNameSpans := strings.Split(el.ChildText("a span"), "(")
				assetName := el.ChildText("a span")
				if len(assetNameSpans) == 2 {
					assetName = assetNameSpans[0] + " (" + assetNameSpans[1]
				}
				release.Assets = append(release.Assets, Assets{
					Name: assetName,
					Link: el.ChildAttr("a", "href"),
					Size: el.ChildText(".Box-row > :last-child > :nth-child(2)"),
				})
			})
		})

		sc2.Visit("https://github.com/" + c.Params("user") + "/" + c.Params("repo") + "/releases/expanded_assets/" + strings.TrimPrefix(release.Name, c.Params("repo")+" v"))

		release.AssetCount = e.ChildText("details summary span.Counter")

		release.TotalReactions = strings.TrimSuffix(e.ChildText("div.comment-reactions div.color-fg-muted"), " people reacted")
		e.ForEach("ul li", func(i int, el *colly.HTMLElement) {
			contributor := strings.TrimPrefix(el.ChildAttr("img.avatar", "alt"), "@")
			if contributor != "" {
				release.Contributors = append(release.Contributors, contributor)
			}
		})
		e.ForEach("div.js-comment-reactions-options button", func(i int, el *colly.HTMLElement) {
			release.Reactions = append(release.Reactions, Reactions{
				Name:  el.ChildText("g-emoji"),
				Count: el.ChildText("span.js-discussion-reaction-group-count"),
			})
		})

		releaseList = append(releaseList, release)

	})

	sc.Visit("https://github.com/" + c.Params("user") + "/" + repoUrl + "/releases")

	return c.Render("releases", fiber.Map{
		"title":    "Releases for " + c.Params("user") + "/" + repoUrl,
		"path":     c.Params("user") + "/" + repoUrl + "/releases",
		"releases": releaseList,
	})
}