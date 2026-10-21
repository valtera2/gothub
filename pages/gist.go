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
	"path/filepath"
	"strings"
	"time"
)

type Gist struct {
	Fullname    string
	Refname     string
	Description string
	Revision    string
	Parent      string
	Stars       string
	Forks       string
}

type GistFiles struct {
	Name     string
	File     template.HTML
	Css      template.CSS
	TooLarge bool
	Raw      string
}

func HandleGist(c *fiber.Ctx) error {
	var gistArray []Gist
	var gistFilesArray []GistFiles
	var fileErr error
	var remaining int64 = utils.MaxHighlightSize
	ctx, cancel := context.WithTimeout(c.UserContext(), 10*time.Second)
	defer cancel()

	// Scraping
	Scrape := Gist{}

	sc := colly.NewCollector(colly.AllowedDomains("gist.github.com"), colly.UserAgent(utils.UserAgent()))
	scrapeErr := utils.WatchScrapeError(sc)

	sc.OnHTML("div.gisthead", func(e *colly.HTMLElement) {
		Scrape.Refname = c.Params("user") + "/" + c.Params("gistID")
		Scrape.Fullname = c.Params("user") + "/" + e.ChildText("a[href='/"+c.Params("user")+"/"+c.Params("gistID")+"' i]")
		dl := e.ChildAttr("a[href$='.zip']", "href")
		Scrape.Revision = dl[strings.LastIndex(dl, "/")+1 : len(dl)-len(".zip")]
		Scrape.Stars = e.ChildText("li a[href*='/" + c.Params("user") + "/" + c.Params("gistID") + "/stargazers' i]")
		Scrape.Parent = e.ChildText("span.note a")
		Scrape.Forks = e.ChildText("li span.social-count")
		// I need a better way to do this
		if Scrape.Forks == "" {
			Scrape.Forks = e.ChildText("li a[href*='/" + c.Params("user") + "/" + c.Params("gistID") + "/forks' i]")
		}
	})

	sc.OnHTML("div[itemprop='about']", func(e *colly.HTMLElement) {
		Scrape.Description = e.Text
	})

	sc.OnHTML("div.repository-content.gist-content", func(e *colly.HTMLElement) {
		e.ForEach("div.file-header", func(i int, el *colly.HTMLElement) {
			if fileErr != nil {
				return
			}
			var file string
			raw := el.ChildAttr("div.file-actions a.Button", "href")
			url := "https://gist.github.com" + raw
			err := utils.ErrTooLarge
			if remaining > 0 {
				err = requests.
					URL(url).
					Handle(utils.ToStringLimit(&file, &remaining)).
					Fetch(ctx)
			}
			if errors.Is(err, utils.ErrTooLarge) {
				gistFilesArray = append(gistFilesArray, GistFiles{
					Name:     el.ChildText("strong.user-select-contain.gist-blob-name.css-truncate-target"),
					TooLarge: true,
					Raw:      "/gist" + raw,
				})
				return
			}
			if err != nil {
				fileErr = err
				return
			}

			lexer := lexers.Match(el.ChildText("strong.user-select-contain.gist-blob-name.css-truncate-target"))
			if lexer == nil {
				lexer = lexers.Fallback
			}
			formatter := htmlfmt.New(
				htmlfmt.WithClasses(true),
				htmlfmt.ClassPrefix(strings.TrimPrefix(filepath.Ext(el.ChildText("strong.user-select-contain.gist-blob-name.css-truncate-target")), ".")),
				htmlfmt.WithLineNumbers(true),
				htmlfmt.PreventSurroundingPre(false),
			)
			buf := bytes.Buffer{}
			writer := bufio.NewWriter(&buf)
			style := styles.Get("native")

			if err := utils.Highlight(writer, lexer, formatter, style, file); err != nil {
				fileErr = err
				return
			}
			cssbuf := bytes.Buffer{}
			cssw := bufio.NewWriter(&cssbuf)
			formatter.WriteCSS(cssw, style)
			cssw.Flush()
			writer.Flush()

			fileFmt := template.HTML(buf.String())
			cssFmt := template.CSS(cssbuf.String())

			gistFilesArray = append(gistFilesArray, GistFiles{
				Name: el.ChildText("strong.user-select-contain.gist-blob-name.css-truncate-target"),
				File: fileFmt,
				Css:  cssFmt,
			})
		})
	})

	sc.Visit("https://gist.github.com/" + c.Params("user") + "/" + c.Params("gistID") + "/")
	if scrapeErr.Err != nil {
		return scrapeErr.Render(c, "Gist repository "+c.Params("user")+"/"+c.Params("gistID")+" not found")
	}
	if fileErr != nil {
		return c.Status(fiber.StatusBadGateway).Render("error", fiber.Map{
			"branch": utils.Branch,
			"error":  fileErr,
		})
	}
	// Add scrape-based info to gistArray
	gistArray = append(gistArray, Scrape)

	return c.Render("gist", fiber.Map{
		"title":  "Repository " + c.Params("user") + "/" + c.Params("gistID"),
		"branch": utils.Branch,
		"gist":   gistArray,
		"files":  gistFilesArray,
	})
}
