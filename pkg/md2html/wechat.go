package md2html

import (
	"fmt"
	"regexp"
	"strings"
)

// transformForWeChat applies WeChat-specific HTML structure transformations
// Note: This only adds structure, not styles. Styles come from Theme.CSS.
func transformForWeChat(html string, cssContent string) string {
	// Transform headings to add prefix/content/suffix structure
	html = transformHeadings(html)

	// Transform images to figure structure FIRST (before paragraph processing)
	html = transformImages(html, cssContent)

	// Transform strong tags with decoration spans
	html = transformStrong(html)

	html = transfromUL(html)
	// Transform list items with section wrapper
	html = transformListItems(html)

	// Transform blockquotes with decoration spans
	html = transformBlockquotes(html, cssContent)

	// Transform tables to ensure proper thead/tbody structure
	html = transformTables(html)

	return html
}

// transformHeadings adds WeChat-compatible structure to headings
func transformHeadings(html string) string {
	// Use (?s) flag to make . match newlines (dot matches all)
	// H1: <h1>title</h1> -> <h1><span class="prefix"></span><span class="content">title</span><span class="suffix"></span></h1>
	html = regexp.MustCompile(`(?s)<h1([^>]*)>(.*?)</h1>`).ReplaceAllString(html, `<h1 style="margin-top: 30px;margin-bottom: 15px;font-weight: bold;color: black;" $1><span class="prefix"></span><span class="content">$2</span><span class="suffix"></span></h1>`)

	// H2
	html = regexp.MustCompile(`(?s)<h2([^>]*)>(.*?)</h2>`).ReplaceAllString(html, `<h2 style="margin-top: 30px;margin-bottom: 15px;font-weight: bold;color: black;font-size: 22px;"$1><span class="prefix"></span><span class="content">$2</span><span class="suffix"></span></h2>`)

	// H3
	html = regexp.MustCompile(`(?s)<h3([^>]*)>(.*?)</h3>`).ReplaceAllString(html, `<h3 style="color: black;"$1><span class="prefix"></span><span class="content">$2</span><span class="suffix"></span></h3>`)

	// H4
	html = regexp.MustCompile(`(?s)<h4([^>]*)>(.*?)</h4>`).ReplaceAllString(html, `<h4 style="margin-top: 30px;margin-bottom: 15px;font-weight: bold;color: black;font-size: 18px;"$1><span class="content"><span class="icon"></span>$2</span></h4>`)

	return html
}

// transformStrong adds decoration spans to strong tags
func transformStrong(html string) string {
	// Use (?s) flag to make . match newlines (dot matches all)
	// <strong>text</strong> -> <strong><span class="decoration-start">「</span>text<span class="decoration-end">」</span></strong>
	html = regexp.MustCompile(`(?s)<strong>(.*?)</strong>`).ReplaceAllString(html, `<strong><span class="decoration-start">「</span>$1<span class="decoration-end">」</span></strong>`)
	return html
}

func transfromUL(html string) string {
	// Use (?s) flag to make . match newlines (dot matches all)
	html = regexp.MustCompile(`(?s)<ul>(.*?)</ul>`).ReplaceAllString(html, `<ul style="margin-top: 8px;margin-bottom: 8px;padding-left: 25px;">$1</ul>`)
	return html
}

// transformListItems wraps list items in section tags
func transformListItems(html string) string {
	// Use (?s) flag to make . match newlines (dot matches all)
	// <li>content</li> -> <li><section>content</section></li>
	html = regexp.MustCompile(`(?s)<li>(.*?)</li>`).ReplaceAllString(html, `<li><section style="margin-top: 5px;margin-bottom: 5px;line-height: 26px;text-align: left;">$1</section></li>`)
	return html
}

