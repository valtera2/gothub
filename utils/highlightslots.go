package utils

import (
	"github.com/alecthomas/chroma/v2"
	htmlfmt "github.com/alecthomas/chroma/v2/formatters/html"
	"io"
	"runtime"
)

// The size limit caps one request; this caps how many highlight at once, so
// concurrent views of large files can't add up to more CPU and RAM than the
// host has.
var highlightSlots = make(chan struct{}, runtime.GOMAXPROCS(0))

// Highlight tokenises text and formats it into w while holding a highlight slot.
// The slot is released with defer because chroma's lexers can panic.
func Highlight(w io.Writer, lexer chroma.Lexer, formatter *htmlfmt.Formatter, style *chroma.Style, text string) error {
	highlightSlots <- struct{}{}
	defer func() { <-highlightSlots }()
	tokens, err := lexer.Tokenise(nil, text)
	if err != nil {
		return err
	}
	return formatter.Format(w, style, tokens)
}
