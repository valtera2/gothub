package pages

import (
	"codeberg.org/gothub/gothub/utils"
	"context"
	"github.com/carlmjohnson/requests"
	"github.com/gocolly/colly"
	"github.com/gofiber/fiber/v2"
	"github.com/gomarkdown/markdown"
	"log"
	"net/http"
	"os"
)

type Dir struct {
	Readme   string
	Fullname string
	DirName  string
	Branch   string
}

type DirFiles struct {
	Name     string
	Path     string
	Type     string
	Branch   string
	Fullname string
	DirName  string
}

func DirView(c *fiber.Ctx) error {
	var dirArray []Dir
	var dirFilesArray []DirFiles

	resp, statusErr := http.Get("https://github.com/" + c.Params("user") + "/" + c.Params("repo") + "/tree/" + c.Params("branch") + "/" + c.Params("+"))
	if statusErr != nil {
		log.Println(statusErr)
	}
	if resp.StatusCode == 404 {
		// I need a better way to do this
		return c.Status(404).Render("error", fiber.Map{
			"title": "Error",
			"error": "Directory" + c.Params("+") + "not found",
		})
	}

	// Scraping
	Scrape := Dir{}
	Scrape.Fullname = c.Params("user") + "/" + c.Params("repo")
	Scrape.DirName = c.Params("+")
	Scrape.Branch = c.Params("branch")

	UserAgent, ok := os.LookupEnv("GOTHUB_USER_AGENT")
	if !ok {
		UserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/110.0.0.0 Safari/537.36"
	}

	sc := colly.NewCollector(colly.AllowedDomains("github.com"), colly.UserAgent(UserAgent))
	sc.OnHTML("div#readme", func(e *colly.HTMLElement) {
		Scrape.Readme = e.ChildText("a[href*='#readme']")
	})
	sc.OnHTML("div.js-details-container div.Details-content--hidden-not-important", func(e *colly.HTMLElement) {
		e.ForEach("div.js-navigation-item", func(i int, el *colly.HTMLElement) {
			var FileType string
			if el.ChildAttr("div.flex-shrink-0 svg", "aria-label") == "Directory" {
				FileType = "dir"
			} else {
				FileType = "file"
			}
			if el.ChildText("div.flex-auto span.d-block a.js-navigation-open") != "" {
				dirFilesArray = append(dirFilesArray, DirFiles{
					Name:     el.ChildText("div.flex-auto span.d-block a.js-navigation-open"),
					Path:     el.ChildText("div.flex-auto span.d-block a.js-navigation-open"),
					Type:     FileType,
					Fullname: Scrape.Fullname,
					DirName:  Scrape.DirName,
					Branch:   Scrape.Branch,
				})
			}
		})
	})
	sc.Visit("https://github.com/" + c.Params("user") + "/" + c.Params("repo") + "/tree/" + c.Params("branch") + "/" + c.Params("+"))
	// Add scrape-based info to dirArray
	dirArray = append(dirArray, Scrape)

	// README
	var readmee string
	err := requests.
		URL("https://raw.githubusercontent.com/" + c.Params("user") + "/" + c.Params("repo") + "/" + c.Params("branch") + "/" + c.Params("+") + "/" + Scrape.Readme).
		ToString(&readmee).
		Fetch(context.Background())
	if err != nil {
		readmee = ""
		log.Println(err)
	}
	mightBeUnsafe := markdown.ToHTML([]byte(readmee), nil, nil)
	// Trust Nobody
	readmeOutput := utils.UGCPolicy().SanitizeBytes(mightBeUnsafe)

	return c.Render("dir", fiber.Map{
		"title":  "Directory " + c.Params("+") + " | " + c.Params("user") + "/" + c.Params("repo"),
		"dir":    dirArray,
		"files":  dirFilesArray,
		"readme": string(readmeOutput),
	})
}
