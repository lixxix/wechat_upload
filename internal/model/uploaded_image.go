package model

import (
	"time"

	"gorm.io/gorm"
)

// MaterialType 素材类型
type MaterialType string

const (
	MaterialTypeImage MaterialType = "image"
	MaterialTypeThumb MaterialType = "thumb"
	MaterialTypeVoice MaterialType = "voice"
	MaterialTypeVideo MaterialType = "video"
)

// UploadedImage 已上传到微信的图片记录
type UploadedImage struct {
	ID           uint           `gorm:"primarykey" json:"id"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`

	// 用户
	UserID uint `gorm:"not null;index" json:"user_id"`

	// 图片信息
	OriginalURL string `gorm:"size:1024;not null" json:"original_url"` // 原始图片 URL
	WeChatURL   string `gorm:"size:1024;not null" json:"wechat_url"`   // 微信返回的 URL
	MediaID     string `gorm:"size:256;not null" json:"media_id"`      // 微信 media_id

	// 文件信息
	Filename    string `gorm:"size:256" json:"filename"`
	FileSize    int    `gorm:"size:64" json:"file_size"`
	MaterialType MaterialType `gorm:"size:32;not null;default:image" json:"material_type"`

	// 关联用户
	User *User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

// TableName 指定表名
func (UploadedImage) TableName() string {
	return "uploaded_images"
}
