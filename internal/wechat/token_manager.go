package wechat

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sync"
	"time"

	"wechat_upload/internal/config"
)

// TokenResponse 微信返回的token响应
type TokenResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"`
	ErrCode     int    `json:"errcode,omitempty"`
	ErrMsg      string `json:"errmsg,omitempty"`
}

// TokenManager token管理器
type TokenManager struct {
	config      *config.Config
	cache       Cache
	lastFetched time.Time
	mu          struct {
		sync.RWMutex
		cachedToken *CachedToken
	}
}

// Cache 缓存接口
type Cache interface {
	Get() (*CachedToken, error)
	Set(token *CachedToken) error
}

// CachedToken 缓存的token信息
type CachedToken struct {
	AccessToken string    `json:"access_token"`
	ExpiresAt   time.Time `json:"expires_at"`
}

// NewTokenManager 创建token管理器
func NewTokenManager(cfg *config.Config, cache Cache) *TokenManager {
	return &TokenManager{
		config: cfg,
		cache:  cache,
	}
}

// GetAccessToken 获取access_token（带缓存）
func (tm *TokenManager) GetAccessToken() (string, error) {
	// 如果启用了缓存，先尝试从缓存获取
	if tm.config.Cache.Enabled {
		if token, err := tm.getTokenFromCache(); err == nil && token != "" {
			return token, nil
		}
	}

	// 从微信API获取新的token
	tokenResp, err := tm.fetchAccessToken()
	if err != nil {
		return "", err
	}

	// 保存到缓存
	if tm.config.Cache.Enabled {
		if err := tm.saveTokenToCache(tokenResp); err != nil {
			// 记录警告但不中断流程
			fmt.Printf("警告: 保存token到缓存失败: %v\n", err)
		}
	}

	return tokenResp.AccessToken, nil
}

// getTokenFromCache 从缓存获取token
func (tm *TokenManager) getTokenFromCache() (string, error) {
	tm.mu.RLock()
	defer tm.mu.RUnlock()

	// 先检查内存缓存
	if tm.mu.cachedToken != nil && time.Now().Before(tm.mu.cachedToken.ExpiresAt) {
		// 提前5分钟过期，避免临界点问题
		if time.Now().Add(5 * time.Minute).Before(tm.mu.cachedToken.ExpiresAt) {
			return tm.mu.cachedToken.AccessToken, nil
		}
	}

	// 尝试从外部缓存加载
	cached, err := tm.cache.Get()
	if err != nil {
		return "", err
	}

	// 检查是否过期
	if time.Now().After(cached.ExpiresAt) {
		return "", fmt.Errorf("缓存token已过期")
	}

	// 更新内存缓存
	tm.mu.cachedToken = cached

	return cached.AccessToken, nil
}

// saveTokenToCache 保存token到缓存
func (tm *TokenManager) saveTokenToCache(tokenResp *TokenResponse) error {
	tm.mu.Lock()
	defer tm.mu.Unlock()

	// 计算过期时间（减去5分钟缓冲时间）
	expiresAt := time.Now().Add(time.Duration(tokenResp.ExpiresIn) * time.Second).Add(-5 * time.Minute)

	cached := &CachedToken{
		AccessToken: tokenResp.AccessToken,
		ExpiresAt:   expiresAt,
	}

	// 保存到内存
	tm.mu.cachedToken = cached

	// 保存到外部缓存
	return tm.cache.Set(cached)
}

// fetchAccessToken 从微信API获取token
func (tm *TokenManager) fetchAccessToken() (*TokenResponse, error) {
	params := url.Values{}
	params.Set("grant_type", "client_credential")
	params.Set("appid", tm.config.WeChat.AppID)
	params.Set("secret", tm.config.WeChat.Secret)

	fullURL := fmt.Sprintf("%s/cgi-bin/token?%s", tm.config.WeChat.APIURL, params.Encode())

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	resp, err := client.Get(fullURL)
	if err != nil {
		return nil, fmt.Errorf("发送请求失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}

	var tokenResp TokenResponse
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}

	if tokenResp.ErrCode != 0 {
		return &tokenResp, fmt.Errorf("微信API返回错误: [%d] %s", tokenResp.ErrCode, tokenResp.ErrMsg)
	}

	return &tokenResp, nil
}
