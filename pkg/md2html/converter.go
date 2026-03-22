package md2html

import (
	"fmt"

	"wechat_upload/internal/model"
)

// Options controls the conversion behavior
type Options struct {
	// WeChatMode enables WeChat-specific HTML transformations
	// (headings with prefix/suffix, figure for images, etc.)
	WeChatMode bool

	// Theme is a preloaded theme from database. If provided, Theme.CSS is used.
	// Mutually exclusive with CSS.
	Theme *model.Theme

	// CSS is the raw CSS content to inline. If provided, used directly.
	// Mutually exclusive with Theme.
	CSS string

	// Compress removes unnecessary whitespace from output HTML
	Compress bool
}

// Convert transforms markdown string to HTML according to options.
// Returns the HTML string and an error if conversion fails.
func Convert(markdown string, opts Options) (string, error) {
	// Determine CSS content
	var cssContent string
	if opts.Theme != nil {
		cssContent = opts.Theme.CSS
	} else {
		cssContent = opts.CSS
	}

	// 1. Parse markdown to HTML via goldmark
	html, err := markdownToHTML([]byte(markdown))
	if err != nil {
		return "", fmt.Errorf("markdown conversion failed: %w", err)
	}

	// 2. Apply WeChat transformations if enabled
	if opts.WeChatMode {
		html = transformForWeChat(html, cssContent)
	}

	// 3. Wrap in section tag
	wrapped := wrapInSection(html)

	// 4. Process CSS inlining if CSS provided
	if cssContent != "" {
		wrapped, err = processWithCSSInline(wrapped, cssContent)
		if err != nil {
			return "", fmt.Errorf("CSS inlining failed: %w", err)
		}
	}

	// 5. Compress if requested
	if opts.Compress {
		wrapped = compressHTML(wrapped)
	}

	return wrapped, nil
}

// wrapInSection wraps HTML content in a section tag with default styles
func wrapInSection(html string) string {
	return fmt.Sprintf(`<section id="nice" style="font-size: 16px;padding: 5px 5px;word-spacing: 0px;word-break: break-word;word-wrap: break-word;text-align: justify;margin-top: -10px;">%s</section>`, html)
}
