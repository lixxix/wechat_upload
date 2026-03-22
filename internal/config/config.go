package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config 应用配置结构体
type Config struct {
	WeChat   WeChatConfig   `yaml:"wechat"`
	Cache    CacheConfig    `yaml:"cache"`
	Server   ServerConfig   `yaml:"server"`
	Database DatabaseConfig `yaml:"database"`
	JWT      JWTConfig      `yaml:"jwt"`
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Host         string `yaml:"host"`
	Port         int    `yaml:"port"`
	Username     string `yaml:"username"`
	Password     string `yaml:"password"`
	Name         string `yaml:"name"`
	MaxIdleConns int    `yaml:"max_idle_conns"`
	MaxOpenConns int    `yaml:"max_open_conns"`
	Debug        bool   `yaml:"debug"`
}

// JWTConfig JWT配置
type JWTConfig struct {
	Secret      string `yaml:"secret"`
	ExpiryHours int    `yaml:"expiry_hours"`
}

// WeChatConfig 微信配置
type WeChatConfig struct {
	AppID     string `yaml:"appid"`
	Secret    string `yaml:"secret"`
	APIURL    string `yaml:"api_url"`
	CacheType string `yaml:"cache_type"` // memory, redis
	RedisAddr string `yaml:"redis_addr"` // Redis地址，格式: host:port
}

// CacheConfig 缓存配置
type CacheConfig struct {
	Enabled   bool   `yaml:"enabled"`
	CacheFile string `yaml:"cache_file"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
	Mode string `yaml:"mode"` // debug | release
 Addr string `yaml:"-"`     // 运行时计算的监听地址
}

// Load 加载YAML配置文件
func Load(configPath string) (*Config, error) {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}

	// 设置默认值
	if err := setDefaults(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

// setDefaults 设置默认配置值
func setDefaults(cfg *Config) error {
	// 设置默认缓存文件路径
	if cfg.Cache.CacheFile == "" {
		cfg.Cache.CacheFile = "cache/token.json"
	}

	// 设置默认服务器配置
	if cfg.Server.Host == "" {
		cfg.Server.Host = "0.0.0.0"
	}
	if cfg.Server.Port == 0 {
		cfg.Server.Port = 8080
	}
	if cfg.Server.Mode == "" {
		cfg.Server.Mode = "release"
	}

	// 计算监听地址
	cfg.Server.Addr = fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)

	// 设置默认数据库配置
	if cfg.Database.MaxIdleConns == 0 {
		cfg.Database.MaxIdleConns = 10
	}
	if cfg.Database.MaxOpenConns == 0 {
		cfg.Database.MaxOpenConns = 100
	}
	if cfg.Database.Port == 0 {
		cfg.Database.Port = 5432
	}

	// 设置默认JWT配置
	if cfg.JWT.ExpiryHours == 0 {
		cfg.JWT.ExpiryHours = 24
	}

	return nil
}

// Validate 验证配置
func (c *Config) Validate() error {
	// WeChat 配置现在是可选的 - 每个用户会在自己的账户中配置
	// 全局 WeChat 配置仅用于开发/演示目的
	if c.JWT.Secret == "" || c.JWT.Secret == "your-secret-key-change-in-production" {
		return fmt.Errorf("请配置有效的 JWT Secret，不能使用默认值")
	}
	return nil
}
