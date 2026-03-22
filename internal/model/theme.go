package model

import (
	"time"
)

// Theme 主题模型
type Theme struct {
	ID          uint      `gorm:"primarykey" json:"id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	ThemeID     int       `gorm:"uniqueIndex;not null" json:"theme_id"`
	Name        string    `gorm:"size:255;not null" json:"name"`
	CSS         string    `gorm:"type:text" json:"css"`
	Description string    `gorm:"type:text" json:"description"`
	Cover       string    `gorm:"size:500" json:"cover"`
	AuthorName  string    `gorm:"size:128" json:"author_name"`
	Article     string    `gorm:"size:500" json:"article"`
	Checked     bool      `gorm:"default:true" json:"checked"`
}

// TableName 指定表名
func (Theme) TableName() string {
	return "themes"
}

// ThemeJSON 从 theme.json 加载的格式
type ThemeJSON struct {
	ThemeID     int    `json:"themeId"`
	Name        string `json:"name"`
	CSS         string `json:"css"`
	Description string `json:"description"`
	Cover       string `json:"cover"`
	Article     string `json:"article"`
	AuthorName  string `json:"authorName"`
	Checked     bool   `json:"checked"`
}

// ThemeListJSON theme.json 的根结构
type ThemeListJSON struct {
	ThemeList []ThemeJSON `json:"themeList"`
}