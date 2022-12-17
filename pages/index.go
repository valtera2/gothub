package pages

import (
	"runtime/debug"

	"github.com/gofiber/fiber/v2"
)

// taken from https://git.vern.cc/pjals/bestofbot.
var Version = func() string {
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, setting := range info.Settings {
			if setting.Key == "vcs.revision" {
				return setting.Value[:8]
			}
		}
	}
	return "AGPLVIOLATION"
}()

func HandleIndex(c *fiber.Ctx) error {
	return c.Render("index", fiber.Map{
		"host":    c.Hostname(),
		"version": Version,
	})
}
