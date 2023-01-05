package serve

import (
	"bufio"
	"bytes"
	"context"
	"html/template"
	"log"
	"os"
	"runtime"
	"runtime/debug"
	"time"

	"codeberg.org/gothub/gothub/pages"
	"github.com/carlmjohnson/requests"

	htmlfmt "github.com/alecthomas/chroma/v2/formatters/html"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/alecthomas/chroma/v2/styles"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cache"
	"github.com/gofiber/fiber/v2/middleware/compress"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/proxy"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/template/html"
)

func Serve() {
	engine := html.New("./views", ".html")

	engine.AddFunc(
		// add unescape function
		"unescape", func(s string) template.HTML {
			return template.HTML(s)
		},
	)

	app := fiber.New(fiber.Config{
		Views:   engine,
		Prefork: false,
		AppName: "GotHub",
		// fucked up way to fix rate limits
		EnableTrustedProxyCheck: true,
		TrustedProxies:          []string{"0.0.0.0/0"},
		ProxyHeader:             fiber.HeaderXForwardedFor,
		ErrorHandler: func(ctx *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError

			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}

			err = ctx.Status(code).Render("error", fiber.Map{
				"error": err,
			})
			if err != nil {
				return ctx.Status(fiber.StatusInternalServerError).SendString("Internal Server Error")
			}

			return nil
		},
	})

	app.Use(cache.New(cache.Config{
		Expiration: 5 * time.Minute,
	}))

	app.Get("/", pages.HandleIndex)

	app.Use(compress.New(compress.Config{
		Level: compress.LevelBestSpeed, // 1
	}))

	app.Use(recover.New())

	ratelimiter := limiter.New(limiter.Config{
		Max:        5,
		Expiration: 5 * time.Minute,
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(429).Render("ratelimit_gt", fiber.Map{
				"Title": "Rate limit exceeded",
			})
		},
	})

	app.Static("/css", "./public/css")
	app.Static("/fonts", "./public/fonts")
	app.Static("/robots.txt", "./public/robots.txt")
	app.Static("/favicon.ico", "./public/assets/favicon.ico")
	app.Static("/logo.svg", "./public/assets/logo.svg")
	app.Get("/explore", ratelimiter, pages.HandleExplore)
	app.Get("/:user", ratelimiter, pages.HandleUser)
	app.Get("/avatar/:id", func(c *fiber.Ctx) error {
		url := "https://avatars.githubusercontent.com/u/" + c.Params("id") + "?v=4"
		if err := proxy.Do(c, url); err != nil {
			return err
		}
		// Remove Server header from response
		c.Response().Header.Del(fiber.HeaderServer)
		return nil
	})
	app.Get("/:user/:repo", ratelimiter, pages.HandleRepo)
	app.Get("/file/:user/:repo/:branch/:file", func(c *fiber.Ctx) error {
		var file string
		url := "https://raw.githubusercontent.com/" + c.Params("user") + "/" + c.Params("repo") + "/" + c.Params("branch") + "/" + c.Params("file")
		err := requests.
			URL(url).
			ToString(&file).
			Fetch(context.Background())
		if err != nil {
			return c.Status(404).Render("error", fiber.Map{
				"error": err,
			})
		}

		lexer := lexers.Match(c.Params("file"))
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

		tokens, err := lexer.Tokenise(nil, file)
		if err != nil {
			return c.Status(500).Render("error", fiber.Map{
				"error": err,
			})
		}
		formatter.Format(writer, style, tokens)

		cssbuf := bytes.Buffer{}
		cssw := bufio.NewWriter(&cssbuf)
		formatter.WriteCSS(cssw, style)

		writer.Flush()
		cssw.Flush()

		return c.Render("file", fiber.Map{
			"file":     template.HTML(buf.String()),
			"css":      template.CSS(cssbuf.String()),
			"fullname": c.Params("user") + "/" + c.Params("repo"),
			"name":     c.Params("file"),
			"branch":   c.Params("branch"),
		})
	})
	app.Get("/download/:user/:repo/:branch", ratelimiter, func(c *fiber.Ctx) error {
		url := "https://github.com/" + c.Params("user") + "/" + c.Params("repo") + "/archive/" + c.Params("branch") + ".zip"
		if err := proxy.Do(c, url); err != nil {
			return err
		}
		// Remove Server header from response
		c.Response().Header.Del(fiber.HeaderServer)
		return nil
	})
	app.Get("/raw/:user/:repo/:branch/:file", ratelimiter, func(c *fiber.Ctx) error {
		url := "https://raw.githubusercontent.com/" + c.Params("user") + "/" + c.Params("repo") + "/" + c.Params("branch") + "/" + c.Params("file")
		if err := proxy.Do(c, url); err != nil {
			return err
		}
		// Remove Server header from response
		c.Response().Header.Del(fiber.HeaderServer)
		return nil
	})

	api := app.Group("/api")
	v1 := api.Group("/v1")
	v1.Get("/version", func(c *fiber.Ctx) error {
		// taken from https://git.vern.cc/pjals/bestofbot.
		var Version = func() string {
			if info, ok := debug.ReadBuildInfo(); ok {
				for _, setting := range info.Settings {
					if setting.Key == "vcs.revision" {
						return setting.Value[:8]
					}
				}
			}
			return "unknown"
		}()
		return c.JSON(fiber.Map{
			"version":      Version,
			"fiberversion": fiber.Version,
			"goversion":    runtime.Version(),
		})
	})

	val, ok := os.LookupEnv("GOTHUB_PORT")
	if !ok {
		val = "3000"
	} else {
		log.Println("Using port from env variable")
	}
	log.Fatal(app.Listen(":" + val))
}
