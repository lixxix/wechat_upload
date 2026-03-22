package model

import (
	"time"

	"gorm.io/gorm"
)

// WeChatConfig 用户的微信配置模型
type WeChatConfig struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联的用户
	UserID uint `gorm:"uniqueIndex;not null" json:"user_id"`

	// 微信配置信息
	AppID     string `gorm:"size:64" json:"app_id"`      // 公众号AppID
	AppSecret string `gorm:"size:128" json:"-"`           // 公众号AppSecret（加密存储）
	APIURL    string `gorm:"size:255" json:"api_url"`     // API地址
	Nickname  string `gorm:"size:128" json:"nickname"`   // 公众号昵称
	IsDefault bool   `gorm:"default:false" json:"is_default"` // 是否为默认配置

	// 状态
	IsActive bool `gorm:"default:true" json:"is_active"` // 配置是否激活
}

// TableName 指定表名
func (WeChatConfig) TableName() string {
	return "wechat_configs"
}

// GetMaskedAppID 返回脱敏的AppID
func (w *WeChatConfig) GetMaskedAppID() string {
	if len(w.AppID) <= 8 {
		return "****"
	}
	return w.AppID[:4] + "****" + w.AppID[len(w.AppID)-4:]
}

// HasValidConfig 检查是否有有效的微信配置
func (w *WeChatConfig) HasValidConfig() bool {
	return w.AppID != "" && w.AppSecret != "" && w.IsActive
}