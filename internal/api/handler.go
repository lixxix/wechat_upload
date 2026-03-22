package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"wechat_upload/internal/middleware"
	"wechat_upload/internal/repository"
	"wechat_upload/internal/wechat"
)

// Response 标准API响应结构
type Response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

// TokenData token数据
type TokenData struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"`
}

// HealthData 健康检查数据
type HealthData struct {
	Status    string `json:"status"`
	Timestamp string `json:"timestamp"`
}

// Handler HTTP处理器
type Handler struct {
	tokenManager   *wechat.TokenManager
	materialClient *wechat.MaterialClient
	draftClient    *wechat.DraftClient
	sdkManager     wechat.SDKManager
	userRepo       repository.UserRepository
	useSDK         bool
}

// NewHandler 创建处理器（旧版，使用自定义实现）
func NewHandler(tokenManager *wechat.TokenManager, materialClient *wechat.MaterialClient, draftClient *wechat.DraftClient) *Handler {
	return &Handler{
		tokenManager:   tokenManager,
		materialClient: materialClient,
		draftClient:    draftClient,
		useSDK:         false,
	}
}

// NewSDKHandler 创建处理器（新版，使用SDK，按用户配置）
func NewSDKHandler(sdkManager wechat.SDKManager, userRepo repository.UserRepository) *Handler {
	return &Handler{
		sdkManager: sdkManager,
		userRepo:   userRepo,
		useSDK:     true,
	}
}

// getSDKClient 获取当前用户的 SDK 客户端
// 优先级：1. Header 凭证 > 2. 管理员代操作 > 3. 当前用户配置
func (h *Handler) getSDKClient(c *gin.Context) (*wechat.SDKClient, error) {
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

// SetupRoutes 设置路由
func (h *Handler) SetupRoutes(router *gin.Engine) {
	// 健康检查
	router.GET("/health", h.HealthCheck)

	// API v1
	v1 := router.Group("/api/v1")
	{
		v1.GET("/token", h.GetToken)
		// 素材管理API
		v1.POST("/material/get", h.GetMaterial)
		v1.POST("/material/upload", h.UploadMaterial)
		v1.POST("/material/delete", h.DeleteMaterial)
		v1.POST("/material/list", h.ListMaterials)
		// 草稿管理API
		v1.POST("/draft/add", h.AddDraft)
		v1.POST("/draft/update", h.UpdateDraft)
		v1.POST("/draft/delete", h.DeleteDraft)
		v1.POST("/draft/list", h.ListDrafts)
		v1.POST("/draft/get", h.GetDraft)
	}

	// 404处理
	router.NoRoute(h.NotFound)
}

// HealthCheck 健康检查处理器
// @Summary      健康检查
// @Description  返回服务健康状态
// @Tags         health
// @Accept       json
// @Produce      json
// @Success      200  {object}  Response
// @Router       /health [get]
func (h *Handler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "success",
		Data: HealthData{
			Status:    "ok",
			Timestamp: time.Now().Format(time.RFC3339),
		},
	})
}

// GetToken 获取token处理器
// @Summary      获取微信access_token
// @Description  获取微信access_token，支持缓存
// @Tags         token
// @Accept       json
// @Produce      json
// @Success      200  {object}  Response
// @Failure      502  {object}  Response
// @Router       /api/v1/token [get]
func (h *Handler) GetToken(c *gin.Context) {
	user := middleware.GetUser(c)
	if user == nil || user.WeChatConfig == nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    10001,
			Message: "用户未配置微信公众平台账号",
			Data:    nil,
		})
		return
	}

	var token string
	var err error

	if h.useSDK {
		sdkClient, sdkErr := h.sdkManager.GetClient(user.WeChatConfig)
		if sdkErr != nil {
			c.JSON(http.StatusBadGateway, Response{
				Code:    10001,
				Message: sdkErr.Error(),
				Data:    nil,
			})
			return
		}
		token, err = sdkClient.GetAccessToken()
	} else {
		token, err = h.tokenManager.GetAccessToken()
	}

	if err != nil {
		c.JSON(http.StatusBadGateway, Response{
			Code:    10001,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "success",
		Data: TokenData{
			AccessToken: token,
			ExpiresIn:   7200,
		},
	})
}

