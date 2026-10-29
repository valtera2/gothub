package pages

import (
	"net/url"
	"strconv"
	"strings"

	"codeberg.org/gothub/gothub/utils"
	"github.com/gocolly/colly/v2"
	"github.com/gofiber/fiber/v2"
	"github.com/tidwall/gjson"
)

type IssueLabel struct {
	Name  string
	Color string
}

type IssueItem struct {
	Number   int64
	Title    string
	Open     bool
	Merged   bool
	Draft    bool
	Author   string
	Created  string
	Comments int64
	Labels   []IssueLabel
}

type IssueComment struct {
	Author    string
	Action    string
	Path      string
	Created   string
	Body      string
	Minimized bool
}

func issueLabels(labels gjson.Result) []IssueLabel {
	var out []IssueLabel
	labels.ForEach(func(_, l gjson.Result) bool {
		out = append(out, IssueLabel{Name: l.Get("name").Str, Color: l.Get("color").Str})
		return true
	})
	return out
}

func issueAuthor(author gjson.Result) string {
	// Pull requests in the issue list only have displayLogin
	for _, key := range []string{"login", "displayLogin"} {
		if login := author.Get(key).Str; login != "" {
			return login
		}
	}
	return "ghost"
}

func issueDate(ts string) string {
	date, _, _ := strings.Cut(ts, "T")
	return date
}

// With these headers GitHub returns only the page's embedded JSON, a fraction of the HTML
func requestJSON(sc *colly.Collector) {
	sc.OnRequest(func(r *colly.Request) {
		r.Headers.Set("Accept", "application/json")
		r.Headers.Set("X-Requested-With", "XMLHttpRequest")
	})
}

func HandleIssues(c *fiber.Ctx) error {
	return handleIssueList(c, false)
}

// HandlePulls lists pull requests through the issue search, which returns
// them in the same shape
func HandlePulls(c *fiber.Ctx) error {
	return handleIssueList(c, true)
}

func handleIssueList(c *fiber.Ctx, pulls bool) error {
	fullname := c.Params("user") + "/" + c.Params("repo")
	name, list, item, typeTerm, field := "Issues", "issues", "issues", "is:issue", "issue"
	if pulls {
		name, list, item, typeTerm, field = "Pull requests", "pulls", "pull", "is:pr", "pullRequest"
	}
	query := c.Query("q", "state:open")
	page := c.QueryInt("page", 1)
	if page < 1 {
		page = 1
	}

	var issues []IssueItem
	var totalCount int64
	var totalPages int
	var found bool

	sc := colly.NewCollector(colly.AllowedDomains("github.com"), colly.UserAgent(utils.UserAgent()))
	scrapeErr := utils.WatchScrapeError(sc)
	requestJSON(sc)
	sc.OnResponse(func(r *colly.Response) {
		route := gjson.GetBytes(r.Body, "payload.issuesIndexContentRoute")
		found = route.Exists()
		totalCount = route.Get("pageInfo.totalCount").Int()
		totalPages = int(route.Get("pageInfo.totalPages").Int())
		route.Get("results.#." + field).ForEach(func(_, i gjson.Result) bool {
			state := i.Get("state").Str
			issues = append(issues, IssueItem{
				Number:   i.Get("number").Int(),
				Title:    i.Get("title").Str,
				Open:     strings.HasSuffix(state, "_OPEN"),
				Merged:   strings.HasSuffix(state, "_MERGED"),
				Draft:    i.Get("isDraft").Bool(),
				Author:   issueAuthor(i.Get("author")),
				Created:  issueDate(i.Get("createdAt").Str),
				Comments: i.Get("commentCount").Int(),
				Labels:   issueLabels(i.Get("labels")),
			})
			return true
		})
	})

	// Issues and pull requests have their own lists. GitHub ORs type
	// qualifiers (is:issue with is:pr, type:pr or -is:issue), so the list's
	// own one must be the only one.
	terms := []string{typeTerm}
	for _, term := range strings.Fields(query) {
		switch strings.TrimPrefix(term, "-") {
		case "is:issue", "is:pr", "type:issue", "type:pr":
		default:
			terms = append(terms, term)
		}
	}
	params := url.Values{"q": {strings.Join(terms, " ")}, "page": {strconv.Itoa(page)}}
	sc.Visit("https://github.com/" + fullname + "/issues?" + params.Encode())
	if scrapeErr.Err != nil {
		return scrapeErr.Render(c, "Repository "+fullname+" not found")
	}
	if !found {
		return c.Status(502).Render("error", fiber.Map{
			"branch": utils.Branch,
			"title":  "Error",
			"error":  "Unexpected response from GitHub",
		})
	}

	pageLink := func(p int) string {
		return "/" + fullname + "/" + list + "?" + url.Values{"q": {query}, "page": {strconv.Itoa(p)}}.Encode()
	}
	var prev, next string
	if page > 1 {
		prev = pageLink(page - 1)
	}
	if page < totalPages {
		next = pageLink(page + 1)
	}

	return c.Render("issues", fiber.Map{
		"title":      name + " | " + fullname,
		"branch":     utils.Branch,
		"fullname":   fullname,
		"name":       name,
		"list":       list,
		"item":       item,
		"query":      query,
		"issues":     issues,
		"totalCount": totalCount,
		"page":       page,
		"totalPages": totalPages,
		"prev":       prev,
		"next":       next,
	})
}

