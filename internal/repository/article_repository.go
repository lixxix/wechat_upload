package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"wechat_upload/internal/model"
)

// ArticleRepository 文章仓库接口
type ArticleRepository interface {
	Create(ctx context.Context, article *model.Article) error
	GetByID(ctx context.Context, id uint) (*model.Article, error)
	GetAll(ctx context.Context, offset, limit int) ([]model.Article, int64, error)
	GetByUserID(ctx context.Context, userID uint, offset, limit int) ([]model.Article, int64, error)
	Update(ctx context.Context, article *model.Article) error
	Delete(ctx context.Context, id uint) error
}

// articleRepository 文章仓库实现
type articleRepository struct {
	db *gorm.DB
}

// NewArticleRepository 创建文章仓库
func NewArticleRepository(db *gorm.DB) ArticleRepository {
	return &articleRepository{db: db}
}

// Create 创建文章
func (r *articleRepository) Create(ctx context.Context, article *model.Article) error {
	return r.db.WithContext(ctx).Create(article).Error
}

// GetByID 根据ID获取文章
func (r *articleRepository) GetByID(ctx context.Context, id uint) (*model.Article, error) {
	var article model.Article
	err := r.db.WithContext(ctx).First(&article, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &article, nil
}

// GetAll 获取所有文章（分页）
func (r *articleRepository) GetAll(ctx context.Context, offset, limit int) ([]model.Article, int64, error) {
	var articles []model.Article
	var total int64

	err := r.db.WithContext(ctx).Model(&model.Article{}).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = r.db.WithContext(ctx).Offset(offset).Limit(limit).Order("created_at DESC").Find(&articles).Error
	if err != nil {
		return nil, 0, err
	}

	return articles, total, nil
}

// GetByUserID 获取指定用户的文章（分页）
func (r *articleRepository) GetByUserID(ctx context.Context, userID uint, offset, limit int) ([]model.Article, int64, error) {
	var articles []model.Article
	var total int64

	err := r.db.WithContext(ctx).Model(&model.Article{}).Where("user_id = ?", userID).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = r.db.WithContext(ctx).Where("user_id = ?", userID).Offset(offset).Limit(limit).Order("created_at DESC").Find(&articles).Error
	if err != nil {
		return nil, 0, err
	}

	return articles, total, nil
}

// Update 更新文章
func (r *articleRepository) Update(ctx context.Context, article *model.Article) error {
	return r.db.WithContext(ctx).Save(article).Error
}

// Delete 删除文章
func (r *articleRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&model.Article{}, id).Error
}
