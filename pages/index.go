package pages

import (
	"os"
	"runtime"

	"codeberg.org/gothub/gothub/utils"
	"github.com/gofiber/fiber/v2"
)

func HandleIndex(c *fiber.Ctx) error {
	return c.Render("index", fiber.Map{
		"host":         c.Hostname(),
		"branch":       utils.Branch,
		"version":      utils.Version(),
		"fiberversion": fiber.Version,
		"goversion":    runtime.Version(),
		"setupstatus":  os.Getenv("GOTHUB_SETUP_COMPLETE"),
	})
}
