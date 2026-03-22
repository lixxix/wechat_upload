package cache

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"wechat_upload/internal/wechat"
)

// FileCache 文件缓存实现
type FileCache struct {
	cacheFile string
	mu        sync.RWMutex
}

// NewFileCache 创建文件缓存
func NewFileCache(cacheFile string) *FileCache {
	return &FileCache{
		cacheFile: cacheFile,
	}
}

// Get 从缓存获取token
func (fc *FileCache) Get() (*wechat.CachedToken, error) {
	fc.mu.RLock()
	defer fc.mu.RUnlock()

	data, err := os.ReadFile(fc.cacheFile)
	if err != nil {
		return nil, err
	}

	var cached wechat.CachedToken
	if err := json.Unmarshal(data, &cached); err != nil {
		return nil, fmt.Errorf("解析缓存文件失败: %w", err)
	}

	return &cached, nil
}

// Set 保存token到缓存
func (fc *FileCache) Set(token *wechat.CachedToken) error {
	fc.mu.Lock()
	defer fc.mu.Unlock()

	// 创建缓存目录
	cacheDir := filepath.Dir(fc.cacheFile)
	if err := os.MkdirAll(cacheDir, 0755); err != nil {
		return fmt.Errorf("创建缓存目录失败: %w", err)
	}

	data, err := json.MarshalIndent(token, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化token失败: %w", err)
	}

	if err := os.WriteFile(fc.cacheFile, data, 0644); err != nil {
		return fmt.Errorf("写入缓存文件失败: %w", err)
	}

	return nil
}

// NoOpCache 空缓存实现（当缓存禁用时使用）
type NoOpCache struct{}

// NewNoOpCache 创建空缓存
func NewNoOpCache() *NoOpCache {
	return &NoOpCache{}
}

// Get 从空缓存获取（总是返回错误）
func (nc *NoOpCache) Get() (*wechat.CachedToken, error) {
	return nil, fmt.Errorf("缓存已禁用")
}

// Set 保存到空缓存（无操作）
func (nc *NoOpCache) Set(token *wechat.CachedToken) error {
	return nil
}
