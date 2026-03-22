package md2html

import (
	"strings"
	"testing"

	"wechat_upload/internal/model"
)

func TestConvert_BasicMarkdown(t *testing.T) {
	tests := []struct {
		name     string
		markdown string
		opts     Options
		check    func(t *testing.T, html string)
	}{
		{
			name:     "simple paragraph",
			markdown: "Hello World",
			opts:     Options{},
			check: func(t *testing.T, html string) {
				if !strings.Contains(html, "<section") {
					t.Error("expected HTML to contain section tag")
				}
				if !strings.Contains(html, "Hello World") {
					t.Error("expected HTML to contain original text")
				}
			},
		},
		{
			name:     "heading h1",
			markdown: "# Hello Title",
			opts:     Options{WeChatMode: true},
			check: func(t *testing.T, html string) {
				if !strings.Contains(html, "<h1") {
					t.Error("expected HTML to contain h1 tag")
				}
				if !strings.Contains(html, "Hello Title") {
					t.Error("expected HTML to contain heading text")
				}
			},
		},
		{
			name:     "heading h2 with WeChat mode",
			markdown: "## Section Title",
			opts:     Options{WeChatMode: true},
			check: func(t *testing.T, html string) {
				if !strings.Contains(html, "<h2") {
					t.Error("expected HTML to contain h2 tag")
				}
				if !strings.Contains(html, `<span class="prefix"></span>`) {
					t.Error("expected HTML to contain prefix span")
				}
				if !strings.Contains(html, `<span class="content">`) {
					t.Error("expected HTML to contain content span")
				}
			},
		},
		{
			name:     "bold text",
			markdown: "This is **bold** text",
			opts:     Options{WeChatMode: true},
			check: func(t *testing.T, html string) {
				if !strings.Contains(html, "<strong>") {
					t.Error("expected HTML to contain strong tag")
				}
			},
		},
		{
			name:     "unordered list",
			markdown: "- item 1\n- item 2",
			opts:     Options{WeChatMode: true},
			check: func(t *testing.T, html string) {
				if !strings.Contains(html, "<ul") {
					t.Error("expected HTML to contain ul tag")
				}
				if !strings.Contains(html, "<li>") {
					t.Error("expected HTML to contain li tag")
				}
			},
		},
		{
			name:     "blockquote",
			markdown: "> quote text",
			opts:     Options{WeChatMode: true},
			check: func(t *testing.T, html string) {
				if !strings.Contains(html, "<blockquote>") {
					t.Error("expected HTML to contain blockquote tag")
				}
			},
		},
		{
			name:     "image in paragraph",
			markdown: "![alt text](https://example.com/image.jpg)",
			opts:     Options{WeChatMode: true},
			check: func(t *testing.T, html string) {
				if !strings.Contains(html, "<figure>") {
					t.Error("expected HTML to contain figure tag for WeChat image")
				}
				if !strings.Contains(html, "https://example.com/image.jpg") {
					t.Error("expected HTML to contain image URL")
				}
			},
		},
		{
			name:     "code block",
			markdown: "```go\nfunc main() {}\n```",
			opts:     Options{WeChatMode: true},
			check: func(t *testing.T, html string) {
				if !strings.Contains(html, "<pre>") {
					t.Error("expected HTML to contain pre tag for code block")
				}
				if !strings.Contains(html, "<code") {
					t.Error("expected HTML to contain code tag")
				}
			},
		},
		{
			name:     "table",
			markdown: "| Header |\n| ------- |\n| Cell    |",
			opts:     Options{WeChatMode: true},
			check: func(t *testing.T, html string) {
				if !strings.Contains(html, "<table>") {
					t.Error("expected HTML to contain table tag")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			html, err := Convert(tt.markdown, tt.opts)
			if err != nil {
				t.Fatalf("Convert() error = %v", err)
			}
			tt.check(t, html)
		})
	}
}

func TestConvert_WithCSS(t *testing.T) {
	css := `#nice { font-family: Arial; }`
	markdown := "Hello **World**"

	html, err := Convert(markdown, Options{
		WeChatMode: true,
		CSS:        css,
	})
	if err != nil {
		t.Fatalf("Convert() error = %v", err)
	}

	if !strings.Contains(html, "Hello") || !strings.Contains(html, "World") {
		t.Error("expected HTML to contain original text")
	}
}

func TestConvert_WithTheme(t *testing.T) {
	theme := &model.Theme{
		ThemeID: 1,
		Name:    "Test Theme",
		CSS:     "#nice { background: white; }",
	}
	markdown := "Hello World"

	html, err := Convert(markdown, Options{
		Theme: theme,
	})
	if err != nil {
		t.Fatalf("Convert() error = %v", err)
	}

	if !strings.Contains(html, "Hello World") {
		t.Error("expected HTML to contain original text")
	}
}

func TestConvert_Compress(t *testing.T) {
	markdown := `# Title

Paragraph text

- Item 1
- Item 2
`

	htmlUncompressed, err := Convert(markdown, Options{WeChatMode: true, Compress: false})
	if err != nil {
		t.Fatalf("Convert() error = %v", err)
	}

	htmlCompressed, err := Convert(markdown, Options{WeChatMode: true, Compress: true})
	if err != nil {
		t.Fatalf("Convert() error = %v", err)
	}

	// Compressed should have less whitespace
	if len(htmlCompressed) >= len(htmlUncompressed) {
		t.Error("expected compressed HTML to be smaller than uncompressed")
	}
}

func TestConvert_EmptyMarkdown(t *testing.T) {
	html, err := Convert("", Options{})
	if err != nil {
		t.Fatalf("Convert() with empty markdown error = %v", err)
	}

	if !strings.Contains(html, "<section") {
		t.Error("expected HTML to contain section tag even for empty input")
	}
}

func TestConvert_OnlyWhitespace(t *testing.T) {
	html, err := Convert("   \n\n  ", Options{})
	if err != nil {
		t.Fatalf("Convert() with whitespace only error = %v", err)
	}

	if !strings.Contains(html, "<section") {
		t.Error("expected HTML to contain section tag even for whitespace input")
	}
}

func TestMarkdownToHTML(t *testing.T) {
	tests := []struct {
		name     string
		markdown string
		wantErr  bool
	}{
		{
			name:     "plain text",
			markdown: "Hello World",
			wantErr:  false,
		},
		{
			name:     "empty",
			markdown: "",
			wantErr:  false,
		},
		{
			name:     "markdown with special chars",
			markdown: "# Title\n\n- item 1\n- item 2\n\n```js\nconsole.log('test')\n```",
			wantErr:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			html, err := markdownToHTML([]byte(tt.markdown))
			if (err != nil) != tt.wantErr {
				t.Errorf("markdownToHTML() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if html == "" && tt.markdown != "" {
				t.Error("expected non-empty HTML for non-empty input")
			}
		})
	}
}

func TestWrapInSection(t *testing.T) {
	html := "<p>Hello</p>"
	result := wrapInSection(html)

	if !strings.Contains(result, `<section id="nice"`) {
		t.Error("expected result to contain section tag with id='nice'")
	}
	if !strings.Contains(result, "Hello") {
		t.Error("expected result to contain original HTML")
	}
}

func TestCompressHTML(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		contains []string
	}{
		{
			name:     "removes whitespace between tags",
			input:    "<p>\n</p>",
			contains: []string{"<p></p>"},
		},
		{
			name:     "preserves code blocks",
			input:    "<pre><code>code here</code></pre>",
			contains: []string{"<pre><code>code here</code></pre>"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := compressHTML(tt.input)
			for _, check := range tt.contains {
				if !strings.Contains(result, check) {
					t.Errorf("compressHTML() should contain %q, got %q", check, result)
				}
			}
		})
	}
}

