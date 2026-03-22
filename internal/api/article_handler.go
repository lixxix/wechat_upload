package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"wechat_upload/internal/model"
	"wechat_upload/internal/repository"
	"wechat_upload/pkg/md2html"
)

// ArticleHandler 文章处理器
type ArticleHandler struct {
	articleRepo repository.ArticleRepository
	themeRepo   repository.ThemeRepository
}

// NewArticleHandler 创建文章处理器
func NewArticleHandler(articleRepo repository.ArticleRepository, themeRepo repository.ThemeRepository) *ArticleHandler {
	return &ArticleHandler{
		articleRepo: articleRepo,
		themeRepo:   themeRepo,
	}
}

// CreateArticleRequest 创建文章请求
type CreateArticleRequest struct {
	Title            string `json:"title" binding:"required"`
	Author           string `json:"author" binding:"required"`
	Digest           string `json:"digest"`
	Content          string `json:"content" binding:"required"`
	ContentSourceURL string `json:"content_source_url"`
	// ThumbMediaID   string `json:"thumb_media_id" binding:"required"`
	ShowCoverPic int    `json:"show_cover_pic"`
	URL          string `json:"url"`
	ThumbURL     string `json:"thumb_url"`
	Public       bool   `json:"public"`
}

// UpdateArticleRequest 更新文章请求
type UpdateArticleRequest struct {
	ID               uint   `json:"id" binding:"required"`
	Title            string `json:"title"`
	Author           string `json:"author"`
	Digest           string `json:"digest"`
	Content          string `json:"content"`
	ContentSourceURL string `json:"content_source_url"`
	ThumbMediaID     string `json:"thumb_media_id"`
	ShowCoverPic     int    `json:"show_cover_pic"`
	URL              string `json:"url"`
	ThumbURL         string `json:"thumb_url"`
	Public           bool   `json:"public"`
}

// ListArticlesRequest 列出文章请求
type ListArticlesRequest struct {
	Offset int `json:"offset" binding:"min=0"`
	Limit  int `json:"limit" binding:"min=1,max=100"`
}

// ArticleListData 文章列表数据
type ArticleListData struct {
	Articles []model.Article `json:"articles"`
	Total    int64           `json:"total"`
	Offset   int             `json:"offset"`
	Limit    int             `json:"limit"`
}

// PreviewArticleRequest 预览文章请求
type PreviewArticleRequest struct {
	ArticleID uint `json:"article_id" binding:"required"`
	ThemeID   int  `json:"theme_id" binding:"required"`
}

// PreviewArticleResponse 预览文章响应
type PreviewArticleResponse struct {
	HTMLContent  string `json:"html_content"`
	ArticleTitle string `json:"article_title"`
	ThemeName    string `json:"theme_name"`
}

// CreateArticle 创建文章处理器
// @Summary      创建文章
// @Description  创建新的文章
// @Tags         article
// @Accept       json
// @Produce      json
// @Param        request body CreateArticleRequest true "文章数据"
// @Success      200  {object}  Response
// @Failure      400  {object}  Response
// @Failure      502  {object}  Response
// @Router       /api/v1/articles [post]
func (h *ArticleHandler) CreateArticle(c *gin.Context) {
	var req CreateArticleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    20001,
			Message: "参数验证失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	// 获取当前用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, Response{
			Code:    20002,
			Message: "未授权访问",
			Data:    nil,
		})
		return
	}

	// 设置默认值的 ShowCoverPic
	showCoverPic := req.ShowCoverPic
	if showCoverPic == 0 {
		showCoverPic = 1
	}

	article := &model.Article{
		Title:            req.Title,
		Author:           req.Author,
		Digest:           req.Digest,
		Content:          req.Content,
		ContentSourceURL: req.ContentSourceURL,
		// ThumbMediaID:     req.ThumbMediaID,
		ShowCoverPic: showCoverPic,
		URL:          req.URL,
		ThumbURL:     req.ThumbURL,
		Public:       req.Public,
		UserID:       userID.(uint),
	}

	if err := h.articleRepo.Create(c.Request.Context(), article); err != nil {
		c.JSON(http.StatusBadGateway, Response{
			Code:    20003,
			Message: "创建文章失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "success",
		Data:    article,
	})
}

