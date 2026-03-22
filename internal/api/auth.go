package api

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"wechat_upload/internal/middleware"
	"wechat_upload/internal/model"
	"wechat_upload/internal/repository"
	"wechat_upload/internal/wechat"
)

// AuthHandler 认证处理器
type AuthHandler struct {
	userRepo       repository.UserRepository
	wechatRepo     repository.WeChatConfigRepository
	authMiddleware *middleware.AuthMiddleware
	sdkManager     wechat.SDKManager
}

// NewAuthHandler 创建认证处理器
func NewAuthHandler(
	userRepo repository.UserRepository,
	wechatRepo repository.WeChatConfigRepository,
	authMiddleware *middleware.AuthMiddleware,
	sdkManager wechat.SDKManager,
) *AuthHandler {
	return &AuthHandler{
		userRepo:       userRepo,
		wechatRepo:     wechatRepo,
		authMiddleware: authMiddleware,
		sdkManager:     sdkManager,
	}
}

// LoginRequest 登录请求
type LoginRequest struct {
	Username string `json:"username" binding:"required,min=3,max=64"`
	Password string `json:"password" binding:"required,min=6"`
}

// RegisterRequest 注册请求
type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=64"`
	Password string `json:"password" binding:"required,min=6"`
}

// Login 登录
// @Summary      用户登录
// @Description  用户名密码登录
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request body LoginRequest true "用户名和密码"
// @Success      200  {object}  Response
// @Failure      400  {object}  Response
// @Failure      401  {object}  Response
// @Router       /api/v1/auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    40001,
			Message: "参数验证失败: " + err.Error(),
		})
		return
	}

	// 查找用户
	user, err := h.userRepo.GetByUsernameWithWeChatConfig(c.Request.Context(), req.Username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    50001,
			Message: "服务器错误",
		})
		return
	}

	if user == nil {
		c.JSON(http.StatusUnauthorized, Response{
			Code:    40101,
			Message: "用户名或密码错误",
		})
		return
	}

	// 验证密码
	if !user.CheckPassword(req.Password) {
		c.JSON(http.StatusUnauthorized, Response{
			Code:    40102,
			Message: "用户名或密码错误",
		})
		return
	}

	// 生成token
	token, err := h.authMiddleware.GenerateToken(user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    50002,
			Message: "生成令牌失败",
		})
		return
	}

	// 构建用户响应
	responseUser := gin.H{
		"id":         user.ID,
		"username":   user.Username,
		"created_at": user.CreatedAt,
	}

	// 如果有微信配置，也返回
	if user.WeChatConfig != nil {
		responseUser["wechat_config"] = gin.H{
			"app_id":    user.WeChatConfig.AppID,
			"api_url":   user.WeChatConfig.APIURL,
			"nickname":  user.WeChatConfig.Nickname,
			"is_active": user.WeChatConfig.IsActive,
		}
	}

	c.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "success",
		Data: gin.H{
			"token": token,
			"user":  responseUser,
		},
	})
}

// Register 注册
// @Summary      用户注册
// @Description  用户名密码注册
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request body RegisterRequest true "用户名和密码"
// @Success      200  {object}  Response
// @Failure      400  {object}  Response
// @Router       /api/v1/auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    40001,
			Message: "参数验证失败: " + err.Error(),
		})
		return
	}

	// 检查用户名是否已存在
	existingUser, err := h.userRepo.GetByUsername(c.Request.Context(), req.Username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    50001,
			Message: "服务器错误",
		})
		return
	}

	if existingUser != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    40002,
			Message: "用户名已存在",
		})
		return
	}

	// 创建用户
	user := &model.User{
		Username: req.Username,
	}
	if err := user.SetPassword(req.Password); err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    50003,
			Message: "密码加密失败",
		})
		return
	}

	if err := h.userRepo.Create(c.Request.Context(), user); err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    50004,
			Message: "创建用户失败",
		})
		return
	}

	// 生成token
	token, err := h.authMiddleware.GenerateToken(user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    50005,
			Message: "生成令牌失败",
		})
		return
	}

	c.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "success",
		Data: gin.H{
			"token": token,
			"user": gin.H{
				"id":       user.ID,
				"username": user.Username,
			},
		},
	})
}

