package pages

import (
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/tidwall/gjson"

	"codeberg.org/gothub/gothub/utils"
	"github.com/gocolly/colly"
	"github.com/gofiber/fiber/v2"
)

type Languages struct {
	Name    string
	Percent string
	Color   string
}

type Repo struct {
	Fullname      string
	Description   string
	Parent        string
	Stars         string
	Forks         string
	CommitsBehind string
	CommitsAhead  string
	Watchers      string
	Language      []Languages
	License       string
	DefaultBranch string
	Readme        string
	Link          string
	Tags          []string
	Branch        []string
}

type RepoFiles struct {
	Name          string
	Path          string
	Type          string
	Fullname      string
	DefaultBranch string
}

func HandleRepo(c *fiber.Ctx) error {
	var repoArray []Repo
	var repoFilesArray []RepoFiles
	var readmeOutput string
	branchExists := ""
	if strings.Count(c.Params("branch"), "")-1 > 0 {
		branchExists = "/tree/" + c.Params("branch")
	}
	repoUrl := strings.TrimSuffix(c.Params("repo"), ".git")
	resp, statusErr := http.Get("https://github.com/" + c.Params("user") + "/" + repoUrl + branchExists)
	if statusErr != nil {
		log.Println(statusErr)
	}
	if resp.StatusCode == 404 {
		// I need a better way to do this
		return c.Status(404).Render("error", fiber.Map{
			"title": "Error",
			"error": "Repository " + c.Params("user") + "/" + repoUrl + branchExists + " not found",
		})
	}
	// Scraping
	Scrape := Repo{}

	UserAgent, ok := os.LookupEnv("GOTHUB_USER_AGENT")
	if !ok {
		UserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/110.0.0.0 Safari/537.36"
	}

	sc := colly.NewCollector(colly.AllowedDomains("github.com"), colly.UserAgent(UserAgent))
	Scrape.Fullname = c.Params("user") + "/" + repoUrl
	sc.OnHTML("div[data-selector='repos-split-pane-content']", func(e *colly.HTMLElement) {
		Scrape.Description = e.ChildText("p.f4")
		Scrape.Link = e.ChildAttr("span.css-truncate a.text-bold", "href")
		Scrape.License = e.ChildText("a[data-analytics-event*='{\"category\":\"Repository Overview\",\"action\":\"click\",\"label\":\"location:sidebar;file:license\"}']")
		if Scrape.License == "" {
			Scrape.License = strings.Replace(e.ChildText("div[data-component='PageLayout.Pane'] summary.Link--muted"), " found", "", 1)
		}
		Scrape.DefaultBranch = e.ChildText("#ref-picker-repos-header-ref-selector")
		e.ForEach("a.topic-tag", func(i int, el *colly.HTMLElement) {
			Scrape.Tags = append(Scrape.Tags, strings.TrimSpace(el.Text))
		})
	})
	sc.OnHTML("div.Box-body div.d-flex div span", func(e *colly.HTMLElement) {
		Scrape.CommitsBehind = strings.TrimSuffix(e.ChildText("a[data-analytics-event*='Behind Compare']"), " commits behind")
		Scrape.CommitsAhead = strings.TrimSuffix(e.ChildText("a[data-analytics-event*='Ahead Compare']"), " commits ahead")
	})
	sc.OnHTML("div#readme", func(e *colly.HTMLElement) {
		Scrape.Readme = e.ChildText("a[href='#readme']")
	})

	// jq '.props.initialPayload.overview.overviewFiles[]|select(.tabName == "README").richText'
	sc.OnHTML("react-app script[data-target]", func(e *colly.HTMLElement) {
		jsonMess := e.Text

		route := gjson.Get(jsonMess, "payload.codeViewRepoRoute")
		if !route.Exists() {
			route = gjson.Get(jsonMess, "payload.codeViewTreeRoute")
		}

		if about := gjson.Get(jsonMess, "payload.sidebarAbout"); about.Exists() {
			Scrape.Stars = about.Get("stargazerCount").String()
			Scrape.Watchers = about.Get("watcherCount").String()
			Scrape.Forks = about.Get("forksCount").String()
		}

		result := route.Get("overview.overviewFiles")
		result.ForEach(func(i, e gjson.Result) bool {
			if e.Get("tabName").Str == "README" {
				unsanitizedOutput := e.Get("richText").Str
				readmeOutput = strings.Replace(strings.Replace(strings.Replace(strings.Replace(strings.Replace(string(utils.UGCPolicy().SanitizeBytes([]byte(unsanitizedOutput))), "https://github.com", "", -1), "user-content-", "", -1), "https://camo.githubusercontent.com", "/camo", -1), "https://raw.githubusercontent.com", "/raw", -1), "https://user-images.githubusercontent.com", "/user-images", -1)
				return false
			}
			return true // keep iterating
		})
		result = route.Get("tree.items")
		//jq '.props.initialPayload.tree.items'
		result.ForEach(func(i, e gjson.Result) bool {
			var FileType string
			if e.Get("contentType").Str == "directory" {
				FileType = "dir"
			} else {
				FileType = "file"
			}

			repoFilesArray = append(repoFilesArray, RepoFiles{
				Name:          e.Get("name").Str,
				Path:          e.Get("path").Str,
				Type:          FileType,
				DefaultBranch: gjson.Get(jsonMess, "payload.codeViewLayoutRoute.repo.defaultBranch").Str,
				Fullname:      Scrape.Fullname,
			})

			return true //keep iterating
		})
	})

	sc.OnHTML("div.BorderGrid-cell ul.list-style-none", func(e *colly.HTMLElement) {
		e.ForEach("li.d-inline .d-inline-flex", func(i int, el *colly.HTMLElement) {
			var lang Languages
			lang.Name = el.ChildText("span.text-bold")
			lang.Percent = el.ChildText("span:contains('%')")
			lang.Color = strings.ReplaceAll(strings.ReplaceAll(el.ChildAttr("svg", "style"), "color:", ""), ";", "")
			Scrape.Language = append(Scrape.Language, lang)
		})
	})
	sc.OnHTML("div#repository-container-header", func(e *colly.HTMLElement) {
		Scrape.Parent = e.ChildText("span.text-small a")
	})
	sc.Visit("https://github.com/" + c.Params("user") + "/" + repoUrl + branchExists)

	// Add scrape-based info to repoArray
	repoArray = append(repoArray, Scrape)
	return c.Render("repo", fiber.Map{
		"title":  c.Params("user") + "/" + repoUrl + branchExists,
		"branch": utils.Branch,
		"repo":   repoArray,
		"files":  repoFilesArray,
		"readme": readmeOutput,
	})
}
