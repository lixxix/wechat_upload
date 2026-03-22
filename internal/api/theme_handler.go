package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"wechat_upload/internal/repository"
)

// ThemeHandler 主题处理器
type ThemeHandler struct {
	themeRepo repository.ThemeRepository
}

// NewThemeHandler 创建主题处理器
func NewThemeHandler(themeRepo repository.ThemeRepository) *ThemeHandler {
	return &ThemeHandler{themeRepo: themeRepo}
}

// ThemeListData 主题列表数据
type ThemeListData struct {
	Themes []ThemeItem `json:"themes"`
}

// ThemeItem 主题项
type ThemeItem struct {
	ID          uint   `json:"id"`
	ThemeID     int    `json:"theme_id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Cover       string `json:"cover"`
	AuthorName  string `json:"author_name"`
}

// ListThemes 获取主题列表处理器
// @Summary      获取主题列表
// @Description  获取所有可用的预览主题
// @Tags         theme
// @Accept       json
// @Produce      json
// @Success      200  {object}  Response
// @Failure      502  {object}  Response
// @Router       /api/v1/themes [get]
func (h *ThemeHandler) ListThemes(c *gin.Context) {
	themes, err := h.themeRepo.LoadAllThemes(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusBadGateway, Response{
			Code:    30001,
			Message: "获取主题列表失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	var themeItems []ThemeItem
	for _, theme := range themes {
		themeItems = append(themeItems, ThemeItem{
			ID:          theme.ID,
			ThemeID:     theme.ThemeID,
			Name:        theme.Name,
			Description: theme.Description,
			Cover:       theme.Cover,
			AuthorName:  theme.AuthorName,
		})
	}

	c.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "success",
		Data: ThemeListData{
			Themes: themeItems,
		},
	})
}