// NotFound 404处理器
func (h *Handler) NotFound(c *gin.Context) {
	c.JSON(http.StatusNotFound, Response{
		Code:    10002,
		Message: "endpoint not found",
		Data:    nil,
	})
}

// RecoveryMiddleware 恢复中间件
func RecoveryMiddleware() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered interface{}) {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    10003,
			Message: "internal server error",
			Data:    nil,
		})
	})
}

// LoggerMiddleware 自定义日志中间件
func LoggerMiddleware() gin.HandlerFunc {
	return gin.Logger()
}

// GetMaterialRequest 获取素材请求参数
type GetMaterialRequest struct {
	MediaID string `json:"media_id" binding:"required"`
}

// UploadMaterialRequest 上传素材查询参数
type UploadMaterialRequest struct {
	Type         string `form:"type" binding:"required"`
	Title        string `form:"title,omitempty"`
	Introduction string `form:"introduction,omitempty"`
}

// DeleteMaterialRequest 删除素材请求参数
type DeleteMaterialRequest struct {
	MediaID string `json:"media_id" binding:"required"`
}

// ListMaterialRequest 批量获取素材请求参数
type ListMaterialRequest struct {
	Type   string `json:"type" binding:"required"`
	Offset int    `json:"offset" binding:"min=0"`
	Count  int    `json:"count" binding:"required,min=1,max=20"`
}

