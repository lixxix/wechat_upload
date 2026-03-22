package api

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"wechat_upload/internal/middleware"
	"wechat_upload/internal/model"
	"wechat_upload/internal/repository"
	"wechat_upload/internal/wechat"
	"wechat_upload/pkg/md2html"
)

// PublishHandler 发布处理器
type PublishHandler struct {
	articleRepo repository.ArticleRepository
	themeRepo   repository.ThemeRepository
	imageRepo   repository.UploadedImageRepository
	sdkManager  wechat.SDKManager
}

// NewPublishHandler 创建发布处理器
func NewPublishHandler(
	articleRepo repository.ArticleRepository,
	themeRepo repository.ThemeRepository,
	imageRepo repository.UploadedImageRepository,
	sdkManager wechat.SDKManager,
) *PublishHandler {
	return &PublishHandler{
		articleRepo: articleRepo,
		themeRepo:   themeRepo,
		imageRepo:   imageRepo,
		sdkManager:  sdkManager,
	}
}

// getSDKClient 获取当前用户的 SDK 客户端
// 优先级：1. Header 凭证 > 2. 当前用户配置
func (h *PublishHandler) getSDKClient(c *gin.Context) (*wechat.SDKClient, error) {
	// 优先级1: 检查 Header 是否直接传了 AppID 和 AppSecret
	appID := c.GetHeader("X-Wx-AppID")
	appSecret := c.GetHeader("X-Wx-AppSecret")
	if appID != "" && appSecret != "" {
		return h.sdkManager.GetClientByCredentials(appID, appSecret)
	}

	// 优先级2: 使用当前用户配置
	user := middleware.GetUser(c)
	if user == nil || user.WeChatConfig == nil {
		return nil, fmt.Errorf("用户未配置微信公众平台账号")
	}
	return h.sdkManager.GetClient(user.WeChatConfig)
}

// PublishArticleRequest 发布文章请求
type PublishArticleRequest struct {
	ArticleID uint `json:"article_id" binding:"required"`
	ThemeID   int  `json:"theme_id" binding:"required"`
}

// PublishArticleResponse 发布文章响应
type PublishArticleResponse struct {
	MediaID    string `json:"media_id"`    // 封面图 media_id
	DraftID    string `json:"draft_id"`    // 微信草稿 ID
	ThumbURL   string `json:"thumb_url"`   // 封面图 URL
	ImageCount int    `json:"image_count"` // 上传的图片数量
	IsUpdate   bool   `json:"is_update"`   // 是否为更新操作
}

