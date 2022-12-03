package pages

import "github.com/gofiber/fiber/v2"

var Version = "unknown"

func HandleIndex(c *fiber.Ctx) error {
	return c.Render("index", fiber.Map{
		"host":    c.Hostname(),
		"version": Version,
	})
}
