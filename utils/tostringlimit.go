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

// ToStringLimit reads at most the remaining budget plus one byte to detect
// overflow. All bytes read consume the budget, including rejected files.
func ToStringLimit(s *string, remaining *int64) requests.ResponseHandler {
	return func(res *http.Response) error {
		if *remaining <= 0 {
			return ErrTooLarge
		}
		body, err := io.ReadAll(io.LimitReader(res.Body, *remaining+1))
		*remaining -= int64(len(body))
		if err != nil {
			return err
		}
		if *remaining < 0 {
			return ErrTooLarge
		}
		*s = string(body)
		return nil
	}
}
