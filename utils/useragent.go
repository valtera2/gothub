package utils

import (
	"os"
)

// UserAgent returns GOTHUB_USER_AGENT, or a default browser user agent if it is not set.
func UserAgent() string {
	if userAgent, ok := os.LookupEnv("GOTHUB_USER_AGENT"); ok {
		return userAgent
	}
	return "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/110.0.0.0 Safari/537.36"
}
