package utils

import (
	"github.com/gocolly/colly/v2"
	"github.com/gofiber/fiber/v2"
)

type ScrapeError struct {
	Err        error
	statusCode int
}

// WatchScrapeError records the error of a failed request made by the collector.
func WatchScrapeError(sc *colly.Collector) *ScrapeError {
	scrapeErr := &ScrapeError{}
	sc.OnError(func(r *colly.Response, err error) {
		scrapeErr.Err = err
		scrapeErr.statusCode = r.StatusCode
	})
	return scrapeErr
}

// Render renders the error page: 404 with notFound if GitHub returned 404, 502 otherwise.
func (scrapeErr *ScrapeError) Render(c *fiber.Ctx, notFound string) error {
	if scrapeErr.statusCode == 404 {
		return c.Status(404).Render("error", fiber.Map{
			"branch": Branch,
			"title":  "Error",
			"error":  notFound,
		})
	}
	return c.Status(502).Render("error", fiber.Map{
		"branch": Branch,
		"title":  "Error",
		"error":  scrapeErr.Err.Error(),
	})
}
