package pages

import (
	"log"
	"net/http"
	"os"
	"strings"
	"fmt"
	"github.com/gocolly/colly"
	"github.com/gofiber/fiber/v2"
)

type Release2 struct {
	Name           string
	Description    string
	Link           string
	Type           string
	Files          []Assets
	Contributors   []string
	AssetCount     string
	TotalReactions string
	Reactions      []Reactions
}

/*
type Release struct {
	ReleasedOn     string
	ReleasedBy     string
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
}*/


func ReleasesView(c *fiber.Ctx) error {
	var releaseList []Release2
	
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
	sc.OnHTML("div[class='d-flex flex-column flex-md-row my-5 flex-justify-center']", func(e *colly.HTMLElement) {
		fmt.Println("Found release?")
		release := Release2{}
		release.Name = e.ChildText("div[data-pjax='#repo-content-pjax-container'] span[class='f1 text-bold d-inline mr-3'] a")
		release.Link = e.ChildAttr("div[data-pjax='#repo-content-pjax-container'] span[class='f1 text-bold d-inline mr-3'] a", "href")
	
		release.Type = e.ChildText("div[data-pjax='#repo-content-pjax-container'] .Label--large")
		
		release.Description = e.ChildText(".Box-body div[class='markdown-body my-3']")
		
		// Scrape assets from the fragment page
		sc2 := colly.NewCollector(colly.AllowedDomains("github.com"), colly.UserAgent(UserAgent))
		sc2.OnHTML("ul", func(e *colly.HTMLElement) {
			e.ForEach("li", func(i int, el *colly.HTMLElement) {
				release.Files = append(release.Files, Assets{
					Name: el.ChildText("div.col-lg-9 a span"),
					Link: el.ChildAttr("div.col-lg-9 a", "href"),
					Size: el.ChildText("div.pl-1 span.text-sm-left"),
				})
			})
		})
		
		sc2.Visit("https://github.com/" + c.Params("user") + "/" + c.Params("repo") + "/releases/expanded_assets/" + release.Name)
				
		release.AssetCount = e.ChildText("details summary span.Counter")
		
		release.TotalReactions = strings.TrimSuffix(e.ChildText("div.comment-reactions div.color-fg-muted"), " people reacted")
		e.ForEach("ul li", func(i int, el *colly.HTMLElement) {
			release.Contributors = append(release.Contributors, strings.TrimPrefix(el.ChildAttr("a img", "alt"), "@"))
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
	
	fmt.Println(releaseList)
	return c.Render("releases", fiber.Map{
		"title":  "Releases for " + c.Params("user") + "/" + repoUrl,
		"path": c.Params("user") + "/" + repoUrl + "/releases",
		"releases": releaseList,
	})
}
