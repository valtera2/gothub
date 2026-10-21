package pages

import (
	"bufio"
	"bytes"
	"codeberg.org/gothub/gothub/utils"
	"context"
	"errors"
	htmlfmt "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"
	"github.com/carlmjohnson/requests"
	"github.com/gofiber/fiber/v2"
	"html/template"
	"path/filepath"
	"time"
)

// FileView is the file view page
func FileView(c *fiber.Ctx) error {
	ext := filepath.Ext(c.Params("+"))
	// Make an issue for other formats thanks
	if ext == ".jpeg" || ext == ".jpg" || ext == ".png" || ext == ".svg" || ext == ".gif" || ext == ".webp" {
		return c.Render("file", fiber.Map{
			"title":      c.Params("+") + " | " + c.Params("user") + "/" + c.Params("repo"),
			"branch":     utils.Branch,
			"fullname":   c.Params("user") + "/" + c.Params("repo"),
			"name":       c.Params("+"),
			"fileBranch": c.Params("branch"),
			"type":       "img",
		})
	}

	var file string
	var remaining int64 = utils.MaxHighlightSize
	ctx, cancel := context.WithTimeout(c.UserContext(), 10*time.Second)
	defer cancel()
	url := "https://raw.githubusercontent.com/" + c.Params("user") + "/" + c.Params("repo") + "/" + c.Params("branch") + "/" + c.Params("+")
	err := requests.
		URL(url).
		Handle(utils.ToStringLimit(&file, &remaining)).
		Fetch(ctx)
	if err != nil {
		if errors.Is(err, utils.ErrTooLarge) {
			return c.Render("file", fiber.Map{
				"title":      c.Params("+") + " | " + c.Params("user") + "/" + c.Params("repo"),
				"branch":     utils.Branch,
				"fullname":   c.Params("user") + "/" + c.Params("repo"),
				"name":       c.Params("+"),
				"fileBranch": c.Params("branch"),
				"tooLarge":   true,
			})
		}
		if requests.HasStatusErr(err, 404) {
			return c.Redirect("/" + c.Params("user") + "/" + c.Params("repo") + "/tree/" + c.Params("branch") + "/" + c.Params("+"))
		}
		return c.Status(fiber.StatusBadGateway).Render("error", fiber.Map{
			"branch": utils.Branch,
			"error":  err,
		})
	}

	lexer := lexers.Match(c.Params("+"))
	if lexer == nil {
		lexer = lexers.Fallback
	}

	formatter := htmlfmt.New(
		htmlfmt.WithClasses(true),
		htmlfmt.WithLineNumbers(true),
		htmlfmt.PreventSurroundingPre(false),
	)

	buf := bytes.Buffer{}
	writer := bufio.NewWriter(&buf)
	style := styles.Get("native")

	if err := utils.Highlight(writer, lexer, formatter, style, file); err != nil {
		return c.Status(500).Render("error", fiber.Map{
			"branch": utils.Branch,
			"error":  err,
		})
	}

	cssbuf := bytes.Buffer{}
	cssw := bufio.NewWriter(&cssbuf)
	formatter.WriteCSS(cssw, style)

	writer.Flush()
	cssw.Flush()
	return c.Render("file", fiber.Map{
		"title":      c.Params("+") + " | " + c.Params("user") + "/" + c.Params("repo"),
		"branch":     utils.Branch,
		"file":       template.HTML(buf.String()),
		"css":        template.CSS(cssbuf.String()),
		"fullname":   c.Params("user") + "/" + c.Params("repo"),
		"name":       c.Params("+"),
		"fileBranch": c.Params("branch"),
		"type":       "code",
	})
}
