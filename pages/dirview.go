package pages

import (
	"bytes"
	"context"
	"log"
	"net/http"
	"os"
	"strings"

	"codeberg.org/gothub/gothub/utils"
	"github.com/bytesparadise/libasciidoc"
	"github.com/bytesparadise/libasciidoc/pkg/configuration"
	"github.com/carlmjohnson/requests"
	"github.com/gocolly/colly"
	"github.com/gofiber/fiber/v2"
	rst "github.com/hhatto/gorst"
	"github.com/honmaple/org-golang"
	"github.com/m4tty/cajun"
	"github.com/sirupsen/logrus"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer/html"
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
		Scrape.Readme = e.ChildText("a[href='#readme']")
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
	ext := strings.TrimPrefix(strings.ToLower(Scrape.Readme), "readme.")
	var mightBeUnsafe []byte
	if ext == "md" || ext == "markdown" || ext == "mdown" || ext == "mkdn" {
		md := goldmark.New(
			goldmark.WithExtensions(extension.GFM),
			goldmark.WithParserOptions(
				parser.WithAutoHeadingID(),
			),
			goldmark.WithRendererOptions(
				html.WithHardWraps(),
				html.WithXHTML(),
			),
		)
		var buf bytes.Buffer
		if err := md.Convert([]byte(readmee), &buf); err != nil {
			log.Println(err)
		}
		mightBeUnsafe = []byte(buf.String())
	} else if ext == "org" {
		readmeReader := strings.NewReader(readmee)
		readme := org.HTML(readmeReader)
		mightBeUnsafe = []byte(readme)
	} else if ext == "creole" {
		output, _ := cajun.Transform(readmee)
		mightBeUnsafe = []byte(output)
	} else if ext == "rst" {
		readmeReader := strings.NewReader(readmee)
		readmeWriter := &strings.Builder{}
		p := rst.NewParser(nil)
		p.ReStructuredText(readmeReader, rst.ToHTML(readmeWriter))
		mightBeUnsafe = []byte(readmeWriter.String())
	} else if ext == "asciidoc" || ext == "adoc" || ext == "asc" {
		readmeReader := strings.NewReader(readmee)
		readmeWriter := &strings.Builder{}
		logrus.SetLevel(logrus.ErrorLevel)
		adocconfig := configuration.NewConfiguration(
			configuration.WithBackEnd("html5"),
			configuration.WithHeaderFooter(false))
		libasciidoc.Convert(readmeReader, readmeWriter, adocconfig)
		mightBeUnsafe = []byte(readmeWriter.String())
	} else {
		var readme string
		if Scrape.Readme == "" {
			readme = ""
		} else {
			readme = "<pre>\n" + readmee + "\n</pre>"
		}
		mightBeUnsafe = []byte(readme)
	}
	// Trust Nobody
	readmeOutput := utils.UGCPolicy().SanitizeBytes(mightBeUnsafe)

	return c.Render("dir", fiber.Map{
		"title":  "Directory " + c.Params("+") + " | " + c.Params("user") + "/" + c.Params("repo"),
		"dir":    dirArray,
		"files":  dirFilesArray,
		"readme": string(readmeOutput),
	})
}
