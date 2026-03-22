package database

import (
	"log"

	"gorm.io/gorm"

	"wechat_upload/internal/model"
)

// Migrate 执行数据库迁移
func Migrate(db *gorm.DB) error {
	log.Println("开始数据库迁移...")

	// 自动迁移模型
	err := db.AutoMigrate(
		&model.User{},
		&model.WeChatConfig{},
		&model.Article{},
		&model.Theme{},
		&model.UploadedImage{},
	)
	if err != nil {
		return err
	}

	log.Println("数据库迁移完成")
	return nil
}
