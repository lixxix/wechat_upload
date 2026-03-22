package api

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"wechat_upload/internal/middleware"
	"wechat_upload/internal/model"
	"wechat_upload/internal/repository"
	"wechat_upload/internal/wechat"
)

// ImageHandler 图片处理器
type ImageHandler struct {
	imageRepo      repository.UploadedImageRepository
	userRepo       repository.UserRepository
	sdkManager     wechat.SDKManager
	materialClient *wechat.MaterialClient
	useSDK         bool
}

// NewImageHandler 创建图片处理器
func NewImageHandler(imageRepo repository.UploadedImageRepository, userRepo repository.UserRepository, sdkManager wechat.SDKManager) *ImageHandler {
	return &ImageHandler{
		imageRepo:  imageRepo,
		userRepo:   userRepo,
		sdkManager: sdkManager,
		useSDK:     sdkManager != nil,
	}
}

// getSDKClient 获取当前用户的 SDK 客户端
// 优先级：1. Header 凭证 > 2. 管理员代操作 > 3. 当前用户配置
func (h *ImageHandler) getSDKClient(c *gin.Context) (*wechat.SDKClient, error) {
	// 优先级1: 检查 Header 是否直接传了 AppID 和 AppSecret
	appID := c.GetHeader("X-Wx-AppID")
	appSecret := c.GetHeader("X-Wx-AppSecret")
	if appID != "" && appSecret != "" {
		return h.sdkManager.GetClientByCredentials(appID, appSecret)
	}

	currentUser := middleware.GetUser(c)

	// 优先级2: 检查是否为管理员代操作
	targetUserID := middleware.GetEffectiveUserID(c)
	currentUserID := middleware.GetUserID(c)

	if targetUserID != currentUserID && h.userRepo != nil && currentUser != nil {
		// 管理员代操作，使用目标用户的配置
		user, err := h.userRepo.GetUserWithWeChatConfig(c.Request.Context(), targetUserID)
		if err != nil {
			return nil, fmt.Errorf("获取目标用户信息失败: %w", err)
		}
		if user == nil || user.WeChatConfig == nil {
			return nil, fmt.Errorf("目标用户未配置微信公众平台账号")
		}
		return h.sdkManager.GetClient(user.WeChatConfig)
	}

	// 优先级3: 使用当前用户配置
	if currentUser == nil || currentUser.WeChatConfig == nil {
		return nil, fmt.Errorf("用户未配置微信公众平台账号")
	}
	return h.sdkManager.GetClient(currentUser.WeChatConfig)
}

// UploadImageWithCheckRequest 上传图片请求（带检查）
type UploadImageWithCheckRequest struct {
	ImageURL string `json:"image_url" binding:"required,url"`
	Type     string `json:"type" binding:"required,oneof=image thumb"`
}

// UploadImageResponse 上传图片响应
type UploadImageResponse struct {
	MediaID string `json:"media_id"`
	URL     string `json:"url"`
	Cached  bool   `json:"cached"`
}

