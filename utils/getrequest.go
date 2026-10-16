package utils

import (
	"github.com/tidwall/gjson"
	"io"
	"net/http"
	"time"
)

func GetRequest(url string) gjson.Result {
	r, err := http.NewRequest("GET", url, nil)
	if err != nil {
		panic(err)
	}
	r.Header.Set("Accept", "application/vnd.github.v3+json")
	r.Header.Set("User-Agent", UserAgent())

	client := &http.Client{Timeout: 10 * time.Second}
	res, err := client.Do(r)
	if err != nil {
		panic(err)
	}

	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		panic(err)
	}
	jsonified := gjson.Parse(string(body))

	return jsonified
}
