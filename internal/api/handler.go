package api

import (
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
