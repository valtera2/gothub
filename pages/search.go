package pages

import (
	"log"
	"net/http"
	"os"
	"strings"
	"strconv"
	"fmt"
	//"github.com/tidwall/gjson"
	"codeberg.org/gothub/gothub/utils"
	"github.com/gocolly/colly"
	"github.com/gofiber/fiber/v2"
)

type Search struct {
	NumberOpen string
	NumberClosed string
	Query string
	SearchResults []IssuePR
}

type IssuePR struct {
	Type string
	Status string
	Title string
	Id int
	Message string
	Tags []Tag
	Links []IssuePRLink
	Assignees []Assignee
	CommentCount string
}

type Assignee struct {
	Name string
	FilterLink string
}
type IssuePRLink struct {
	Label string
	Url string
}

type Tag struct {
	Name string
	Description string
	FilterLink string
	Color string
}

func HandleSearch(c *fiber.Ctx) error {
	
	for k, v := range c.AllParams() {
		fmt.Println("k: ", k, "; value: ", v)
	}
	
	param := c.Query("q")
	fmt.Println(param)
 
	fmt.Printf("#%v", c.OriginalURL())
	resp, statusErr := http.Get("https://github.com/" + c.Params("user") + "/" + c.Params("repo") + "/issues" + c.Params("+"))
	if statusErr != nil {
		log.Println(statusErr)
	}
	if resp.StatusCode == 404 {
		// I need a better way to do this
		return c.Status(404).Render("error", fiber.Map{
			"title": "Error",
			"error": "Repository " + c.Params("user") + "/" + c.Params("repo") + "issues/" + c.Params("+") + " not found",
		})
	}
	
	UserAgent, ok := os.LookupEnv("GOTHUB_USER_AGENT")
	if !ok {
		UserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/110.0.0.0 Safari/537.36"
	}

	sc := colly.NewCollector(colly.AllowedDomains("github.com"), colly.UserAgent(UserAgent))
	
	
	var searchArray []Search
	var Scrape = Search{}
	
	sc.OnHTML("div#js-issues-toolbar a[data-ga-click='Issues, Table state, Open']", func(e *colly.HTMLElement) {
		Scrape.NumberOpen = e.Text
	})
	sc.OnHTML("div#js-issues-toolbar a[data-ga-click='Issues, Table state, Closed']", func(e *colly.HTMLElement) {
		Scrape.NumberClosed = e.Text
	})
	
	sc.OnHTML("div[aria-label='Issues'] div", func(e *colly.HTMLElement) {
		e.ForEach("div[id^=issue_]", func(i int, issueContainer *colly.HTMLElement) {
			var issuePR = IssuePR{}
			
			// Get Id
			var s = strings.TrimPrefix(issueContainer.Attr("id"), "issue_")
			i, err := strconv.Atoi(s)
			if err == nil {
				issuePR.Id = i
			}
			
			// Get type
			issueContainer.ForEach("a[id$=link]", func(i int, l *colly.HTMLElement) {
				fmt.Println(i)
				if(l.Attr("data-hovercard-type") == "issue"){
					issuePR.Type = "issue"
				}else{
					issuePR.Type = "pull"
				}
				issuePR.Title = l.Text
			})
			
			// Get status and linked Issue/PRs
			issueContainer.ForEach("span[class*='tooltipped']", func(i int, t *colly.HTMLElement) {
				if(i == 0){
					issuePR.Status = t.Attr("aria-label")
				} else if (i == 1){
					var aria = t.Attr("aria-label")
					if strings.Contains(aria, "pull request") || strings.Contains(aria, "issue"){
						var link = IssuePRLink{}
						link.Label = aria
						t.ForEach("a", func(i int, u *colly.HTMLElement){
							link.Url = strings.Replace(u.Attr("href"), "https://github.com", "", 1)
						})
						issuePR.Links = append(issuePR.Links, link)
					}
				}
			})
			
			// Get comment count
			issueContainer.ForEach("div[class*='hide-sm'] span[class*='ml-2'] > a[class='Link--muted']", func(i int, t *colly.HTMLElement) {
				issuePR.CommentCount = t.Attr("aria-label")
			})
			
			// Get message.
			issueContainer.ForEach("span[class='opened-by']", func(i int, m *colly.HTMLElement){
				html, _ := m.DOM.Html()
				var message = strings.Replace(strings.Replace(strings.Replace(strings.Replace(strings.Replace(string(utils.UGCPolicy().SanitizeBytes([]byte(html))), "https://github.com", "", -1), "user-content-", "", -1), "https://camo.githubusercontent.com", "/camo", -1), "https://raw.githubusercontent.com", "/raw", -1), "https://user-images.githubusercontent.com", "/user-images", -1)
				issuePR.Message = message
			})
			
			// Get tags
			issueContainer.ForEach("span[class='lh-default d-block d-md-inline'] a", func(i int, m *colly.HTMLElement){
				var tag = Tag{}
				tag.Name = m.Text
				issuePR.Tags = append(issuePR.Tags, tag)
			})
			issueContainer.ForEach("span[class='lh-default d-block d-md-inline'] tool-tip", func(i int, m *colly.HTMLElement){
				issuePR.Tags[i].FilterLink = strings.Replace(m.Attr("href"), "https://github.com", "", 1)
				issuePR.Tags[i].Description = m.Text
			})
			
			// get assignees
			issueContainer.ForEach("a[class*=avatar]", func(i int, a *colly.HTMLElement){
				var assignee = Assignee{}
				assignee.FilterLink = strings.Replace(a.Attr("href"), "https://github.com", "", 1)
				issuePR.Assignees = append(issuePR.Assignees, assignee)
			})
			issueContainer.ForEach("a[class*=avatar] img", func(i int, a *colly.HTMLElement){
				issuePR.Assignees[i].Name = a.Attr("alt")
			})
			
			Scrape.SearchResults = append(Scrape.SearchResults, issuePR)
		})
	})
	
	sc.Visit("https://github.com/" + c.Params("user") + "/" + c.Params("repo") + "/issues/" + c.Params("+"))
	
	searchArray = append(searchArray, Scrape)
	return c.Render("search", fiber.Map{
		"title":      c.Params("+") + " | " + c.Params("user") + "/" + c.Params("repo"),
		"fullname":   c.Params("user") + "/" + c.Params("repo"),
		"search":     searchArray,
	})
}