// GetCurrentUser 获取当前用户信息
// @Summary      获取当前用户
// @Description  获取当前登录用户的信息
// @Tags         auth
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  Response
// @Failure      401  {object}  Response
// @Router       /api/v1/auth/me [get]
func (h *AuthHandler) GetCurrentUser(c *gin.Context) {
	user := middleware.GetUser(c)
	if user == nil {
		c.JSON(http.StatusUnauthorized, Response{
			Code:    40101,
			Message: "用户未登录",
		})
		return
	}

	// 构建响应
	responseUser := gin.H{
		"id":         user.ID,
		"username":   user.Username,
		"created_at": user.CreatedAt,
	}

	// 如果有微信配置，也返回
	if user.WeChatConfig != nil {
		responseUser["wechat_config"] = gin.H{
			"app_id":     user.WeChatConfig.AppID,
			"api_url":    user.WeChatConfig.APIURL,
			"nickname":   user.WeChatConfig.Nickname,
			"is_active":  user.WeChatConfig.IsActive,
			"is_default": user.WeChatConfig.IsDefault,
		}
	}

	c.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "success",
		Data:    responseUser,
	})
}

// UpdateWeChatConfigRequest 更新微信配置请求
type UpdateWeChatConfigRequest struct {
	AppID     string `json:"app_id" binding:"required"`
	AppSecret string `json:"app_secret" binding:"required"`
	APIURL    string `json:"api_url" binding:"required"`
	Nickname  string `json:"nickname"`
}

// UpdateWeChatConfig 更新微信配置
// @Summary      更新微信配置
// @Description  更新当前用户的微信配置
// @Tags         auth
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request body UpdateWeChatConfigRequest true "微信配置"
// @Success      200  {object}  Response
// @Failure      400  {object}  Response
// @Failure      401  {object}  Response
// @Router       /api/v1/auth/wechat-config [put]
func (h *AuthHandler) UpdateWeChatConfig(c *gin.Context) {
	user := middleware.GetUser(c)
	if user == nil {
		c.JSON(http.StatusUnauthorized, Response{
			Code:    40101,
			Message: "用户未登录",
		})
		return
	}

	var req UpdateWeChatConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{
			Code:    40001,
			Message: "参数验证失败: " + err.Error(),
		})
		return
	}

	// 检查是否已有配置
	configs, err := h.wechatRepo.GetByUserID(c.Request.Context(), user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{
			Code:    50001,
			Message: "服务器错误",
		})
		return
	}

	var wechatConfig *model.WeChatConfig
	if len(configs) > 0 {
		// 更新现有配置
		wechatConfig = &configs[0]
		wechatConfig.AppID = req.AppID
		wechatConfig.AppSecret = req.AppSecret
		wechatConfig.APIURL = req.APIURL
		wechatConfig.Nickname = req.Nickname
		wechatConfig.IsActive = true
		if err := h.wechatRepo.Update(c.Request.Context(), wechatConfig); err != nil {
			c.JSON(http.StatusInternalServerError, Response{
				Code:    50002,
				Message: "更新微信配置失败",
			})
			return
		}
	} else {
		// 创建新配置
		wechatConfig = &model.WeChatConfig{
			UserID:    user.ID,
			AppID:     req.AppID,
			AppSecret: req.AppSecret,
			APIURL:    req.APIURL,
			Nickname:  req.Nickname,
			IsActive:  true,
			IsDefault: true,
		}
		if err := h.wechatRepo.Create(c.Request.Context(), wechatConfig); err != nil {
			c.JSON(http.StatusInternalServerError, Response{
				Code:    50003,
				Message: "创建微信配置失败",
			})
			return
		}
	}

	// 清除 SDK 客户端缓存
	if h.sdkManager != nil {
		h.sdkManager.InvalidateAll()
	}

	c.JSON(http.StatusOK, Response{
		Code:    0,
		Message: "success",
		Data: gin.H{
			"id":        wechatConfig.ID,
			"app_id":    wechatConfig.AppID,
			"api_url":   wechatConfig.APIURL,
			"nickname":  wechatConfig.Nickname,
			"is_active": wechatConfig.IsActive,
		},
	})
}
