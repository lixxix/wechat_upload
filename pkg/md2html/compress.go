package md2html

import (
	"fmt"
	"regexp"
	"strings"
)

// compressHTML removes unnecessary whitespace from HTML while preserving code blocks
func compressHTML(html string) string {
	// Find all <pre><code>...</code></pre> blocks and replace with placeholder
	codeBlockPattern := regexp.MustCompile(`(?s)<pre><code[^>]*>.*?</code></pre>`)
	codeBlocks := make(map[string]string)

	html = codeBlockPattern.ReplaceAllStringFunc(html, func(match string) string {
		placeholder := fmt.Sprintf("___CODE_BLOCK_%d___", len(codeBlocks))
		codeBlocks[placeholder] = match
		return placeholder
	})

	// Step 1: Remove newlines between tags (">\n<" -> "><")
	html = regexp.MustCompile(`>\s+<`).ReplaceAllString(html, "><")

	// Step 2: Remove extra spaces in attribute values
	html = regexp.MustCompile(`"\s+`).ReplaceAllString(html, `"`)
	html = regexp.MustCompile(`\s+ "`).ReplaceAllString(html, `"`)

	// Restore code blocks
	for placeholder, code := range codeBlocks {
		html = strings.Replace(html, placeholder, code, 1)
	}

	return strings.TrimSpace(html)
}