// GetArticle 获取文章详情处理器
// @Summary      获取文章详情
// @Description  根据ID获取文章详情
// @Tags         article
// @Accept       json
// @Produce      json
// @Param        id path int true "文章ID"
// @Success      200  {object}  Response
// @Failure      400  {object}  Response
// @Failure      404  {object}  Response
// @Router       /api/v1/articles/{id} [get]
func (h *ArticleHandler) GetArticle(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    20004,
			Message: "无效的文章ID",
			Data:    nil,
		})
		return
	}

	article, err := h.articleRepo.GetByID(c.Request.Context(), uint(id))
	if err != nil {
		c.JSON(http.StatusBadGateway, Response{
			Code:    20005,
			Message: "获取文章失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	if article == nil {
		c.JSON(http.StatusNotFound, Response{
			Code:    20006,
			Message: "文章不存在",
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "success",
		Data:    article,
	})
}

// ListArticles 获取文章列表处理器
// @Summary      获取文章列表
// @Description  分页获取文章列表
// @Tags         article
// @Accept       json
// @Produce      json
// @Param        offset query int false "偏移量" default(0)
// @Param        limit query int false "每页数量" default(10)
// @Success      200  {object}  Response
// @Failure      400  {object}  Response
// @Failure      502  {object}  Response
// @Router       /api/v1/articles [get]
func (h *ArticleHandler) ListArticles(c *gin.Context) {
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	if limit > 100 {
		limit = 100
	}
	if limit < 1 {
		limit = 10
	}
	if offset < 0 {
		offset = 0
	}

	articles, total, err := h.articleRepo.GetAll(c.Request.Context(), offset, limit)
	if err != nil {
		c.JSON(http.StatusBadGateway, Response{
			Code:    20007,
			Message: "获取文章列表失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "success",
		Data: ArticleListData{
			Articles: articles,
			Total:    total,
			Offset:   offset,
			Limit:    limit,
		},
	})
}

// UpdateArticle 更新文章处理器
// @Summary      更新文章
// @Description  根据ID更新文章内容
// @Tags         article
// @Accept       json
// @Produce      json
// @Param        request body UpdateArticleRequest true "文章更新数据"
// @Success      200  {object}  Response
// @Failure      400  {object}  Response
// @Failure      404  {object}  Response
// @Failure      502  {object}  Response
// @Router       /api/v1/articles [put]
func (h *ArticleHandler) UpdateArticle(c *gin.Context) {
	var req UpdateArticleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    20008,
			Message: "参数验证失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	// 获取当前用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, Response{
			Code:    20009,
			Message: "未授权访问",
			Data:    nil,
		})
		return
	}

	// 获取现有文章
	article, err := h.articleRepo.GetByID(c.Request.Context(), req.ID)
	if err != nil {
		c.JSON(http.StatusBadGateway, Response{
			Code:    20010,
			Message: "获取文章失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	if article == nil {
		c.JSON(http.StatusNotFound, Response{
			Code:    20011,
			Message: "文章不存在",
			Data:    nil,
		})
		return
	}

	// 验证是否为文章所有者
	if article.UserID != userID.(uint) {
		c.JSON(http.StatusForbidden, Response{
			Code:    20012,
			Message: "无权限修改此文章",
			Data:    nil,
		})
		return
	}

	// 更新字段
	if req.Title != "" {
		article.Title = req.Title
	}
	if req.Author != "" {
		article.Author = req.Author
	}
	if req.Digest != "" {
		article.Digest = req.Digest
	}
	if req.Content != "" {
		article.Content = req.Content
	}
	if req.ContentSourceURL != "" {
		article.ContentSourceURL = req.ContentSourceURL
	}
	if req.ThumbMediaID != "" {
		article.ThumbMediaID = req.ThumbMediaID
	}
	if req.ShowCoverPic != 0 {
		article.ShowCoverPic = req.ShowCoverPic
	}
	if req.URL != "" {
		article.URL = req.URL
	}
	if req.ThumbURL != "" {
		article.ThumbURL = req.ThumbURL
	}
	article.Public = req.Public

	if err := h.articleRepo.Update(c.Request.Context(), article); err != nil {
		c.JSON(http.StatusBadGateway, Response{
			Code:    20013,
			Message: "更新文章失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "success",
		Data:    article,
	})
}

// DeleteArticle 删除文章处理器
// @Summary      删除文章
// @Description  根据ID删除文章（软删除）
// @Tags         article
// @Accept       json
// @Produce      json
// @Param        id path int true "文章ID"
// @Success      200  {object}  Response
// @Failure      400  {object}  Response
// @Failure      403  {object}  Response
// @Failure      404  {object}  Response
// @Failure      502  {object}  Response
// @Router       /api/v1/articles/{id} [delete]
func (h *ArticleHandler) DeleteArticle(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    20014,
			Message: "无效的文章ID",
			Data:    nil,
		})
		return
	}

	// 获取当前用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, Response{
			Code:    20015,
			Message: "未授权访问",
			Data:    nil,
		})
		return
	}

	// 获取现有文章
	article, err := h.articleRepo.GetByID(c.Request.Context(), uint(id))
	if err != nil {
		c.JSON(http.StatusBadGateway, Response{
			Code:    20016,
			Message: "获取文章失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	if article == nil {
		c.JSON(http.StatusNotFound, Response{
			Code:    20017,
			Message: "文章不存在",
			Data:    nil,
		})
		return
	}

	// 验证是否为文章所有者
	if article.UserID != userID.(uint) {
		c.JSON(http.StatusForbidden, Response{
			Code:    20018,
			Message: "无权限删除此文章",
			Data:    nil,
		})
		return
	}

	if err := h.articleRepo.Delete(c.Request.Context(), uint(id)); err != nil {
		c.JSON(http.StatusBadGateway, Response{
			Code:    20019,
			Message: "删除文章失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "success",
		Data:    nil,
	})
}

// PreviewArticle 预览文章处理器
// @Summary      预览文章
// @Description  使用指定主题预览文章的HTML效果
// @Tags         article
// @Accept       json
// @Produce      json
// @Param        request body PreviewArticleRequest true "预览请求"
// @Success      200  {object}  Response
// @Failure      400  {object}  Response
// @Failure      404  {object}  Response
// @Failure      502  {object}  Response
// @Router       /api/v1/articles/preview [post]
func (h *ArticleHandler) PreviewArticle(c *gin.Context) {
	var req PreviewArticleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    20020,
			Message: "参数验证失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	// 获取当前用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, Response{
			Code:    20021,
			Message: "未授权访问",
			Data:    nil,
		})
		return
	}

	// 获取文章
	article, err := h.articleRepo.GetByID(c.Request.Context(), req.ArticleID)
	if err != nil {
		c.JSON(http.StatusBadGateway, Response{
			Code:    20022,
			Message: "获取文章失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	if article == nil {
		c.JSON(http.StatusNotFound, Response{
			Code:    20023,
			Message: "文章不存在",
			Data:    nil,
		})
		return
	}

	// 验证是否为文章所有者
	if article.UserID != userID.(uint) {
		c.JSON(http.StatusForbidden, Response{
			Code:    20024,
			Message: "无权限预览此文章",
			Data:    nil,
		})
		return
	}

	// 获取主题
	theme, err := h.themeRepo.GetByID(c.Request.Context(), req.ThemeID)
	if err != nil {
		c.JSON(http.StatusBadGateway, Response{
			Code:    20025,
			Message: "获取主题失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	if theme == nil {
		c.JSON(http.StatusNotFound, Response{
			Code:    20026,
			Message: "主题不存在",
			Data:    nil,
		})
		return
	}

	// 转换 markdown 到 HTML
	htmlContent, err := md2html.Convert(article.Content, md2html.Options{
		WeChatMode: true,
		Theme:      theme,
		Compress:   true,
	})
	if err != nil {
		c.JSON(http.StatusBadGateway, Response{
			Code:    20027,
			Message: "转换失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "success",
		Data: PreviewArticleResponse{
			HTMLContent:  htmlContent,
			ArticleTitle: article.Title,
			ThemeName:    theme.Name,
		},
	})
}
