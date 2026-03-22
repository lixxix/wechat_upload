package md2html

import (
	"bytes"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
)

// markdownToHTML converts markdown bytes to HTML string using goldmark with GFM extension
func markdownToHTML(markdown []byte) (string, error) {
	md := goldmark.New(
		goldmark.WithExtensions(extension.GFM),
	)
	var buf bytes.Buffer
	ctx := parser.NewContext()

	if err := md.Convert(markdown, &buf, parser.WithContext(ctx)); err != nil {
		return "", err
	}

	return buf.String(), nil
}