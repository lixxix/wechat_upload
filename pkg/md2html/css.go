package md2html

import (
	"fmt"
	"strings"

	"github.com/vanng822/go-premailer/premailer"
)

// processWithCSSInline creates a complete HTML document and inlines the CSS
func processWithCSSInline(htmlContent, cssContent string) (string, error) {
	fullHTML := fmt.Sprintf(`<!DOCTYPE html>
<html>
<head>
<meta charset="UTF-8">
<style>%s</style>
</head>
<body>
%s
</body>
</html>`, cssContent, htmlContent)

	premail, err := premailer.NewPremailerFromString(fullHTML, premailer.NewOptions())
	if err != nil {
		return "", fmt.Errorf("premailer initialization failed: %w", err)
	}

	inlineHTML, err := premail.Transform()
	if err != nil {
		return "", fmt.Errorf("premailer transformation failed: %w", err)
	}

	return removeStyleTag(inlineHTML), nil
}

// removeStyleTag removes style tags from the HTML
func removeStyleTag(html string) string {
	result := html
	startTag := "<style"
	endTag := "</style>"

	for {
		startIdx := strings.Index(result, startTag)
		if startIdx == -1 {
			break
		}

		endIdx := strings.Index(result[startIdx:], endTag)
		if endIdx == -1 {
			break
		}

		endIdx += startIdx + len(endTag)
		result = result[:startIdx] + result[endIdx:]
	}

	return result
}