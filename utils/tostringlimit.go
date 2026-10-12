package utils

import (
	"errors"
	"github.com/carlmjohnson/requests"
	"io"
	"net/http"
)

// MaxHighlightSize caps the input passed to chroma: highlighting costs about
// 1 s of CPU and 100 MB of RAM per MB of dense code.
const MaxHighlightSize = 1024 * 1024

var ErrTooLarge = errors.New("file is too large")

// ToStringLimit reads the body into s and returns ErrTooLarge if it is longer
// than n bytes, without reading the rest.
func ToStringLimit(s *string, n int64) requests.ResponseHandler {
	return func(res *http.Response) error {
		body, err := io.ReadAll(io.LimitReader(res.Body, n+1))
		if err != nil {
			return err
		}
		if int64(len(body)) > n {
			return ErrTooLarge
		}
		*s = string(body)
		return nil
	}
}
