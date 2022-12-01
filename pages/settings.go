package pages

import (
	"fmt"
	"log"

	"github.com/carlmjohnson/requests"
	"github.com/gofiber/fiber/v2"
	"github.com/gomarkdown/markdown"
	"github.com/microcosm-cc/bluemonday"

	"github.com/gofiber/fiber/v2/middleware/session"
	"codeberg.org/gothub/gothub/utils"
	"context"
)





type Settings struct {
  token string
}

type Cookie struct {
	tokenCookie string
}

var ConfigDefault = Config{
		Expiration : 731 * time.hour,
		CookieName : "gothub_cook_meth"
}


