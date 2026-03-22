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

// ==================== 素材管理 ====================

// ListMaterialRequest 批量获取素材请求参数
type ListMaterialRequest struct {
	Type   string `json:"type" binding:"required"`
	Offset int    `json:"offset" binding:"min=0"`
	Count  int    `json:"count" binding:"required,min=1,max=20"`
}

// GetMaterialRequest 获取素材请求参数
type GetMaterialRequest struct {
	MediaID string `json:"media_id" binding:"required"`
}

// DeleteMaterialRequest 删除素材请求参数
type DeleteMaterialRequest struct {
	MediaID string `json:"media_id" binding:"required"`
}

// UploadMaterialRequest 上传素材查询参数
type UploadMaterialRequest struct {
	Type         string `form:"type" binding:"required"`
	Title        string `form:"title,omitempty"`
	Introduction string `form:"introduction,omitempty"`
}

// ListMaterials 批量获取永久素材列表
// @Summary      批量获取永久素材列表
// @Description  分页获取指定类型的永久素材列表
// @Tags         material
// @Accept       json
// @Produce      json
// @Param        request body ListMaterialRequest true "type, offset, count"
// @Success      200  {object}  Response
// @Failure      400  {object}  Response
// @Failure      502  {object}  Response
// @Router       /api/v1/material/list [post]
func (h *ImageHandler) ListMaterials(c *gin.Context) {
	var req ListMaterialRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    40001,
			Message: "参数验证失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	// 验证素材类型
	validTypes := map[string]bool{
		"image": true,
		"voice": true,
		"video": true,
		"thumb": true,
	}
	if !validTypes[req.Type] {
		c.JSON(http.StatusBadRequest, Response{
			Code:    40002,
			Message: "无效的素材类型，支持的类型: image, voice, video, thumb",
			Data:    nil,
		})
		return
	}

	sdkClient, err := h.getSDKClient(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    40003,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	result, err := sdkClient.BatchGetMaterial(req.Type, req.Offset, req.Count)
	if err != nil {
		c.JSON(http.StatusBadGateway, Response{
			Code:    40004,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "success",
		Data:    result,
	})
}

// GetMaterial 获取永久素材
// @Summary      获取永久素材
// @Description  根据media_id获取永久素材
// @Tags         material
// @Accept       json
// @Produce      json,application/octet-stream
// @Param        request body GetMaterialRequest true "media_id"
// @Success      200  {object}  Response
// @Failure      400  {object}  Response
// @Failure      502  {object}  Response
// @Router       /api/v1/material/get [post]
func (h *ImageHandler) GetMaterial(c *gin.Context) {
	var req GetMaterialRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    40005,
			Message: "参数验证失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	sdkClient, err := h.getSDKClient(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    40006,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	result, err := sdkClient.GetMaterial(req.MediaID)
	if err != nil {
		c.JSON(http.StatusBadGateway, Response{
			Code:    40007,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	// 如果是二进制内容，直接返回
	if result.IsBinary {
		c.DataFromReader(http.StatusOK, int64(len(result.Body)), result.Header.Get("Content-Type"), bytes.NewReader(result.Body), nil)
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "success",
		Data:    result,
	})
}

// DeleteMaterial 删除永久素材
// @Summary      删除永久素材
// @Description  根据media_id删除永久素材
// @Tags         material
// @Accept       json
// @Produce      json
// @Param        request body DeleteMaterialRequest true "media_id"
// @Success      200  {object}  Response
// @Failure      400  {object}  Response
// @Failure      502  {object}  Response
// @Router       /api/v1/material/delete [post]
func (h *ImageHandler) DeleteMaterial(c *gin.Context) {
	var req DeleteMaterialRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    40008,
			Message: "参数验证失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	sdkClient, err := h.getSDKClient(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    40009,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	result, err := sdkClient.DeleteMaterial(req.MediaID)
	if err != nil {
		c.JSON(http.StatusBadGateway, Response{
			Code:    40010,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "success",
		Data:    result,
	})
}

// validateFileSize 验证文件大小
func validateFileSize(size int64, materialType string) error {
	limits := map[string]int64{
		"image": 10 * 1024 * 1024,   // 10MB
		"voice": 2 * 1024 * 1024,    // 2MB
		"video": 1024 * 1024 * 1024, // 1GB
		"thumb": 64 * 1024,          // 64KB
	}

	limit, ok := limits[materialType]
	if !ok {
		return fmt.Errorf("未知的素材类型: %s", materialType)
	}

	if size > limit {
		return fmt.Errorf("文件大小超过限制: %s 最大 %dMB", materialType, limit/(1024*1024))
	}

	return nil
}

// UploadMaterial 上传永久素材
// @Summary      上传永久素材
// @Description  上传永久素材（图片、语音、视频、缩略图）
// @Tags         material
// @Accept       multipart/form-data
// @Produce      json
// @Param        type formData string true "素材类型: image, voice, video, thumb"
// @Param        title formData string false "标题（视频素材必填）"
// @Param        introduction formData string false "简介（视频素材必填）"
// @Param        media formData file true "媒体文件"
// @Success      200  {object}  Response
// @Failure      400  {object}  Response
// @Failure      502  {object}  Response
// @Router       /api/v1/material/upload [post]
func (h *ImageHandler) UploadMaterial(c *gin.Context) {
	var req UploadMaterialRequest
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    40011,
			Message: "参数验证失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	// 验证素材类型
	validTypes := map[string]bool{
		"image": true,
		"voice": true,
		"video": true,
		"thumb": true,
	}
	if !validTypes[req.Type] {
		c.JSON(http.StatusBadRequest, Response{
			Code:    40012,
			Message: "无效的素材类型，支持的类型: image, voice, video, thumb",
			Data:    nil,
		})
		return
	}

	// 获取上传文件
	fileHeader, err := c.FormFile("media")
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    40013,
			Message: "获取上传文件失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	// 验证文件大小
	if err := validateFileSize(fileHeader.Size, req.Type); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    40014,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	// 打开文件
	file, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    40015,
			Message: "打开文件失败: " + err.Error(),
			Data:    nil,
		})
		return
	}
	defer file.Close()

	// 读取文件内容
	data, err := io.ReadAll(file)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    40016,
			Message: "读取文件失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	sdkClient, err := h.getSDKClient(c)
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    40017,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	// 视频类型需要描述信息
	var videoDesc *wechat.VideoDescription
	if req.Type == "video" {
		if req.Title == "" || req.Introduction == "" {
			c.JSON(http.StatusBadRequest, Response{
				Code:    40018,
				Message: "视频素材需要提供标题和简介",
				Data:    nil,
			})
			return
		}
		videoDesc = &wechat.VideoDescription{
			Title:        req.Title,
			Introduction: req.Introduction,
		}
	}

	result, err := sdkClient.AddMaterial(bytes.NewReader(data), fileHeader.Filename, wechat.MaterialType(req.Type), videoDesc)
	if err != nil {
		c.JSON(http.StatusBadGateway, Response{
			Code:    40019,
			Message: "上传到微信失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "success",
		Data:    result,
	})
}