func HandleIssue(c *fiber.Ctx) error {
	fullname := c.Params("user") + "/" + c.Params("repo")
	number := c.Params("number")

	var issue gjson.Result
	var pull bool

	sc := colly.NewCollector(colly.AllowedDomains("github.com"), colly.UserAgent(utils.UserAgent()))
	scrapeErr := utils.WatchScrapeError(sc)
	requestJSON(sc)
	sc.OnResponse(func(r *colly.Response) {
		// GitHub redirects the issue URL of a pull request to the pull request
		pull = strings.HasSuffix(r.Request.URL.Path, "/pull/"+number)
		issue = gjson.GetBytes(r.Body, "payload.issueViewerRoute.data.repository.issue")
	})

	sc.Visit("https://github.com/" + fullname + "/issues/" + number)
	if scrapeErr.Err != nil {
		return scrapeErr.Render(c, "Issue #"+number+" not found")
	}
	if pull {
		return c.Redirect("/" + fullname + "/pull/" + number)
	}
	if !issue.Exists() {
		return c.Status(502).Render("error", fiber.Map{
			"branch": utils.Branch,
			"title":  "Error",
			"error":  "Unexpected response from GitHub",
		})
	}

	var comments []IssueComment
	seen := map[string]bool{}
	addComments := func(edges gjson.Result) {
		edges.ForEach(func(_, edge gjson.Result) bool {
			node := edge.Get("node")
			id := node.Get("id").Str
			if seen[id] {
				return true
			}
			seen[id] = true
			if node.Get("__typename").Str == "IssueComment" {
				comments = append(comments, IssueComment{
					Author:    issueAuthor(node.Get("author")),
					Action:    "commented",
					Created:   issueDate(node.Get("createdAt").Str),
					Body:      utils.SanitizeHTML(node.Get("bodyHTML").Str),
					Minimized: node.Get("isMinimized").Bool(),
				})
			}
			return true
		})
	}
	// The page embeds only the first and last ~15 timeline items, and the two
	// lists overlap when the issue has fewer than ~30
	addComments(issue.Get("timelineItems.edges"))
	hiddenAt := len(comments)
	addComments(issue.Get("backTimelineItems.edges"))
	hidden := max(0, int(issue.Get("timelineItems.totalCount").Int())-len(seen))

	return c.Render("issue", fiber.Map{
		"title":    issue.Get("title").Str + " · Issue #" + number + " | " + fullname,
		"branch":   utils.Branch,
		"fullname": fullname,
		"number":   number,
		"github":   "https://github.com/" + fullname + "/issues/" + number,
		"issue": IssueItem{
			Title:   issue.Get("title").Str,
			Open:    issue.Get("state").Str == "OPEN",
			Author:  issueAuthor(issue.Get("author")),
			Created: issueDate(issue.Get("createdAt").Str),
			Labels:  issueLabels(issue.Get("labels.edges.#.node")),
		},
		"body":          utils.SanitizeHTML(issue.Get("bodyHTML").Str),
		"comments":      comments[:hiddenAt],
		"hidden":        hidden,
		"laterComments": comments[hiddenAt:],
	})
}
