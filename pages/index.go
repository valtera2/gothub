package pages

import (
	"runtime"

	"codeberg.org/gothub/gothub/utils"
	"github.com/gofiber/fiber/v2"
)

func HandleIndex(c *fiber.Ctx) error {
	return c.Render("index", fiber.Map{
		"host":         c.Hostname(),
		"version":      utils.Version(),
		"fiberversion": fiber.Version,
		"goversion":    runtime.Version(),
	})
}
