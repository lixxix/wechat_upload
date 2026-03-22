package repository

import (
	"context"

	"gorm.io/gorm"

	"wechat_upload/internal/model"
)

// UploadedImageRepository 图片仓库接口
type UploadedImageRepository interface {
	Create(ctx context.Context, image *model.UploadedImage) error
	GetByOriginalURL(ctx context.Context, userID uint, originalURL string) (*model.UploadedImage, error)
	GetByMediaID(ctx context.Context, userID uint, mediaID string) (*model.UploadedImage, error)
	GetByUserID(ctx context.Context, userID uint, offset, limit int) ([]model.UploadedImage, int64, error)
	Delete(ctx context.Context, id uint) error
}

// uploadedImageRepository 图片仓库实现
type uploadedImageRepository struct {
	db *gorm.DB
}

// NewUploadedImageRepository 创建图片仓库
func NewUploadedImageRepository(db *gorm.DB) UploadedImageRepository {
	return &uploadedImageRepository{db: db}
}

// Create 创建图片记录
func (r *uploadedImageRepository) Create(ctx context.Context, image *model.UploadedImage) error {
	return r.db.WithContext(ctx).Create(image).Error
}

// GetByOriginalURL 根据原始URL获取图片记录
func (r *uploadedImageRepository) GetByOriginalURL(ctx context.Context, userID uint, originalURL string) (*model.UploadedImage, error) {
	var image model.UploadedImage
	err := r.db.WithContext(ctx).Where("user_id = ? AND original_url = ?", userID, originalURL).First(&image).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &image, nil
}

// GetByMediaID 根据media_id获取图片记录
func (r *uploadedImageRepository) GetByMediaID(ctx context.Context, userID uint, mediaID string) (*model.UploadedImage, error) {
	var image model.UploadedImage
	err := r.db.WithContext(ctx).Where("user_id = ? AND media_id = ?", userID, mediaID).First(&image).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &image, nil
}

// GetByUserID 获取用户的所有图片记录
func (r *uploadedImageRepository) GetByUserID(ctx context.Context, userID uint, offset, limit int) ([]model.UploadedImage, int64, error) {
	var images []model.UploadedImage
	var total int64

	err := r.db.WithContext(ctx).Model(&model.UploadedImage{}).Where("user_id = ?", userID).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = r.db.WithContext(ctx).Where("user_id = ?", userID).Offset(offset).Limit(limit).Order("created_at DESC").Find(&images).Error
	if err != nil {
		return nil, 0, err
	}

	return images, total, nil
}

// Delete 删除图片记录
func (r *uploadedImageRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&model.UploadedImage{}, id).Error
}
