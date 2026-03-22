package model

import (
	"time"

	"gorm.io/gorm"
)

// Article 文章模型
type Article struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	Title     string `gorm:"size:255;not null" json:"title"`
	Author    string `gorm:"size:128;not null" json:"author"`
	Digest    string `gorm:"size:500" json:"digest"`
	Content   string `gorm:"type:text;not null" json:"content"`
	ContentSourceURL string `gorm:"size:255" json:"content_source_url"`
	ThumbMediaID   string `gorm:"size:64;not null" json:"thumb_media_id"`
	ShowCoverPic   int    `gorm:"default:1" json:"show_cover_pic"`
	URL            string `gorm:"size:255" json:"url"`
	ThumbURL       string `gorm:"size:255" json:"thumb_url"`
	Public         bool   `gorm:"default:false" json:"public"`

	// 关联用户
	UserID uint  `gorm:"not null" json:"user_id"`
	User   *User `gorm:"foreignKey:UserID" json:"user,omitempty"`

	// 微信草稿箱关联
	DraftID     string    `gorm:"size:64" json:"draft_id"`      // 微信草稿箱的 media_id
	PublishedAt time.Time `json:"published_at"`                  // 最后发布时间
}

// TableName 指定表名
func (Article) TableName() string {
	return "articles"
}