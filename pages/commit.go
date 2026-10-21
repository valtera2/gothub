package pages

import (
	"bufio"
	"bytes"
	"codeberg.org/gothub/gothub/utils"
	"context"
	"errors"
	htmlfmt "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
	"github.com/carlmjohnson/requests"
	"github.com/gocolly/colly/v2"
	"github.com/gofiber/fiber/v2"
	"html/template"
	"regexp"
	"strings"
	"time"
)

type Commit struct {
	CommitName          string
	CommitDesc          string
	CommitHashShortened string
	CommitHash          string
	CommitDate          string
	Commiter            []string
	CommitToBranch      string
	PreviousCommit      string
	Additions           int64
	Deletions           int64
	ChangedFiles        int64
	FullName            string
}

func HandleCommit(c *fiber.Ctx) error {
	var commitArray []Commit
	ctx, cancel := context.WithTimeout(c.UserContext(), 10*time.Second)
	defer cancel()

	// Scraping
	Scrape := Commit{CommitHash: c.Params("commit")}
	sc := colly.NewCollector(colly.AllowedDomains("github.com"), colly.UserAgent(utils.UserAgent()))
	scrapeErr := utils.WatchScrapeError(sc)
	sc.OnHTML("div.commit", func(e *colly.HTMLElement) {
		Scrape.CommitName = e.ChildText("div.commit-title")
		Scrape.CommitDesc = e.ChildText("div.commit-desc pre")
		Scrape.CommitHashShortened = e.ChildText("div.text-lg-right span.m-0 span.sha")
		Scrape.PreviousCommit = e.ChildText("div.text-lg-right span.ml-0 a.sha")
		Scrape.CommitDate = e.ChildText("div.flex-self-start relative-time")
		Scrape.CommitToBranch = e.ChildText("ul.branches-list li.branch a")
		e.ForEach("div.flex-self-start .commit-author", func(i int, el *colly.HTMLElement) {
			Scrape.Commiter = append(Scrape.Commiter, strings.TrimPrefix(el.Attr("title"), "View all commits by "))
		})
	})
	Scrape.FullName = c.Params("user") + "/" + c.Params("repo")
	sc.Visit("https://github.com/" + c.Params("user") + "/" + c.Params("repo") + "/commit/" + c.Params("commit") + "/")
	if scrapeErr.Err != nil {
		return scrapeErr.Render(c, "Commit "+c.Params("commit")+" not found")
	}
	if len(Scrape.PreviousCommit) > 7 {
		Minus := len(Scrape.PreviousCommit) - 7
		Scrape.PreviousCommit = Scrape.PreviousCommit[:len(Scrape.PreviousCommit)-Minus]
	}
	// Add scrape-based info to commitArray
	commitArray = append(commitArray, Scrape)

	var file string
	var remaining int64 = utils.MaxHighlightSize
	url := "https://github.com/" + c.Params("user") + "/" + c.Params("repo") + "/commit/" + c.Params("commit") + ".patch"
	err := requests.
		URL(url).
		Handle(utils.ToStringLimit(&file, &remaining)).
		Fetch(ctx)
	if errors.Is(err, utils.ErrTooLarge) {
		return c.Render("commit", fiber.Map{
			"branch":   utils.Branch,
			"title":    "Commit " + Scrape.CommitName + " | " + c.Params("user") + "/" + c.Params("repo"),
			"commit":   commitArray,
			"tooLarge": true,
		})
	}
	if err != nil {
		status := fiber.StatusBadGateway
		if requests.HasStatusErr(err, fiber.StatusNotFound) {
			status = fiber.StatusNotFound
		}
		return c.Status(status).Render("error", fiber.Map{
			"branch": utils.Branch,
			"error":  err,
		})
	}
	re := regexp.MustCompile("\\A(?s).*?---(?-s).*\\n")
	file = re.ReplaceAllString(file, "---\n")
	lexer := lexers.Match("something.diff")
	if lexer == nil {
		lexer = lexers.Fallback
	}
	formatter := htmlfmt.New(
		htmlfmt.WithClasses(true),
		htmlfmt.WithLineNumbers(true),
		htmlfmt.PreventSurroundingPre(false),
	)

	buf := bytes.Buffer{}
	writer := bufio.NewWriter(&buf)
	style := styles.Get("native")
	if err := utils.Highlight(writer, lexer, formatter, style, file); err != nil {
		return c.Status(500).Render("error", fiber.Map{
			"branch": utils.Branch,
			"error":  err,
		})
	}

	cssbuf := bytes.Buffer{}
	cssw := bufio.NewWriter(&cssbuf)
	formatter.WriteCSS(cssw, style)
	writer.Flush()
	cssw.Flush()

	return c.Render("commit", fiber.Map{
		"branch": utils.Branch,
		"title":  "Commit " + Scrape.CommitName + " | " + c.Params("user") + "/" + c.Params("repo"),
		"commit": commitArray,
		"file":   template.HTML(buf.String()),
		"css":    template.CSS(cssbuf.String()),
	})
}
