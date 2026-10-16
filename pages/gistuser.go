package pages

import (
	"strconv"
	"strings"

	"codeberg.org/gothub/gothub/utils"
	"github.com/gocolly/colly/v2"
	"github.com/gofiber/fiber/v2"
)

type GistSnippet struct {
	Link        string
	Name        string
	Description string
}

type GistPagination struct {
	Label string
	Link  string
}

// HandleGistUser handles the user's gists page.
func HandleGistUser(c *fiber.Ctx) error {
	var gistList []GistSnippet
	var paginationList []GistPagination

	// Scraping
	sc := colly.NewCollector(colly.AllowedDomains("gist.github.com"), colly.UserAgent(utils.UserAgent()))
	scrapeErr := utils.WatchScrapeError(sc)

	sc.OnHTML("div.gist-snippet-meta", func(e *colly.HTMLElement) {
		gistList = append(gistList, GistSnippet{
			Link:        "/gist" + e.ChildAttr("a:has(strong.css-truncate-target)", "href"),
			Name:        e.ChildText("strong.css-truncate-target"),
			Description: e.ChildText("span.f6.color-fg-muted"),
		})
	})

	sc.OnHTML("div.pagination a", func(e *colly.HTMLElement) {
		paginationList = append(paginationList, GistPagination{
			Label: e.Text,
			Link:  "/gist" + strings.TrimPrefix(e.Attr("href"), "https://gist.github.com"),
		})
	})

	sc.Visit("https://gist.github.com/" + c.Params("user") + "?page=" + strconv.Itoa(c.QueryInt("page", 1)))
	if scrapeErr.Err != nil {
		return scrapeErr.Render(c, "User "+c.Params("user")+" not found")
	}

	return c.Render("gistuser", fiber.Map{
		"title":      c.Params("user") + "'s gists",
		"branch":     utils.Branch,
		"user":       c.Params("user"),
		"gists":      gistList,
		"pagination": paginationList,
	})
}
