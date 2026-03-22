package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"gorm.io/gorm"

	"wechat_upload/internal/model"
)

// ThemeRepository 主题仓库接口
type ThemeRepository interface {
	LoadAllThemes(ctx context.Context) (map[int]*model.Theme, error)
	InitThemesFromJSON(ctx context.Context, jsonPath string) error
	GetByID(ctx context.Context, themeID int) (*model.Theme, error)
	GetByName(ctx context.Context, name string) (*model.Theme, error)
}

// themeRepository 主题仓库实现
type themeRepository struct {
	db *gorm.DB
}

// NewThemeRepository 创建主题仓库
func NewThemeRepository(db *gorm.DB) ThemeRepository {
	return &themeRepository{db: db}
}

// LoadAllThemes 从数据库加载所有主题，返回 map[themeID]*Theme
func (r *themeRepository) LoadAllThemes(ctx context.Context) (map[int]*model.Theme, error) {
	var themes []model.Theme
	err := r.db.WithContext(ctx).Find(&themes).Error
	if err != nil {
		return nil, err
	}

	themeMap := make(map[int]*model.Theme, len(themes))
	for i := range themes {
		themeMap[themes[i].ThemeID] = &themes[i]
	}
	return themeMap, nil
}

// InitThemesFromJSON 从 theme.json 文件初始化主题到数据库
func (r *themeRepository) InitThemesFromJSON(ctx context.Context, jsonPath string) error {
	// 读取 JSON 文件
	data, err := os.ReadFile(jsonPath)
	if err != nil {
		return fmt.Errorf("failed to read theme.json: %w", err)
	}

	var themeList model.ThemeListJSON
	if err := json.Unmarshal(data, &themeList); err != nil {
		return fmt.Errorf("failed to parse theme.json: %w", err)
	}

	// 如果数据库已有主题则跳过初始化
	var count int64
	r.db.WithContext(ctx).Model(&model.Theme{}).Count(&count)
	if count > 0 {
		return nil
	}

	// 批量插入主题
	for _, tj := range themeList.ThemeList {
		theme := model.Theme{
			ThemeID:     tj.ThemeID,
			Name:        tj.Name,
			CSS:         tj.CSS,
			Description: tj.Description,
			Cover:       tj.Cover,
			AuthorName:  tj.AuthorName,
			Article:     tj.Article,
			Checked:     tj.Checked,
		}
		if err := r.db.WithContext(ctx).Create(&theme).Error; err != nil {
			return fmt.Errorf("failed to create theme %s: %w", tj.Name, err)
		}
	}

	return nil
}

// GetByID 根据 ThemeID 获取主题
func (r *themeRepository) GetByID(ctx context.Context, themeID int) (*model.Theme, error) {
	var theme model.Theme
	err := r.db.WithContext(ctx).Where("theme_id = ?", themeID).First(&theme).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &theme, nil
}

// GetByName 根据主题名称获取主题（不区分大小写）
func (r *themeRepository) GetByName(ctx context.Context, name string) (*model.Theme, error) {
	var theme model.Theme
	err := r.db.WithContext(ctx).Where("LOWER(name) = LOWER(?)", name).First(&theme).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &theme, nil
}
