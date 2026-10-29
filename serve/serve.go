package serve

import (
	"html/template"
	"log"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"

	"codeberg.org/gothub/gothub/pages"
	"codeberg.org/gothub/gothub/utils"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cache"
	"github.com/gofiber/fiber/v2/middleware/compress"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	//	For debugging purposes
	//	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/template/html/v2"

	_ "github.com/joho/godotenv/autoload"
)

func Serve(port string) {
	engine := html.New("./views", ".html")

	engine.AddFunc(
		// Add unescape function. This is needed to render HTML from Markdown.
		"unescape", func(s string) template.HTML {
			return template.HTML(s)
		},
	)

	app := fiber.New(fiber.Config{
		Views:   engine,
		Prefork: false,
		AppName: "GotHub",
		// kind of screwed up way to fix rate limits
		EnableTrustedProxyCheck: true,
		TrustedProxies:          []string{"0.0.0.0/0"},
		ProxyHeader:             fiber.HeaderXForwardedFor,
		ErrorHandler: func(ctx *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError

			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}
			link := strings.TrimPrefix(err.Error(), "Cannot GET ")
			err = ctx.Status(code).Render("error", fiber.Map{
				"error":  err,
				"link":   link,
				"branch": utils.Branch,
			})
			if err != nil {
				return ctx.Status(fiber.StatusInternalServerError).SendString("Internal Server Error")
			}

			return nil
		},
	})

	app.Use(compress.New(compress.Config{
		Level: compress.LevelBestSpeed, // 1
	}))

	proxying, ok := os.LookupEnv("GOTHUB_PROXYING_ENABLED")
	if !ok {
		proxying = "true"
	}
	// add global headers
	app.Use(func(c *fiber.Ctx) error {
		c.Set("X-Frame-Options", "SAMEORIGIN")
		c.Set("X-XSS-Protection", "1; mode=block")
		c.Set("X-Content-Type-Options", "nosniff")
		c.Set("Referrer-Policy", "no-referrer")
		if proxying == "true" {
			c.Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self'; script-src 'self'; frame-ancestors 'self'; form-action 'self'; base-uri 'self'; connect-src 'self';")
		} else {
			c.Set("Content-Security-Policy", "default-src 'self' https://camo.githubusercontent.com https://avatars.githubusercontent.com https://user-images.githubusercontent.com https://github.com https://raw.githubusercontent.com https://gist.github.com; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: https://raw.githubusercontent.com https://github.githubassets.com https://user-images.githubusercontent.com https://private-user-images.githubusercontent.com https://camo.githubusercontent.com https://avatars.githubusercontent.com https://gist.github.com; font-src 'self'; connect-src 'self' https://user-images.githubusercontent.com https://camo.githubusercontent.com https://avatars.githubusercontent.com https://github.com https://raw.githubusercontent.com https://gist.github.com; frame-ancestors 'self'; form-action 'self'; base-uri 'self'")
		}
		c.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains; preload")

		return c.Next()
	})

	var cacheMaxBytes uint
	if val := os.Getenv("GOTHUB_CACHE_MAX_SIZE_MB"); val != "" {
		mb, err := strconv.Atoi(val)
		if err != nil || mb < 0 {
			log.Fatalf("invalid GOTHUB_CACHE_MAX_SIZE_MB %q", val)
		}
		cacheMaxBytes = uint(mb) * 1024 * 1024
	}
	app.Use(cache.New(cache.Config{
		Expiration: 5 * time.Minute,
		// Keep Location on cached redirects
		StoreResponseHeaders: true,
		// Search, paging and image signatures live in the query string
		KeyGenerator: func(c *fiber.Ctx) string {
			return strings.Clone(c.OriginalURL())
		},
		Next: func(c *fiber.Ctx) bool {
			// Body() would read a stream into memory
			if c.Response().StatusCode() >= fiber.StatusInternalServerError || c.Response().IsBodyStream() {
				return true
			}
			// Other pages ignore the query string, so a copy per query would
			// only let anyone fill the cache
			switch c.Route().Path {
			case "/:user/:repo/issues", "/:user/:repo/pulls", "/gist/:user", "/private-user-images/+":
				return false
			}
			return len(c.Request().URI().QueryString()) > 0
		},
		MaxBytes: cacheMaxBytes,
	}))
	// For debugging purposes
	// app.Use(logger.New(logger.Config{
	// 	Format: "[${ip}]:${port} ${status} - ${method} ${path} ${queryParams}\n",
	// }))

	app.Use(recover.New())

	ratelimiter := limiter.New(limiter.Config{
		Max:        5,
		Expiration: 5 * time.Minute,
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(429).Render("ratelimit_gt", fiber.Map{
				"Title":  "Rate limit exceeded",
				"branch": utils.Branch,
			})
		},
	})

	staticConfig := fiber.Static{
		Compress: true,
		// Cache-Control: max-age=31536000
		MaxAge: 31536000,
	}

	app.Get("/", pages.HandleIndex)
	app.Static("/css", "./public/css", staticConfig)
	app.Static("/robots.txt", "./public/robots.txt", staticConfig)
	app.Static("/favicon.ico", "./public/assets/favicon.ico", staticConfig)
	app.Static("/logo.svg", "./public/assets/logo.svg", staticConfig)
	app.Get("/about", pages.HandleAbout)
	app.Get("/explore", ratelimiter, pages.HandleExplore)
	app.Get("/:user.png", func(c *fiber.Ctx) error {
		url := "https://avatars.githubusercontent.com/" + c.Params("user")
		if proxying == "true" {
			return utils.ProxyRequest(c, url)
		}
		return c.Redirect(url)
	})
	app.Get("/:user", pages.HandleUser)
	app.Get("/avatar/:id", func(c *fiber.Ctx) error {
		if proxying == "true" {
			return utils.ProxyRequest(c, "https://avatars.githubusercontent.com/u/"+c.Params("id")+"?v=4")
		} else {
			c.Redirect("https://avatars.githubusercontent.com/u/" + c.Params("id") + "?v=4")
			return nil
		}
	})
	app.Get("/emoji/+", func(c *fiber.Ctx) error {
		url := "https://github.githubassets.com/images/icons/emoji/" + c.Params("+")
		if proxying == "true" {
			return utils.ProxyRequest(c, url)
		}
		return c.Redirect(url)
	})
	app.Get("/user-images/:id/:img", func(c *fiber.Ctx) error {
		if proxying == "true" {
			return utils.ProxyRequest(c, "https://user-images.githubusercontent.com/"+c.Params("id")+"/"+c.Params("img")+"?v=4")
		} else {
			c.Redirect("https://user-images.githubusercontent.com/" + c.Params("id") + "/" + c.Params("img") + "?v=4")
			return nil
		}
	})
	// Issue attachments, signed for a few minutes
	app.Get("/private-user-images/+", func(c *fiber.Ctx) error {
		url := "https://private-user-images.githubusercontent.com/" + c.Params("+") + "?" + string(c.Request().URI().QueryString())
		if proxying == "true" {
			return utils.ProxyRequest(c, url)
		}
		return c.Redirect(url)
	})
	app.Get("/user-attachments/+", func(c *fiber.Ctx) error {
		url := "https://github.com/user-attachments/" + c.Params("+")
		if proxying == "true" {
			return utils.ProxyAttachment(c, url)
		}
		return c.Redirect(url)
	})
	app.Get("/gist/:user", pages.HandleGistUser)
	app.Get("/:user/:repo", pages.HandleRepo)
	app.Get("/:user/:repo/commit/:commit", pages.HandleCommit)
	app.Get("/:user/:repo/issues", pages.HandleIssues)
	app.Get("/:user/:repo/issues/:number", pages.HandleIssue)
	app.Get("/:user/:repo/pulls", pages.HandlePulls)
	app.Get("/:user/:repo/pull/:number", pages.HandlePull)
	app.Get("/diff/:user/:repo/commit/:commit", func(c *fiber.Ctx) error {
		if proxying == "true" {
			return utils.ProxyDownload(c, "https://github.com/"+c.Params("user")+"/"+c.Params("repo")+"/commit/"+c.Params("commit")+".diff")
		} else {
			c.Redirect("https://github.com/" + c.Params("user") + "/" + c.Params("repo") + "/commit/" + c.Params("commit") + ".diff")
			return nil
		}
	})
	// github.com redirects pull request diffs here, and proxy.Do would pass
	// the redirect to the browser
	app.Get("/diff/:user/:repo/pull/:number", func(c *fiber.Ctx) error {
		url := "https://patch-diff.githubusercontent.com/raw/" + c.Params("user") + "/" + c.Params("repo") + "/pull/" + c.Params("number") + ".diff"
		if proxying == "true" {
			return utils.ProxyDownload(c, url)
		}
		return c.Redirect(url)
	})
	app.Get("/:user/:repo/info/+", func(c *fiber.Ctx) error {
		// This is needed but it looks like git doesn't send it. Or maybe i just shouldn't program at midnight
		param := "?service=git-upload-pack"
		repo := strings.TrimSuffix(c.Params("repo"), ".git")
		if proxying == "true" {
			return utils.ProxyGitRequest(c, "https://github.com/"+c.Params("user")+"/"+repo+".git/info/"+c.Params("+")+param)
		} else {
			c.Redirect("https://github.com/" + c.Params("user") + "/" + repo + ".git/info/" + c.Params("+") + param)
			return nil
		}
	})
	app.Post("/:user/:repo/git-upload-pack", func(c *fiber.Ctx) error {
		repo := strings.TrimSuffix(c.Params("repo"), ".git")
		if proxying == "true" {
			return utils.ProxyGitRequest(c, "https://github.com/"+c.Params("user")+"/"+repo+".git/git-upload-pack")
		} else {
			c.Redirect("https://github.com/" + c.Params("user") + "/" + repo + ".git/git-upload-pack")
			return nil
		}
	})
	app.Get("/:user/:repo/blob/:branch/+", pages.FileView)
	app.Get("/:user/:repo/tree/:branch/+", pages.DirView)
	app.Get("/:user/:repo/wiki", func(c *fiber.Ctx) error {
		c.Redirect("/" + c.Params("user") + "/" + c.Params("repo") + "/wiki/Home")
		return nil
	})
	app.Get("/:user/:repo/wiki/:page", pages.WikiView)
	app.Get("/:user/:repo/tree/:branch", pages.HandleRepo)
	app.Get("/:user/:repo/archive/:branch", func(c *fiber.Ctx) error {
		if proxying == "true" {
			return utils.ProxyRequest(c, "https://github.com/"+c.Params("user")+"/"+c.Params("repo")+"/archive/"+c.Params("branch"))
		} else {
			c.Redirect("https://github.com/" + c.Params("user") + "/" + c.Params("repo") + "/archive/" + c.Params("branch"))
			return nil
		}
	})
	app.Get("/raw/:user/:repo/:branch/+", func(c *fiber.Ctx) error {
		if proxying == "true" {
			return utils.ProxyDownload(c, "https://raw.githubusercontent.com/"+c.Params("user")+"/"+c.Params("repo")+"/"+c.Params("branch")+"/"+c.Params("+"))
		} else {
			c.Redirect("https://raw.githubusercontent.com/" + c.Params("user") + "/" + c.Params("repo") + "/" + c.Params("branch") + "/" + c.Params("+"))
			return nil
		}
	})
	app.Get("/:user/:repo/raw/:branch/+", func(c *fiber.Ctx) error {
		return c.Redirect("/raw/" + c.Params("user") + "/" + c.Params("repo") + "/" + c.Params("branch") + "/" + c.Params("+"))
	})
	app.Get("/:user/:repo/releases", pages.ReleasesView)
	app.Get("/:user/:repo/releases/:release", pages.ReleaseView)
	app.Get("/:user/:repo/releases/tag/:release", pages.ReleaseView)
	app.Get("/:user/:repo/releases/download/:release/:item", func(c *fiber.Ctx) error {
		if proxying == "true" {
			return utils.ProxyRequest(c, "https://github.com/"+c.Params("user")+"/"+c.Params("repo")+"/releases/download/"+c.Params("release")+"/"+c.Params("item"))
		} else {
			c.Redirect("https://github.com/" + c.Params("user") + "/" + c.Params("repo") + "/releases/download/" + c.Params("release") + "/" + c.Params("item"))
			return nil
		}
	})
	app.Get("/camo/:p1/:p2", func(c *fiber.Ctx) error {
		if proxying == "true" {
			return utils.ProxyRequest(c, "https://camo.githubusercontent.com/"+c.Params("p1")+"/"+c.Params("p2"))
		} else {
			c.Redirect("https://camo.githubusercontent.com/" + c.Params("p1") + "/" + c.Params("p2"))
			return nil
		}
	})
	app.Get("/gist/:user/:gistID", pages.HandleGist)
	app.Get("/gist/:user/:gistID/raw/:revision/+", func(c *fiber.Ctx) error {
		url := "https://gist.githubusercontent.com/" + c.Params("user") + "/" + c.Params("gistID") + "/raw/" + c.Params("revision") + "/" + c.Params("+")
		if proxying == "true" {
			return utils.ProxyRequest(c, url)
		}
		return c.Redirect(url)
	})
	app.Get("/download/gist/:user/:gistID/:revision", func(c *fiber.Ctx) error {
		if proxying == "true" {
			return utils.ProxyRequest(c, "https://gist.github.com/"+c.Params("user")+"/"+c.Params("gistID")+"/archive/"+c.Params("revision")+".zip")
		} else {
			c.Redirect("https://gist.github.com/" + c.Params("user") + "/" + c.Params("gistID") + "/archive/" + c.Params("revision") + ".zip")
			return nil
		}
	})

	api := app.Group("/api")
	v1 := api.Group("/v1")
	v1.Get("/version", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"version":      utils.Version(),
			"fiberversion": fiber.Version,
			"goversion":    runtime.Version(),
		})
	})

	val, ok := os.LookupEnv("GOTHUB_PORT")
	if !ok {
		val = "3000"
	}
	if port != "" {
		val = port
	}
	log.Fatal(app.Listen(":" + val))
}