// GetMaterial 获取永久素材处理器
// @Summary      获取永久素材
// @Description  根据media_id获取永久素材，图文/视频类型返回JSON，其他类型返回二进制内容
// @Tags         material
// @Accept       json
// @Produce      json,application/octet-stream
// @Param        request body GetMaterialRequest true "media_id"
// @Success      200  {object}  Response
// @Failure      400  {object}  Response
// @Failure      502  {object}  Response
// @Router       /api/v1/material/get [post]
func (h *Handler) GetMaterial(c *gin.Context) {
	var req GetMaterialRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    10004,
			Message: "参数验证失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	var resp *wechat.MaterialResponse
	var err error

	if h.useSDK {
		sdkClient, sdkErr := h.getSDKClient(c)
		if sdkErr != nil {
			c.JSON(http.StatusBadRequest, Response{
				Code:    10004,
				Message: sdkErr.Error(),
				Data:    nil,
			})
			return
		}
		resp, err = sdkClient.GetMaterial(req.MediaID)
	} else {
		resp, err = h.materialClient.GetMaterial(req.MediaID)
	}

	if err != nil {
		c.JSON(http.StatusBadGateway, Response{
			Code:    10005,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	// 如果是二进制内容（图片、语音、缩略图），直接返回
	if resp.IsBinary {
		contentType := resp.Header.Get("Content-Type")
		if contentType == "" {
			contentType = "application/octet-stream"
		}
		c.Data(resp.StatusCode, contentType, resp.Body)
		return
	}

	// JSON响应（图文、视频）
	c.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "success",
		Data:    json.RawMessage(resp.Body),
	})
}

// UploadMaterial 上传永久素材处理器
// @Summary      上传永久素材
// @Description  上传永久素材（图片、语音、视频、缩略图）
// @Tags         material
// @Accept       multipart/form-data
// @Produce      json
// @Param        type formData string true "素材类型: image, voice, video, thumb"
// @Param        title formData string false "视频标题（视频类型必填）"
// @Param        introduction formData string false "视频描述（视频类型必填）"
// @Param        media formData file true "素材文件"
// @Success      200  {object}  Response
// @Failure      400  {object}  Response
// @Failure      502  {object}  Response
// @Router       /api/v1/material/upload [post]
func (h *Handler) UploadMaterial(c *gin.Context) {
	// 获取类型参数
	materialType := c.PostForm("type")
	if materialType == "" {
		c.JSON(http.StatusBadRequest, Response{
			Code:    10006,
			Message: "缺少type参数",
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
	if !validTypes[materialType] {
		c.JSON(http.StatusBadRequest, Response{
			Code:    10007,
			Message: "无效的素材类型，支持的类型: image, voice, video, thumb",
			Data:    nil,
		})
		return
	}

	// 获取上传文件
	fileHeader, err := c.FormFile("media")
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    10008,
			Message: "获取上传文件失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	// 打开文件
	file, err := fileHeader.Open()
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    10009,
			Message: "打开文件失败: " + err.Error(),
			Data:    nil,
		})
		return
	}
	defer file.Close()

	// 检查文件大小
	if err = validateFileSize(fileHeader.Size, materialType); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    10010,
			Message: err.Error(),
			Data:    nil,
		})
		return
	}

	// 视频类型需要描述信息
	var videoDesc *wechat.VideoDescription
	if materialType == "video" {
		title := c.PostForm("title")
		introduction := c.PostForm("introduction")
		if title == "" || introduction == "" {
			c.JSON(http.StatusBadRequest, Response{
				Code:    10011,
				Message: "视频类型必须提供title和introduction参数",
				Data:    nil,
			})
			return
		}
		videoDesc = &wechat.VideoDescription{
			Title:        title,
			Introduction: introduction,
		}
	}

	// 调用素材客户端上传
	var result *wechat.AddMaterialRequest

	if h.useSDK {
		sdkClient, sdkErr := h.getSDKClient(c)
		if sdkErr != nil {
			c.JSON(http.StatusBadRequest, Response{
				Code:    10012,
				Message: sdkErr.Error(),
				Data:    nil,
			})
			return
		}
		result, err = sdkClient.AddMaterial(file, fileHeader.Filename, wechat.MaterialType(materialType), videoDesc)
	} else {
		result, err = h.materialClient.AddMaterial(file, fileHeader.Filename, wechat.MaterialType(materialType), videoDesc)
	}

	if err != nil {
		c.JSON(http.StatusBadGateway, Response{
			Code:    10012,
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
		"image": 10 * 1024 * 1024, // 10MB
		"voice": 2 * 1024 * 1024,  // 2MB
		"video": 10 * 1024 * 1024, // 10MB
		"thumb": 64 * 1024,        // 64KB
	}

	limit, ok := limits[materialType]
	if !ok {
		return fmt.Errorf("未知的素材类型: %s", materialType)
	}

	if size > limit {
		return fmt.Errorf("文件大小超过限制，最大允许: %d bytes", limit)
	}

	return nil
}

// DeleteMaterial 删除永久素材处理器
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
func (h *Handler) DeleteMaterial(c *gin.Context) {
	var req DeleteMaterialRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    10013,
			Message: "参数验证失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	var result interface{}
	var err error

	if h.useSDK {
		sdkClient, sdkErr := h.getSDKClient(c)
		if sdkErr != nil {
			c.JSON(http.StatusBadRequest, Response{
				Code:    10014,
				Message: sdkErr.Error(),
				Data:    nil,
			})
			return
		}
		result, err = sdkClient.DeleteMaterial(req.MediaID)
	} else {
		result, err = h.materialClient.DeleteMaterial(req.MediaID)
	}

	if err != nil {
		c.JSON(http.StatusBadGateway, Response{
			Code:    10014,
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

// ListMaterials 批量获取永久素材列表处理器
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
func (h *Handler) ListMaterials(c *gin.Context) {
	var req ListMaterialRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    10018,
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
		"news":  true,
	}
	if !validTypes[req.Type] {
		c.JSON(http.StatusBadRequest, Response{
			Code:    10015,
			Message: "无效的素材类型，支持的类型: image, voice, video, news",
			Data:    nil,
		})
		return
	}

	var result interface{}
	var err error

	if h.useSDK {
		sdkClient, sdkErr := h.getSDKClient(c)
		if sdkErr != nil {
			c.JSON(http.StatusBadRequest, Response{
				Code:    10019,
				Message: sdkErr.Error(),
				Data:    nil,
			})
			return
		}
		result, err = sdkClient.BatchGetMaterial(req.Type, req.Offset, req.Count)
	} else {
		result, err = h.materialClient.BatchGetMaterial(req.Type, req.Offset, req.Count)
	}

	if err != nil {
		c.JSON(http.StatusBadGateway, Response{
			Code:    10019,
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

// AddDraftRequest 新增草稿请求参数
type AddDraftRequest wechat.Article

// UpdateDraftRequest 更新草稿请求参数
type UpdateDraftRequest struct {
	MediaID  string          `json:"media_id" binding:"required"`
	Index    int             `json:"index"`
	Articles *wechat.Article `json:"articles" binding:"required"`
}

// DeleteDraftRequest 删除草稿请求参数
type DeleteDraftRequest struct {
	MediaID string `json:"media_id" binding:"required"`
}

// ListDraftsRequest 获取草稿列表请求参数
type ListDraftsRequest struct {
	Offset    int `json:"offset" binding:"min=0"`
	Count     int `json:"count" binding:"required,min=1,max=20"`
	NoContent int `json:"no_content"`
}

// GetDraftRequest 获取草稿详情请求参数
type GetDraftRequest struct {
	MediaID string `json:"media_id" binding:"required"`
}

// AddDraft 新增草稿处理器
// @Summary      新增草稿
// @Description  创建新的图文或图片消息草稿，接受单篇文章对象
// @Tags         draft
// @Accept       json
// @Produce      json
// @Param        request body AddDraftRequest true "article (单篇文章对象，包含title, content等字段)"
// @Success      200  {object}  Response
// @Failure      400  {object}  Response
// @Failure      502  {object}  Response
// @Router       /api/v1/draft/add [post]
func (h *Handler) AddDraft(c *gin.Context) {
	var req AddDraftRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    10020,
			Message: "参数验证失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	// 验证文章数据
	article := wechat.Article(req)
	if article.Title == "" {
		c.JSON(http.StatusBadRequest, Response{
			Code:    10020,
			Message: "缺少必填字段: title",
			Data:    nil,
		})
		return
	}
	if article.Content == "" {
		c.JSON(http.StatusBadRequest, Response{
			Code:    10020,
			Message: "缺少必填字段: content",
			Data:    nil,
		})
		return
	}

	var result interface{}
	var err error

	if h.useSDK {
		// 使用 SDK
		sdkClient, sdkErr := h.getSDKClient(c)
		if sdkErr != nil {
			c.JSON(http.StatusBadRequest, Response{
				Code:    10021,
				Message: sdkErr.Error(),
				Data:    nil,
			})
			return
		}
		result, err = sdkClient.AddDraft([]wechat.Article{article})
	} else {
		// 使用旧实现
		result, err = h.draftClient.AddDraft([]wechat.Article{article})
	}

	if err != nil {
		c.JSON(http.StatusBadGateway, Response{
			Code:    10021,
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

// UpdateDraft 更新草稿处理器
// @Summary      更新草稿
// @Description  更新指定草稿中的文章
// @Tags         draft
// @Accept       json
// @Produce      json
// @Param        request body UpdateDraftRequest true "media_id, index, articles"
// @Success      200  {object}  Response
// @Failure      400  {object}  Response
// @Failure      502  {object}  Response
// @Router       /api/v1/draft/update [post]
func (h *Handler) UpdateDraft(c *gin.Context) {
	var req UpdateDraftRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    10022,
			Message: "参数验证失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	var result interface{}
	var err error

	if h.useSDK {
		sdkClient, sdkErr := h.getSDKClient(c)
		if sdkErr != nil {
			c.JSON(http.StatusBadRequest, Response{
				Code:    10023,
				Message: sdkErr.Error(),
				Data:    nil,
			})
			return
		}
		result, err = sdkClient.UpdateDraft(req.MediaID, req.Index, req.Articles)
	} else {
		result, err = h.draftClient.UpdateDraft(req.MediaID, req.Index, req.Articles)
	}

	if err != nil {
		c.JSON(http.StatusBadGateway, Response{
			Code:    10023,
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

// DeleteDraft 删除草稿处理器
// @Summary      删除草稿
// @Description  删除指定草稿（此操作不可撤销）
// @Tags         draft
// @Accept       json
// @Produce      json
// @Param        request body DeleteDraftRequest true "media_id"
// @Success      200  {object}  Response
// @Failure      400  {object}  Response
// @Failure      502  {object}  Response
// @Router       /api/v1/draft/delete [post]
func (h *Handler) DeleteDraft(c *gin.Context) {
	var req DeleteDraftRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    10024,
			Message: "参数验证失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	var result interface{}
	var err error

	if h.useSDK {
		sdkClient, sdkErr := h.getSDKClient(c)
		if sdkErr != nil {
			c.JSON(http.StatusBadRequest, Response{
				Code:    10025,
				Message: sdkErr.Error(),
				Data:    nil,
			})
			return
		}
		result, err = sdkClient.DeleteDraft(req.MediaID)
	} else {
		result, err = h.draftClient.DeleteDraft(req.MediaID)
	}

	if err != nil {
		c.JSON(http.StatusBadGateway, Response{
			Code:    10025,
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

// ListDrafts 获取草稿列表处理器
// @Summary      获取草稿列表
// @Description  分页获取草稿箱中的草稿列表
// @Tags         draft
// @Accept       json
// @Produce      json
// @Param        request body ListDraftsRequest true "offset, count, no_content"
// @Success      200  {object}  Response
// @Failure      400  {object}  Response
// @Failure      502  {object}  Response
// @Router       /api/v1/draft/list [post]
func (h *Handler) ListDrafts(c *gin.Context) {
	var req ListDraftsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    10026,
			Message: "参数验证失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	var result interface{}
	var err error

	if h.useSDK {
		sdkClient, sdkErr := h.getSDKClient(c)
		if sdkErr != nil {
			c.JSON(http.StatusBadRequest, Response{
				Code:    10027,
				Message: sdkErr.Error(),
				Data:    nil,
			})
			return
		}
		result, err = sdkClient.BatchGetDraft(req.Offset, req.Count, req.NoContent)
	} else {
		result, err = h.draftClient.BatchGetDraft(req.Offset, req.Count, req.NoContent)
	}

	if err != nil {
		c.JSON(http.StatusBadGateway, Response{
			Code:    10027,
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

// GetDraft 获取草稿详情处理器
// @Summary      获取草稿详情
// @Description  根据media_id获取草稿的详细内容
// @Tags         draft
// @Accept       json
// @Produce      json
// @Param        request body GetDraftRequest true "media_id"
// @Success      200  {object}  Response
// @Failure      400  {object}  Response
// @Failure      502  {object}  Response
// @Router       /api/v1/draft/get [post]
func (h *Handler) GetDraft(c *gin.Context) {
	var req GetDraftRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    10028,
			Message: "参数验证失败: " + err.Error(),
			Data:    nil,
		})
		return
	}

	var result interface{}
	var err error

	if h.useSDK {
		sdkClient, sdkErr := h.getSDKClient(c)
		if sdkErr != nil {
			c.JSON(http.StatusBadRequest, Response{
				Code:    10029,
				Message: sdkErr.Error(),
				Data:    nil,
			})
			return
		}
		result, err = sdkClient.GetDraft(req.MediaID)
	} else {
		result, err = h.draftClient.GetDraft(req.MediaID)
	}

	if err != nil {
		c.JSON(http.StatusBadGateway, Response{
			Code:    10029,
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
