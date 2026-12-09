package app

import (
	"bytes"

	"github.com/microcosm-cc/bluemonday"
	"github.com/yuin/goldmark/v2/extension"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/renderer/html"
)

var p = parser.New(
	parser.WithExtensions(
		extension.NewLinkifyParser(
			extension.WithAllowedProtocols([]string{
				"http:",
				"https:",
			}),
		),
	),
)
var r = html.New()
var s = bluemonday.UGCPolicy()

// RenderMarkdownSan renders markdown as HTML and santitizes src as UGC
func RenderMarkdownSan(src string) (string, error) {
	b := []byte(src)
	var buf bytes.Buffer

	doc := p.Parse(b)
	if err := r.Render(&buf, b, doc); err != nil {
		return "", err
	}

	return San(buf.String()), nil
}

func San(src string) string {
	return s.Sanitize(src)
}
