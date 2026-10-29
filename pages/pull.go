package pages

import (
	"fmt"
	"strings"

	"codeberg.org/gothub/gothub/utils"
	"github.com/gocolly/colly/v2"
	"github.com/gofiber/fiber/v2"
	"github.com/tidwall/gjson"
)

type PullInfo struct {
	Base    string
	Head    string
	Commits int64
}

// pullComment reads a comment from the pull request page. Comments hidden as
// spam or off-topic have neither author nor body for logged out viewers.
func pullComment(e *colly.HTMLElement) IssueComment {
	body := e.DOM.Find(".comment-body")
	html, _ := body.Html()
	return IssueComment{
		Author:    strings.TrimSpace(e.DOM.Find("a.author").First().Text()),
		Action:    "commented",
		Created:   issueDate(e.ChildAttr("relative-time", "datetime")),
		Body:      utils.SanitizeHTML(html),
		Minimized: body.Length() == 0,
	}
}

func HandlePull(c *fiber.Ctx) error {
	fullname := c.Params("user") + "/" + c.Params("repo")
	number := c.Params("number")

	var pull gjson.Result
	var issue bool
	var body string
	var labels []IssueLabel
	var comments, laterComments []IssueComment
	var hidden int
	timeline := &comments

	// Unlike the issue page, requestJSON would return no conversation here
	sc := colly.NewCollector(colly.AllowedDomains("github.com"), colly.UserAgent(utils.UserAgent()))
	scrapeErr := utils.WatchScrapeError(sc)
	sc.OnResponse(func(r *colly.Response) {
		// GitHub redirects the pull request URL of an issue to the issue
		issue = strings.HasSuffix(r.Request.URL.Path, "/issues/"+number)
	})
	sc.OnHTML(`react-app script[data-target="react-app.embeddedData"]`, func(e *colly.HTMLElement) {
		pull = gjson.Get(e.Text, "payload.pullRequestsLayoutRoute.pullRequest")
	})
	sc.OnHTML(`rails-partial[data-partial-name="pullRequestsConversationsRoute.Body"] .comment-body`, func(e *colly.HTMLElement) {
		html, _ := e.DOM.Html()
		body = utils.SanitizeHTML(html)
	})
	sc.OnHTML("div.js-issue-labels a.IssueLabel", func(e *colly.HTMLElement) {
		var r, g, b int
		fmt.Sscanf(e.Attr("style"), "--label-r:%d;--label-g:%d;--label-b:%d;", &r, &g, &b)
		labels = append(labels, IssueLabel{Name: e.Attr("data-name"), Color: fmt.Sprintf("%02x%02x%02x", r, g, b)})
	})
	// One selector keeps the timeline in page order. Like the issue page, it
	// has only the first and last items, with the count of hidden ones between.
	// The inner review summary reuses the review's id.
	sc.OnHTML(`div.timeline-comment-group[id^="issuecomment-"], div.js-comment[id^="pullrequestreview-"]:not(.timeline-comment-group), #js-progressive-timeline-item-container > form.ajax-pagination-form`, func(e *colly.HTMLElement) {
		if e.Name == "form" {
			fmt.Sscan(strings.ReplaceAll(e.Text, ",", ""), &hidden)
			timeline = &laterComments
			return
		}
		if strings.HasPrefix(e.Attr("id"), "issuecomment-") {
			*timeline = append(*timeline, pullComment(e))
			return
		}
		action := "reviewed"
		header := e.DOM.Find(".TimelineItem-body").First().Text()
		if strings.Contains(header, "approved these changes") {
			action = "approved these changes"
		} else if strings.Contains(header, "requested changes") {
			action = "requested changes"
		}
		summary, _ := e.DOM.Find(`div.timeline-comment-group[id^="pullrequestreview-"] .comment-body`).Html()
		*timeline = append(*timeline, IssueComment{
			Author:  strings.TrimSpace(e.DOM.Find("a.author").First().Text()),
			Action:  action,
			Created: issueDate(e.ChildAttr("relative-time", "datetime")),
			Body:    utils.SanitizeHTML(summary),
		})
		// Resolved threads come without their comments
		e.ForEach("review-thread-collapsible", func(_ int, thread *colly.HTMLElement) {
			path := strings.TrimSpace(thread.DOM.Find("a.text-mono").First().Text())
			thread.ForEach(`div.timeline-comment-group[id^="discussion_r"]`, func(_ int, el *colly.HTMLElement) {
				comment := pullComment(el)
				comment.Path = path
				*timeline = append(*timeline, comment)
			})
		})
	})

	sc.Visit("https://github.com/" + fullname + "/pull/" + number)
	if scrapeErr.Err != nil {
		return scrapeErr.Render(c, "Pull request #"+number+" not found")
	}
	if issue {
		return c.Redirect("/" + fullname + "/issues/" + number)
	}
	if !pull.Exists() {
		return c.Status(502).Render("error", fiber.Map{
			"branch": utils.Branch,
			"title":  "Error",
			"error":  "Unexpected response from GitHub",
		})
	}

	head := pull.Get("headBranch").Str
	// Empty when the fork was deleted
	if owner := pull.Get("headRepositoryOwnerLogin").Str; owner != "" {
		head = owner + ":" + head
	}
	state := pull.Get("state").Str

	return c.Render("issue", fiber.Map{
		"title":    pull.Get("title").Str + " · Pull Request #" + number + " | " + fullname,
		"branch":   utils.Branch,
		"fullname": fullname,
		"number":   number,
		"github":   "https://github.com/" + fullname + "/pull/" + number,
		"issue": IssueItem{
			Title:   pull.Get("title").Str,
			Open:    state == "OPEN",
			Merged:  state == "MERGED",
			Draft:   state == "DRAFT",
			Author:  issueAuthor(pull.Get("author")),
			Created: issueDate(pull.Get("createdTime").Str),
			Labels:  labels,
		},
		"pull": PullInfo{
			Base:    pull.Get("baseBranch").Str,
			Head:    head,
			Commits: pull.Get("commitsCount").Int(),
		},
		"body":          body,
		"comments":      comments,
		"hidden":        hidden,
		"laterComments": laterComments,
	})
}
