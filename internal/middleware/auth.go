package middleware

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"wechat_upload/internal/model"
	"wechat_upload/internal/repository"
)

// JWTClaims JWT声明
type JWTClaims struct {
	UserID   uint   `json:"user_id"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

// AuthMiddleware JWT认证中间件
type AuthMiddleware struct {
	jwtSecret   []byte
	userRepo    repository.UserRepository
	tokenExpiry time.Duration
}

// NewAuthMiddleware 创建JWT认证中间件
func NewAuthMiddleware(jwtSecret string, userRepo repository.UserRepository, tokenExpiry time.Duration) *AuthMiddleware {
	return &AuthMiddleware{
		jwtSecret:   []byte(jwtSecret),
		userRepo:    userRepo,
		tokenExpiry: tokenExpiry,
	}
}

// GenerateToken 生成JWT token
func (m *AuthMiddleware) GenerateToken(user *model.User) (string, error) {
	claims := JWTClaims{
		UserID:   user.ID,
		Username: user.Username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(m.tokenExpiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(m.jwtSecret)
}

// ValidateToken 验证JWT token
func (m *AuthMiddleware) ValidateToken(tokenString string) (*JWTClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		return m.jwtSecret, nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*JWTClaims); ok && token.Valid {
		return claims, nil
	}

	return nil, jwt.ErrSignatureInvalid
}

// AuthRequired 认证拦截器
func (m *AuthMiddleware) AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    40101,
				"message": "未提供认证令牌",
			})
			c.Abort()
			return
		}

		// 提取 token
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    40102,
				"message": "令牌格式无效",
			})
			c.Abort()
			return
		}

		tokenString := parts[1]

		// 验证 token
		claims, err := m.ValidateToken(tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    40103,
				"message": "令牌无效或已过期",
			})
			c.Abort()
			return
		}

		// 获取用户信息
		user, err := m.userRepo.GetUserWithWeChatConfig(c.Request.Context(), claims.UserID)
		if err != nil || user == nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    40104,
				"message": "用户不存在",
			})
			c.Abort()
			return
		}

		// 将用户信息存入上下文
		c.Set("user_id", user.ID)
		c.Set("username", user.Username)
		c.Set("user", user)

		c.Next()
	}
}

// GetUserID 从上下文获取用户ID
func GetUserID(c *gin.Context) uint {
	if userID, exists := c.Get("user_id"); exists {
		if id, ok := userID.(uint); ok {
			return id
		}
	}
	return 0
}

// GetUsername 从上下文获取用户名
func GetUsername(c *gin.Context) string {
	if username, exists := c.Get("username"); exists {
		if name, ok := username.(string); ok {
			return name
		}
	}
	return ""
}

// GetUser 从上下文获取用户
func GetUser(c *gin.Context) *model.User {
	if user, exists := c.Get("user"); exists {
		if u, ok := user.(*model.User); ok {
			return u
		}
	}
	return nil
}

// IsAdmin 检查当前用户是否为管理员
func IsAdmin(c *gin.Context) bool {
	user := GetUser(c)
	return user != nil && user.IsAdmin
}

// GetEffectiveUserID 获取有效的用户ID（支持管理员代操作）
// 如果请求携带了 X-Target-User-ID header 且当前用户是管理员，则返回目标用户ID
// 否则返回当前登录用户的ID
func GetEffectiveUserID(c *gin.Context) uint {
	targetUserID := c.GetHeader("X-Target-User-ID")
	if targetUserID != "" && IsAdmin(c) {
		var tid uint
		if _, err := fmt.Sscanf(targetUserID, "%d", &tid); err == nil && tid > 0 {
			return tid
		}
	}
	return GetUserID(c)
}

// RequireAdmin 检查是否为管理员，要求必须是管理员才能继续
func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !IsAdmin(c) {
			c.JSON(http.StatusForbidden, gin.H{
				"code":    40301,
				"message": "需要管理员权限",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}
