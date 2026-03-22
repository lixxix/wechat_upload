package wechat

import (
	"fmt"
	"strings"
	"sync"

	"wechat_upload/internal/model"
)

// SDKManager 管理每个用户的 SDK 客户端
type SDKManager interface {
	// GetClient 获取或创建指定配置的 SDK 客户端
	GetClient(cfg *model.WeChatConfig) (*SDKClient, error)
	// GetClientByCredentials 通过 AppID 和 AppSecret 创建 SDK 客户端（不经过用户配置）
	GetClientByCredentials(appID, appSecret string) (*SDKClient, error)
	// Invalidate 移除指定用户的缓存客户端
	Invalidate(userID uint)
	// InvalidateAll 清除所有缓存的客户端
	InvalidateAll()
}

// sdkManager SDK管理器实现
type sdkManager struct {
	clients map[string]*SDKClient
	lock    sync.RWMutex
}

// NewSDKManager 创建 SDK 管理器
func NewSDKManager() SDKManager {
	return &sdkManager{
		clients: make(map[string]*SDKClient),
	}
}

// cacheKey 生成缓存键
func (m *sdkManager) cacheKey(cfg *model.WeChatConfig) string {
	return fmt.Sprintf("%s:%s", cfg.AppID, cfg.AppSecret)
}

// GetClient 获取或创建 SDK 客户端
func (m *sdkManager) GetClient(cfg *model.WeChatConfig) (*SDKClient, error) {
	if cfg == nil {
		return nil, fmt.Errorf("微信配置为空")
	}
	return m.GetClientByCredentials(cfg.AppID, cfg.AppSecret)
}

// GetClientByCredentials 通过 AppID 和 AppSecret 创建 SDK 客户端
func (m *sdkManager) GetClientByCredentials(appID, appSecret string) (*SDKClient, error) {
	if appID == "" || appSecret == "" {
		return nil, fmt.Errorf("AppID 或 AppSecret 为空")
	}

	key := appID + ":" + appSecret

	// 先尝试读取缓存
	m.lock.RLock()
	if client, ok := m.clients[key]; ok {
		m.lock.RUnlock()
		return client, nil
	}
	m.lock.RUnlock()

	// 创建新客户端
	m.lock.Lock()
	defer m.lock.Unlock()

	// 双重检查
	if client, ok := m.clients[key]; ok {
		return client, nil
	}

	client, err := NewSDKClientWithCredentials(appID, appSecret)
	if err != nil {
		return nil, fmt.Errorf("创建SDK客户端失败: %w", err)
	}

	m.clients[key] = client
	return client, nil
}

// Invalidate 移除指定用户的缓存（通过 AppID）
func (m *sdkManager) Invalidate(userID uint) {
	// 简单实现：清除所有缓存
	// 更精确的实现需要维护 userID -> key 的映射
	m.InvalidateAll()
}

// InvalidateAll 清除所有缓存的客户端
func (m *sdkManager) InvalidateAll() {
	m.lock.Lock()
	defer m.lock.Unlock()
	m.clients = make(map[string]*SDKClient)
}

// SDKManagerFunc 适配器，支持按 AppID 失效
type SDKManagerFunc struct {
	manager SDKManager
}

// InvalidateByAppID 通过 AppID 移除缓存的客户端
func (m *SDKManagerFunc) InvalidateByAppID(appID string) {
	m.manager.InvalidateAll()
}

// HasValidConfig 检查配置是否有效
func HasValidConfig(cfg *model.WeChatConfig) bool {
	if cfg == nil {
		return false
	}
	if strings.TrimSpace(cfg.AppID) == "" || strings.TrimSpace(cfg.AppSecret) == "" {
		return false
	}
	return cfg.IsActive
}
