package utils

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/proxy"
	"github.com/valyala/fasthttp"
)

// ReadTimeout caps the whole response, not idle time. fasthttp retries GETs
// that time out, multiplying the limit, so RetryIf keeps only its io.EOF retry
// for stale keep-alive connections.
var (
	proxyClient = &fasthttp.Client{
		ReadBufferSize: 16384,
		ReadTimeout:    time.Minute,
		WriteTimeout:   time.Minute,
		RetryIf:        func(*fasthttp.Request) bool { return false },
	}
	// Streamed bodies are read while being sent, so ReadTimeout also covers
	// a slow client. A pack for a large repo takes far longer than a minute.
	gitProxyClient = &fasthttp.Client{
		ReadBufferSize:     16384,
		ReadTimeout:        time.Hour,
		WriteTimeout:       time.Minute,
		RetryIf:            func(*fasthttp.Request) bool { return false },
		StreamResponseBody: true,
	}
	downloadProxyClient = &fasthttp.Client{
		ReadBufferSize:     16384,
		ReadTimeout:        10 * time.Minute,
		WriteTimeout:       time.Minute,
		RetryIf:            func(*fasthttp.Request) bool { return false },
		StreamResponseBody: true,
	}
)

// ProxyRequest proxies requests to GitHub media
func ProxyRequest(c *fiber.Ctx, url string) error {
	return proxyWith(c, url, proxyClient)
}

// ProxyDownload streams possibly large files instead of buffering them
func ProxyDownload(c *fiber.Ctx, url string) error {
	return proxyWith(c, url, downloadProxyClient)
}

// ProxyGitRequest proxies git smart HTTP requests
func ProxyGitRequest(c *fiber.Ctx, url string) error {
	return proxyWith(c, url, gitProxyClient)
}

// ProxyAttachment follows GitHub's redirect to signed storage, which
// proxy.Do would pass to the browser
func ProxyAttachment(c *fiber.Ctx, url string) error {
	if err := proxy.DoRedirects(c, url, 1, downloadProxyClient); err != nil {
		return err
	}
	c.Response().Header.Del(fiber.HeaderServer)
	return nil
}

func proxyWith(c *fiber.Ctx, url string, client *fasthttp.Client) error {
	if err := proxy.Do(c, url, client); err != nil {
		return err
	}
	// Remove Server header from response
	c.Response().Header.Del(fiber.HeaderServer)
	return nil
}