// transformBlockquotes adds decoration spans to blockquotes
func transformBlockquotes(html string, cssContent string) string {
	// Extract blockquote:before styles and content from CSS
	beforeStyle, beforeContent := extractPseudoElementStyles(cssContent, "blockquote", "before")
	if beforeContent == "" {
		beforeContent = `❝`
	}
	if beforeStyle == "" {
		beforeStyle = `display: inline`
	}

	// Extract blockquote:after styles and content from CSS
	afterStyle, afterContent := extractPseudoElementStyles(cssContent, "blockquote", "after")
	if afterContent == "" {
		afterContent = `❞`
	}
	if afterStyle == "" {
		afterStyle = `display: inline`
	}

	// Add opening decoration span
	html = regexp.MustCompile(`(<blockquote[^>]*)>`).ReplaceAllString(html, `$1><span style="`+beforeStyle+`">`+beforeContent+`</span>`)

	// Add closing decoration span before </blockquote>
	html = regexp.MustCompile(`(</blockquote>)`).ReplaceAllString(html, `<span style="`+afterStyle+`">`+afterContent+`</span>$1`)

	return html
}

// transformImages converts img tags to figure structure for WeChat compatibility
func transformImages(html string, cssContent string) string {
	// Extract figcaption:before styles and content from CSS
	iconStyle, iconContent := extractPseudoElementStyles(cssContent, "figcaption", "before")
	var iconSpan string
	if iconStyle != "" && iconContent != "" {
		iconSpan = fmt.Sprintf(`<span style="%s">%s</span>`, iconStyle, iconContent)
	} else if iconContent != "" {
		iconSpan = iconContent
	}

	// Handle <p><img src="url" alt="text"></p> -> <figure><img src="url" alt="text"><figcaption><icon>text</figcaption></figure>
	re := regexp.MustCompile(`<p><img src="([^"]*)" alt="([^"]*)"([^>]*)></p>`)
	html = re.ReplaceAllString(html, `<figure><img src="$1" alt="$2"$3><figcaption style="display: block; font-size: 13px; color: #2b2b2b; margin-top: 5px; text-align: center;">`+iconSpan+`$2</figcaption></figure>`)

	return html
}

// extractPseudoElementStyles extracts styles and content for a CSS pseudo-element (e.g., figcaption:before)
// Returns (styles, content) - both as strings
func extractPseudoElementStyles(cssContent, selector, pseudoElement string) (string, string) {
	// Build the CSS selector pattern we're looking for
	// Pattern matches: #nice figcaption:before { ... }
	pattern := fmt.Sprintf(`#nice\s+%s:%s\s*\{([^}]*)\}`, regexp.QuoteMeta(selector), regexp.QuoteMeta(pseudoElement))
	re := regexp.MustCompile(pattern)

	matches := re.FindStringSubmatch(cssContent)
	if len(matches) < 2 {
		// No match found, return empty values
		return "", ""
	}

	// Parse the CSS properties from the matched content
	stylesText := matches[1]
	inlineStyles, content := cssToInlineWithContent(stylesText)

	return inlineStyles, content
}

// cssToInline converts CSS property declarations to inline style format
func cssToInline(cssText string) string {
	styles, _ := cssToInlineWithContent(cssText)
	return styles
}

// cssToInlineWithContent converts CSS property declarations to inline style format
// and extracts the content property value
// Returns (inlineStyles, contentValue)
func cssToInlineWithContent(cssText string) (string, string) {
	// Clean up the CSS text: remove newlines, extra spaces, and comments
	cssText = regexp.MustCompile(`\s+`).ReplaceAllString(cssText, " ")
	cssText = regexp.MustCompile(`/\*.*?\*/`).ReplaceAllString(cssText, "")
	cssText = strings.TrimSpace(cssText)

	// Split by semicolon and process each property
	properties := strings.Split(cssText, ";")
	var inlineProps []string
	var contentValue string

	for _, prop := range properties {
		prop = strings.TrimSpace(prop)
		if prop == "" {
			continue
		}
		// Extract 'content' property value
		if strings.HasPrefix(prop, "content:") {
			contentValue = strings.TrimPrefix(prop, "content:")
			contentValue = strings.TrimSpace(contentValue)
			contentValue = strings.Trim(contentValue, `"'`)
			continue
		}
		inlineProps = append(inlineProps, prop)
	}

	return strings.Join(inlineProps, "; "), contentValue
}

// transformTables ensures proper table structure with thead/tbody
func transformTables(html string) string {
	// goldmark with GFM extension already produces proper table structure
	// Just ensure thead/tbody are present
	return html
}