// UploadImageWithCheck 上传图片到微信（带缓存检查）
// @Summary      上传图片到微信（带检查）
// @Description  检查图片是否已上传，已上传则直接返回，否则下载并上传到微信
// @Tags         image
// @Accept       json
// @Produce      json
// @Param        request body UploadImageWithCheckRequest true "图片URL和类型"
// @Success      200  {object}  Response
// @Failure      400  {object}  Response
// @Failure      502  {object}  Response
// @Router       /api/v1/images/upload [post]
func (h *ImageHandler) UploadImageWithCheck(c *gin.Context) {
	var req UploadImageWithCheckRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    30001,
			Message: "参数验证失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	// 获取当前用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, Response{
			Code:    30002,
			Message: "未授权访问",
			Data:    nil,
		})
		return
	}

	ctx := c.Request.Context()

	// 获取 SDK 客户端
	sdkClient, err := h.getSDKClient(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    30002,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	// 检查是否已上传过此图片
	existing, err := h.imageRepo.GetByOriginalURL(ctx, userID.(uint), req.ImageURL)
	if err != nil {
		c.JSON(http.StatusBadGateway, Response{
			Code:    30003,
			Message: "查询图片记录失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	// 如果已上传过，直接返回缓存结果
	if existing != nil && existing.MediaID != "" {
		c.JSON(http.StatusOK, Response{
			Code:    0,
			Message: "success",
			Data: UploadImageResponse{
				MediaID: existing.MediaID,
				URL:     existing.WeChatURL,
				Cached:  true,
			},
		})
		return
	}

	// 下载图片
	imageData, err := h.downloadImage(req.ImageURL)
	if err != nil {
		c.JSON(http.StatusBadGateway, Response{
			Code:    30004,
			Message: "下载图片失败: " + err.Error(),
			Data:    nil,
		})
		return
	}
	defer imageData.Close()

	// 上传到微信
	materialType := wechat.MaterialType(req.Type)
	result, err := sdkClient.AddMaterial(imageData, req.ImageURL, materialType, nil)
	if err != nil {
		c.JSON(http.StatusBadGateway, Response{
			Code:    30005,
			Message: "上传到微信失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	// 保存记录
	uploadedImage := &model.UploadedImage{
		UserID:       userID.(uint),
		OriginalURL:  req.ImageURL,
		WeChatURL:    result.URL,
		MediaID:      result.MediaID,
		Filename:     req.ImageURL,
		MaterialType: model.MaterialType(req.Type),
	}

	if err := h.imageRepo.Create(ctx, uploadedImage); err != nil {
		// 记录保存失败，但上传成功了，返回上传结果
		fmt.Printf("警告: 保存图片记录失败: %v\n", err)
	}

	c.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "success",
		Data: UploadImageResponse{
			MediaID: result.MediaID,
			URL:     result.URL,
			Cached:  false,
		},
	})
}

// downloadImage 下载图片
func (h *ImageHandler) downloadImage(url string) (io.ReadCloser, error) {
	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("下载图片失败: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("下载图片失败，状态码: %d", resp.StatusCode)
	}

	return resp.Body, nil
}

// UploadImageRequest 上传本地图片请求
type UploadImageRequest struct {
	Type string `form:"type" binding:"required,oneof=image thumb"`
}

// UploadLocalImage 上传本地图片文件到微信
// @Summary      上传本地图片到微信
// @Description  上传本地图片文件到微信永久素材库
// @Tags         image
// @Accept       multipart/form-data
// @Produce      json
// @Param        type formData string true "素材类型: image, thumb"
// @Param        media formData file true "图片文件"
// @Success      200  {object}  Response
// @Failure      400  {object}  Response
// @Failure      502  {object}  Response
// @Router       /api/v1/images/upload-local [post]
func (h *ImageHandler) UploadLocalImage(c *gin.Context) {
	var req UploadImageRequest
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    30006,
			Message: "参数验证失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	// 获取当前用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, Response{
			Code:    30007,
			Message: "未授权访问",
			Data:    nil,
		})
		return
	}

	// 获取 SDK 客户端
	sdkClient, err := h.getSDKClient(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    30007,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	// 获取上传文件
	fileHeader, err := c.FormFile("media")
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    30008,
			Message: "获取上传文件失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	// 打开文件
	file, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    30009,
			Message: "打开文件失败: " + err.Error(),
			Data:    nil,
		})
		return
	}
	defer file.Close()

	// 读取文件内容（用于计算大小和创建新的 reader）
	data, err := io.ReadAll(file)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    30010,
			Message: "读取文件失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	// 上传到微信
	materialType := wechat.MaterialType(req.Type)
	result, err := sdkClient.AddMaterial(bytes.NewReader(data), fileHeader.Filename, materialType, nil)
	if err != nil {
		c.JSON(http.StatusBadGateway, Response{
			Code:    30011,
			Message: "上传到微信失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	ctx := context.Background()

	// 保存记录（使用微信 URL 作为 original_url）
	uploadedImage := &model.UploadedImage{
		UserID:       userID.(uint),
		OriginalURL:  result.URL, // 本地上传时，original_url 就是微信返回的 URL
		WeChatURL:    result.URL,
		MediaID:      result.MediaID,
		Filename:     fileHeader.Filename,
		FileSize:     len(data),
		MaterialType: model.MaterialType(req.Type),
	}

	if err := h.imageRepo.Create(ctx, uploadedImage); err != nil {
		fmt.Printf("警告: 保存图片记录失败: %v\n", err)
	}

	c.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "success",
		Data: UploadImageResponse{
			MediaID: result.MediaID,
			URL:     result.URL,
			Cached:  false,
		},
	})
}

// ListImages 获取用户的图片列表
type ListImagesRequest struct {
	Offset int `form:"offset" binding:"min=0"`
	Limit  int `form:"limit" binding:"min=1,max=100"`
}

// ListImagesData 图片列表数据
type ListImagesData struct {
	Images []model.UploadedImage `json:"images"`
	Total  int64                 `json:"total"`
	Offset int                   `json:"offset"`
	Limit  int                   `json:"limit"`
}

// ListImages 获取图片列表
// @Summary      获取图片列表
// @Description  获取当前用户上传到微信的图片列表
// @Tags         image
// @Accept       json
// @Produce      json
// @Param        offset query int false "偏移量" default(0)
// @Param        limit query int false "每页数量" default(20)
// @Success      200  {object}  Response
// @Failure      400  {object}  Response
// @Failure      502  {object}  Response
// @Router       /api/v1/images [get]
func (h *ImageHandler) ListImages(c *gin.Context) {
	var req ListImagesRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    30012,
			Message: "参数验证失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	// 获取当前用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, Response{
			Code:    30013,
			Message: "未授权访问",
			Data:    nil,
		})
		return
	}

	// 设置默认值
	if req.Limit == 0 {
		req.Limit = 20
	}
	if req.Limit > 100 {
		req.Limit = 100
	}
	if req.Offset < 0 {
		req.Offset = 0
	}

	ctx := c.Request.Context()
	images, total, err := h.imageRepo.GetByUserID(ctx, userID.(uint), req.Offset, req.Limit)
	if err != nil {
		c.JSON(http.StatusBadGateway, Response{
			Code:    30014,
			Message: "获取图片列表失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "success",
		Data: ListImagesData{
			Images: images,
			Total:  total,
			Offset: req.Offset,
			Limit:  req.Limit,
		},
	})
}