func TestCssToInlineWithContent(t *testing.T) {
	tests := []struct {
		name        string
		cssText     string
		wantStyles  string
		wantContent string
	}{
		{
			name:        "content property",
			cssText:     "display: inline; content: '❝';",
			wantStyles:  "display: inline",
			wantContent: "❝",
		},
		{
			name:        "no content property",
			cssText:     "color: red; font-size: 14px;",
			wantStyles:  "color: red; font-size: 14px",
			wantContent: "",
		},
		{
			name:        "quoted content",
			cssText:     "content: \"test\";",
			wantStyles:  "",
			wantContent: "test",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			styles, content := cssToInlineWithContent(tt.cssText)
			if styles != tt.wantStyles {
				t.Errorf("cssToInlineWithContent() styles = %q, want %q", styles, tt.wantStyles)
			}
			if content != tt.wantContent {
				t.Errorf("cssToInlineWithContent() content = %q, want %q", content, tt.wantContent)
			}
		})
	}
}

func TestGetThemeCSS(t *testing.T) {
	theme := &model.Theme{
		ThemeID: 1,
		Name:    "Test",
		CSS:     "body { color: black; }",
	}

	css := GetThemeCSS(theme)
	if css != theme.CSS {
		t.Errorf("GetThemeCSS() = %q, want %q", css, theme.CSS)
	}

	// Test nil theme
	css = GetThemeCSS(nil)
	if css != "" {
		t.Errorf("GetThemeCSS(nil) = %q, want empty string", css)
	}
}

