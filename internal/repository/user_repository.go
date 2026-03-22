package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"wechat_upload/internal/model"
)

// UserRepository 用户仓库接口
type UserRepository interface {
	Create(ctx context.Context, user *model.User) error
	GetByID(ctx context.Context, id uint) (*model.User, error)
	GetByUsername(ctx context.Context, username string) (*model.User, error)
	Update(ctx context.Context, user *model.User) error
	Delete(ctx context.Context, id uint) error
	GetUserWithWeChatConfig(ctx context.Context, id uint) (*model.User, error)
	GetByUsernameWithWeChatConfig(ctx context.Context, username string) (*model.User, error)
}

// userRepository 用户仓库实现
type userRepository struct {
	db *gorm.DB
}

// NewUserRepository 创建用户仓库
func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

// Create 创建用户
func (r *userRepository) Create(ctx context.Context, user *model.User) error {
	return r.db.WithContext(ctx).Create(user).Error
}

// GetByID 根据ID获取用户
func (r *userRepository) GetByID(ctx context.Context, id uint) (*model.User, error) {
	var user model.User
	err := r.db.WithContext(ctx).First(&user, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

// GetByUsername 根据用户名获取用户
func (r *userRepository) GetByUsername(ctx context.Context, username string) (*model.User, error) {
	var user model.User
	err := r.db.WithContext(ctx).Where("username = ?", username).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

// Update 更新用户
func (r *userRepository) Update(ctx context.Context, user *model.User) error {
	return r.db.WithContext(ctx).Save(user).Error
}

// Delete 删除用户
func (r *userRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&model.User{}, id).Error
}

// GetUserWithWeChatConfig 获取用户及其微信配置
func (r *userRepository) GetUserWithWeChatConfig(ctx context.Context, id uint) (*model.User, error) {
	var user model.User
	err := r.db.WithContext(ctx).Preload("WeChatConfig").First(&user, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

// GetByUsernameWithWeChatConfig 根据用户名获取用户及其微信配置
func (r *userRepository) GetByUsernameWithWeChatConfig(ctx context.Context, username string) (*model.User, error) {
	var user model.User
	err := r.db.WithContext(ctx).Preload("WeChatConfig").Where("username = ?", username).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

// WeChatConfigRepository 微信配置仓库接口
type WeChatConfigRepository interface {
	Create(ctx context.Context, config *model.WeChatConfig) error
	GetByID(ctx context.Context, id uint) (*model.WeChatConfig, error)
	GetByUserID(ctx context.Context, userID uint) ([]model.WeChatConfig, error)
	GetDefaultByUserID(ctx context.Context, userID uint) (*model.WeChatConfig, error)
	Update(ctx context.Context, config *model.WeChatConfig) error
	Delete(ctx context.Context, id uint) error
	SetDefault(ctx context.Context, userID uint, configID uint) error
}

// weChatConfigRepository 微信配置仓库实现
type weChatConfigRepository struct {
	db *gorm.DB
}

// NewWeChatConfigRepository 创建微信配置仓库
func NewWeChatConfigRepository(db *gorm.DB) WeChatConfigRepository {
	return &weChatConfigRepository{db: db}
}

// Create 创建微信配置
func (r *weChatConfigRepository) Create(ctx context.Context, config *model.WeChatConfig) error {
	return r.db.WithContext(ctx).Create(config).Error
}

// GetByID 根据ID获取微信配置
func (r *weChatConfigRepository) GetByID(ctx context.Context, id uint) (*model.WeChatConfig, error) {
	var config model.WeChatConfig
	err := r.db.WithContext(ctx).First(&config, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &config, nil
}

// GetByUserID 获取用户的所有微信配置
func (r *weChatConfigRepository) GetByUserID(ctx context.Context, userID uint) ([]model.WeChatConfig, error) {
	var configs []model.WeChatConfig
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Find(&configs).Error
	return configs, err
}

// GetDefaultByUserID 获取用户默认微信配置
func (r *weChatConfigRepository) GetDefaultByUserID(ctx context.Context, userID uint) (*model.WeChatConfig, error) {
	var config model.WeChatConfig
	err := r.db.WithContext(ctx).Where("user_id = ? AND is_default = ?", userID, true).First(&config).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &config, nil
}

// Update 更新微信配置
func (r *weChatConfigRepository) Update(ctx context.Context, config *model.WeChatConfig) error {
	return r.db.WithContext(ctx).Save(config).Error
}

// Delete 删除微信配置
func (r *weChatConfigRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&model.WeChatConfig{}, id).Error
}

// SetDefault 设置默认微信配置
func (r *weChatConfigRepository) SetDefault(ctx context.Context, userID uint, configID uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.WithContext(ctx).Model(&model.WeChatConfig{}).Where("user_id = ?", userID).Update("is_default", false).Error; err != nil {
			return err
		}
		return tx.WithContext(ctx).Model(&model.WeChatConfig{}).Where("id = ?", configID).Update("is_default", true).Error
	})
}
