package pages

import (
	"github.com/gocolly/colly"
	"github.com/gofiber/fiber/v2"
	"log"
	"net/http"
	"os"
)

type Gist struct {
	Fullname      string
	Refname       string
	Description   string
	DownloadLink  string
	Parent        string
	Stars         string
	Forks         string
	Language      []string
	License       string
	DefaultBranch string
	Readme        string
}

type GistFiles struct {
	Name string
}

func HandleGist(c *fiber.Ctx) error {
	var gistArray []Gist
	var gistFilesArray []GistFiles

	resp, statusErr := http.Get("https://gists.github.com/" + c.Params("user") + "/" + c.Params("repo"))
	if statusErr != nil {
		log.Println(statusErr)
	}
	if resp.StatusCode == 404 {
		// I need a better way to do this
		return c.Status(404).Render("error", fiber.Map{
			"title": "Error",
			"error": "Repository " + c.Params("user") + "/" + c.Params("repo") + " not found",
		})
	}

	// Scraping
	Scrape := Gist{}

	UserAgent, ok := os.LookupEnv("GOTHUB_USER_AGENT")
	if !ok {
		UserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/110.0.0.0 Safari/537.36"
	}

	sc := colly.NewCollector(colly.AllowedDomains("gist.github.com"), colly.UserAgent(UserAgent))

	sc.OnHTML("div.gisthead", func(e *colly.HTMLElement) {
		Scrape.Refname = c.Params("user") + "/" + c.Params("repo")
		Scrape.Fullname = c.Params("user") + "/" + e.ChildText("a[href='/"+c.Params("user")+"/"+c.Params("repo")+"' i]")
		Scrape.DownloadLink = e.ChildAttr("a[href$='.zip']", "href")
		Scrape.Stars = e.ChildText("ul li a:first")
		Scrape.Stars = e.ChildText("li a[href*='/" + c.Params("user") + "/" + c.Params("repo") + "/stargazers' i]")
		Scrape.Parent = e.ChildText("span.note a")
		Scrape.Forks = e.ChildText("li span.social-count")
		// I need a better way to do this
		if Scrape.Forks == "" {
			Scrape.Forks = e.ChildText("li a[href*='/" + c.Params("user") + "/" + c.Params("repo") + "/forks' i]")
		}
	})

	sc.OnHTML("div[itemprop='about']", func(e *colly.HTMLElement) {
		Scrape.Description = e.Text
	})

	sc.OnHTML("div.repository-content.gist-content", func(e *colly.HTMLElement) {
		e.ForEach("strong.user-select-contain.gist-blob-name.css-truncate-target", func(i int, el *colly.HTMLElement) {
			gistFilesArray = append(gistFilesArray, GistFiles{
				Name: el.Text,
			})
		})
	})

	sc.Visit("https://gist.github.com/" + c.Params("user") + "/" + c.Params("repo") + "/")
	// Add scrape-based info to gistArray
	gistArray = append(gistArray, Scrape)

	return c.Render("gist", fiber.Map{
		"title": "Repository " + c.Params("user") + "/" + c.Params("repo"),
		"gist":  gistArray,
		"files": gistFilesArray,
	})
}