func TestTransformHeadings(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		contains string
	}{
		{
			name:     "h1 gets prefix and suffix spans",
			input:    "<h1>Title</h1>",
			contains: `<span class="prefix"></span><span class="content">Title</span><span class="suffix"></span>`,
		},
		{
			name:     "h2 gets prefix and suffix spans",
			input:    "<h2>Subtitle</h2>",
			contains: `<span class="prefix"></span><span class="content">Subtitle</span><span class="suffix"></span>`,
		},
		{
			name:     "h3 gets prefix and suffix spans",
			input:    "<h3>Heading 3</h3>",
			contains: `<span class="prefix"></span><span class="content">Heading 3</span><span class="suffix"></span>`,
		},
		{
			name:     "h4 gets icon span",
			input:    "<h4>Heading 4</h4>",
			contains: `<span class="icon"></span>`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := transformHeadings(tt.input)
			if !strings.Contains(result, tt.contains) {
				t.Errorf("transformHeadings() = %q, should contain %q", result, tt.contains)
			}
		})
	}
}

func TestTransformStrong(t *testing.T) {
	input := "<strong>bold text</strong>"
	result := transformStrong(input)

	if !strings.Contains(result, `<span class="decoration-start">「</span>`) {
		t.Error("expected decoration-start span with 「")
	}
	if !strings.Contains(result, `<span class="decoration-end">」</span>`) {
		t.Error("expected decoration-end span with 」")
	}
	if !strings.Contains(result, "bold text") {
		t.Error("expected original text to be preserved")
	}
}

func TestTransformImages(t *testing.T) {
	input := `<p><img src="https://example.com/img.jpg" alt="description"></p>`
	result := transformImages(input, "")

	if !strings.Contains(result, "<figure>") {
		t.Error("expected img to be wrapped in figure")
	}
	if !strings.Contains(result, "figcaption") {
		t.Error("expected figcaption to be added")
	}
	if !strings.Contains(result, "description") {
		t.Error("expected alt text to be in figcaption")
	}
}

func TestTransformBlockquotes(t *testing.T) {
	input := "<blockquote>quote content</blockquote>"
	result := transformBlockquotes(input, "")

	if !strings.Contains(result, `<span style="display: inline">❝</span>`) {
		t.Error("expected opening decoration")
	}
	if !strings.Contains(result, `<span style="display: inline">❞</span>`) {
		t.Error("expected closing decoration")
	}
}

func TestRemoveStyleTag(t *testing.T) {
	input := `<html><head><style>body { color: red; }</style></head><body>content</body></html>`
	result := removeStyleTag(input)

	if strings.Contains(result, "<style>") {
		t.Error("expected style tags to be removed")
	}
	if !strings.Contains(result, "content") {
		t.Error("expected body content to be preserved")
	}
}

func TestTransfromUL(t *testing.T) {
	input := "<ul><li>item</li></ul>"
	result := transfromUL(input)

	if !strings.Contains(result, `style="margin-top: 8px;margin-bottom: 8px;padding-left: 25px;"`) {
		t.Error("expected UL to have inline styles")
	}
}

func TestTransformListItems(t *testing.T) {
	input := "<li>list item</li>"
	result := transformListItems(input)

	if !strings.Contains(result, "<section") {
		t.Error("expected LI content to be wrapped in section")
	}
}

func TestExtractPseudoElementStyles(t *testing.T) {
	css := `#nice figcation:before { content: '📷'; display: inline; }`

	style, content := extractPseudoElementStyles(css, "figcation", "before")
	if content != "📷" {
		t.Errorf("expected content '📷', got %q", content)
	}
	if !strings.Contains(style, "display: inline") {
		t.Errorf("expected style to contain 'display: inline', got %q", style)
	}
}

func TestTransformTables(t *testing.T) {
	// Tables should pass through unchanged as goldmark handles them
	input := "<table><thead><tr><th>Header</th></tr></thead><tbody><tr><td>Cell</td></tr></tbody></table>"
	result := transformTables(input)

	if result != input {
		t.Errorf("transformTables() = %q, expected unchanged input", result)
	}
}