// PublishArticle 发布文章到微信
// @Summary      发布文章到微信
// @Description  将文章发布到微信草稿箱，包括图片上传和markdown到html转换
// @Tags         publish
// @Accept       json
// @Produce      json
// @Param        request body PublishArticleRequest true "发布请求"
// @Success      200  {object}  Response
// @Failure      400  {object}  Response
// @Failure      404  {object}  Response
// @Failure      502  {object}  Response
// @Router       /api/v1/articles/publish [post]
func (h *PublishHandler) PublishArticle(c *gin.Context) {
	var req PublishArticleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    40001,
			Message: "参数验证失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	// 获取当前用户ID（登录用户）
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, Response{
			Code:    40002,
			Message: "未授权访问",
			Data:    nil,
		})
		return
	}
	userIDUint := userID.(uint)

	// 获取 SDK 客户端
	sdkClient, err := h.getSDKClient(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    40002,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	ctx := c.Request.Context()

	// 获取文章
	article, err := h.articleRepo.GetByID(ctx, req.ArticleID)
	if err != nil {
		c.JSON(http.StatusBadGateway, Response{
			Code:    40003,
			Message: "获取文章失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	if article == nil {
		c.JSON(http.StatusNotFound, Response{
			Code:    40004,
			Message: "文章不存在",
			Data:    nil,
		})
		return
	}

	// 验证是否为文章所有者
	if article.UserID != userID.(uint) {
		c.JSON(http.StatusForbidden, Response{
			Code:    40005,
			Message: "无权限发布此文章",
			Data:    nil,
		})
		return
	}

	// 校验 thumb_media_id
	// if article.ThumbMediaID == "" {
	// 	c.JSON(http.StatusBadRequest, Response{
	// 		Code:    40006,
	// 		Message: "请先上传封面图，获取 thumb_media_id",
	// 		Data:    nil,
	// 	})
	// 	return
	// }

	// 获取主题
	theme, err := h.themeRepo.GetByID(ctx, req.ThemeID)
	if err != nil {
		c.JSON(http.StatusBadGateway, Response{
			Code:    40007,
			Message: "获取主题失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	if theme == nil {
		c.JSON(http.StatusNotFound, Response{
			Code:    40008,
			Message: "主题不存在",
			Data:    nil,
		})
		return
	}

	// 判断是更新还是新建草稿
	isUpdate := article.DraftID != ""

	// 确保封面图已上传到微信
	// 注意：当更新草稿时，必须重新上传封面图以获取新的 media_id
	// 因为 WeChat UpdateDraft API 不接受之前使用过的 thumb_media_id
	thumbMediaID, err := h.ensureThumbMediaID(ctx, sdkClient, userIDUint, article.ThumbURL, article.ThumbMediaID, isUpdate)
	if err != nil {
		c.JSON(http.StatusBadGateway, Response{
			Code:    40012,
			Message: "处理封面图失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	// 替换 markdown 中的图片为微信图片 URL
	processedContent, imageCount, err := h.replaceImagesInMarkdown(ctx, sdkClient, userIDUint, article.Content)
	if err != nil {
		c.JSON(http.StatusBadGateway, Response{
			Code:    40009,
			Message: "处理文章图片失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	// 转换 markdown 到 HTML
	htmlContent, err := md2html.Convert(processedContent, md2html.Options{
		WeChatMode: true,
		Theme:      theme,
		Compress:   true,
	})
	if err != nil {
		c.JSON(http.StatusBadGateway, Response{
			Code:    40010,
			Message: "转换 HTML 失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	// 构建微信草稿文章
	draftArticle := wechat.Article{
		Title:              article.Title,
		Author:             article.Author,
		Digest:             article.Digest,
		Content:            htmlContent,
		ContentSourceURL:   article.ContentSourceURL,
		ThumbMediaID:       thumbMediaID,
		NeedOpenComment:    1,
		OnlyFansCanComment: 0,
	}

	log.Printf("[Publish] 开始发布文章: id=%d, title=%s, thumb_media_id=%s, draft_id=%s, is_update=%v, content_length=%d",
		article.ID, article.Title, thumbMediaID, article.DraftID, isUpdate, len(htmlContent))
	log.Printf("[Publish] 发送给微信的参数: article_type=news, title=%s, author=%s, digest=%s, content_source_url=%s, thumb_media_id=%s, need_open_comment=1, only_fans_can_comment=0",
		article.Title, article.Author, article.Digest, article.ContentSourceURL, thumbMediaID)

	var draftResp *wechat.DraftAddResponse
	if isUpdate {
		// 更新已有草稿
		log.Printf("[Publish] 准备更新微信草稿箱... draft_id=%s", article.DraftID)
		_, err = sdkClient.UpdateDraft(article.DraftID, 0, &draftArticle)
		if err != nil {
			log.Printf("[Publish] 更新微信草稿箱失败: %v", err)
			c.JSON(http.StatusBadGateway, Response{
				Code:    40011,
				Message: "更新微信草稿失败: " + err.Error(),
				Data:    nil,
			})
			return
		}
		log.Printf("[Publish] 更新成功，draft_id=%s", article.DraftID)
	} else {
		// 创建新草稿
		log.Printf("[Publish] 准备上传到微信草稿箱...")
		draftResp, err = sdkClient.AddDraft([]wechat.Article{draftArticle})
		if err != nil {
			log.Printf("[Publish] 上传到微信草稿箱失败: %v", err)
			c.JSON(http.StatusBadGateway, Response{
				Code:    40011,
				Message: "上传到微信草稿失败: " + err.Error(),
				Data:    nil,
			})
			return
		}
		log.Printf("[Publish] 上传成功，draftResp.MediaID=%s", draftResp.MediaID)
	}

	// 更新文章的草稿箱信息
	now := time.Now()
	if draftResp != nil {
		article.DraftID = draftResp.MediaID
	}
	article.PublishedAt = now
	article.Public = true // 标记为已发布
	// 更新封面图 media_id（如果新上传了封面图）
	if thumbMediaID != article.ThumbMediaID {
		article.ThumbMediaID = thumbMediaID
	}
	if err := h.articleRepo.Update(ctx, article); err != nil {
		log.Printf("[Publish] 更新文章草稿信息失败: %v", err)
		// 不影响主流程，仅记录日志
	}

	c.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "success",
		Data: PublishArticleResponse{
			MediaID:    thumbMediaID,
			DraftID:    article.DraftID,
			ThumbURL:   article.ThumbURL,
			ImageCount: imageCount,
			IsUpdate:   isUpdate,
		},
	})
}

// replaceImagesInMarkdown 替换 markdown 中的图片为微信图片 URL
func (h *PublishHandler) replaceImagesInMarkdown(ctx context.Context, sdkClient *wechat.SDKClient, userID uint, markdown string) (string, int, error) {
	// 匹配 markdown 图片语法: ![alt](url)
	imgRegex := regexp.MustCompile(`!\[([^\]]*)\]\(([^)]+)\)`)

	// 找出所有图片 URL
	urls := imgRegex.FindAllStringSubmatch(markdown, -1)
	if len(urls) == 0 {
		log.Printf("[Publish] 文章中没有图片")
		return markdown, 0, nil
	}
	log.Printf("[Publish] 发现 %d 个图片", len(urls))

	// 去重
	urlMap := make(map[string]bool)
	for _, match := range urls {
		if len(match) == 3 {
			urlMap[match[2]] = true
		}
	}

	// 上传每个图片并记录 URL 映射
	urlToMediaID := make(map[string]struct {
		mediaID string
		url     string
	})

	for url := range urlMap {
		log.Printf("[Publish] 处理图片: %s", url)
		// 检查是否已上传
		existing, err := h.imageRepo.GetByOriginalURL(ctx, userID, url)
		if err != nil {
			return "", 0, fmt.Errorf("查询图片记录失败: %w", err)
		}

		if existing != nil && existing.MediaID != "" {
			// 已上传，使用缓存
			urlToMediaID[url] = struct {
				mediaID string
				url     string
			}{existing.MediaID, existing.WeChatURL}
			continue
		}

		// 需要上传
		mediaID, wechatURL, err := h.uploadImageToWeChat(ctx, sdkClient, userID, url)
		if err != nil {
			// 记录错误但继续处理其他图片
			fmt.Printf("警告: 上传图片失败 [%s]: %v\n", url, err)
			continue
		}

		urlToMediaID[url] = struct {
			mediaID string
			url     string
		}{mediaID, wechatURL}
	}

	// 替换 markdown 中的图片 URL
	result := markdown
	for originalURL, data := range urlToMediaID {
		// 只替换 URL，保持 alt 文本和格式
		result = strings.ReplaceAll(result, originalURL, data.url)
	}

	return result, len(urlToMediaID), nil
}

// uploadImageToWeChat 上传单张图片到微信
func (h *PublishHandler) uploadImageToWeChat(ctx context.Context, sdkClient *wechat.SDKClient, userID uint, imageURL string) (mediaID, wechatURL string, err error) {
	// 下载图片
	client := &http.Client{}
	resp, err := client.Get(imageURL)
	if err != nil {
		return "", "", fmt.Errorf("下载图片失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("下载图片失败，状态码: %d", resp.StatusCode)
	}

	// 上传到微信
	result, err := sdkClient.AddMaterial(resp.Body, imageURL, wechat.MaterialTypeImage, nil)
	if err != nil {
		return "", "", fmt.Errorf("上传到微信失败: %w", err)
	}

	// 保存记录
	uploadedImage := &model.UploadedImage{
		UserID:       userID,
		OriginalURL:  imageURL,
		WeChatURL:    result.URL,
		MediaID:      result.MediaID,
		Filename:     imageURL,
		MaterialType: model.MaterialTypeImage,
	}

	if err := h.imageRepo.Create(ctx, uploadedImage); err != nil {
		// 保存失败不影响主流程
		fmt.Printf("警告: 保存图片记录失败: %v\n", err)
	}

	return result.MediaID, result.URL, nil
}

// ensureThumbMediaID 确保封面图已上传到微信，返回 media_id
// 当 isUpdate 为 true 时，强制重新上传以获取新的 media_id
func (h *PublishHandler) ensureThumbMediaID(ctx context.Context, sdkClient *wechat.SDKClient, userID uint, thumbURL string, currentMediaID string, isUpdate bool) (string, error) {
	// 如果没有封面图 URL，返回当前的 media_id（可能为空）
	if thumbURL == "" {
		return currentMediaID, nil
	}

	// 检查是否已上传
	existing, err := h.imageRepo.GetByOriginalURL(ctx, userID, thumbURL)
	if err != nil {
		return "", fmt.Errorf("查询封面图记录失败: %w", err)
	}

	// 当更新草稿时，必须重新上传封面图以获取新的 media_id
	// WeChat UpdateDraft API 不接受之前使用过的 thumb_media_id
	if existing != nil && existing.MediaID != "" && !isUpdate {
		log.Printf("[Publish] 封面图已存在: url=%s, media_id=%s", thumbURL, existing.MediaID)
		return existing.MediaID, nil
	}

	// 需要上传
	mediaID, wechatURL, err := h.uploadThumbToWeChat(ctx, sdkClient, userID, thumbURL)
	if err != nil {
		return "", err
	}

	log.Printf("[Publish] 封面图上传成功: url=%s, media_id=%s, wechat_url=%s", thumbURL, mediaID, wechatURL)
	return mediaID, nil
}

// uploadThumbToWeChat 上传封面图到微信
func (h *PublishHandler) uploadThumbToWeChat(ctx context.Context, sdkClient *wechat.SDKClient, userID uint, imageURL string) (mediaID, wechatURL string, err error) {
	client := &http.Client{}
	resp, err := client.Get(imageURL)
	if err != nil {
		return "", "", fmt.Errorf("下载封面图失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", "", fmt.Errorf("下载封面图失败，状态码: %d", resp.StatusCode)
	}

	// 上传为封面图类型
	result, err := sdkClient.AddMaterial(resp.Body, imageURL, wechat.MaterialTypeThumb, nil)
	if err != nil {
		return "", "", fmt.Errorf("上传封面图到微信失败: %w", err)
	}

	// 保存记录
	uploadedImage := &model.UploadedImage{
		UserID:       userID,
		OriginalURL:  imageURL,
		WeChatURL:    result.URL,
		MediaID:      result.MediaID,
		Filename:     imageURL,
		MaterialType: model.MaterialTypeThumb,
	}

	if err := h.imageRepo.Create(ctx, uploadedImage); err != nil {
		log.Printf("[Publish] 保存封面图记录失败: %v", err)
	}

	return result.MediaID, result.URL, nil
}
