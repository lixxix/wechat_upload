package md2html

import (
	"wechat_upload/internal/model"
)

// GetThemeCSS returns the CSS content from a preloaded Theme
func GetThemeCSS(theme *model.Theme) string {
	if theme == nil {
		return ""
	}
	return theme.CSS
}
