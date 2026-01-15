package dnsmanager

import (
	"fmt"
	"time"
)

// ProviderConfig DNS提供商配置
type ProviderConfig struct {
	// Provider类型
	Type ProviderType `json:"type" validate:"required"`

	// 认证凭据
	AccessKeyID     string `json:"access_key_id"`
	AccessKeySecret string `json:"access_key_secret"`
	APIToken        string `json:"api_token,omitempty"`
	ConfigPath      string `json:"config_path,omitempty"` // Akamai使用

	// 区域设置（某些提供商需要）
	Region   string `json:"region,omitempty"`
	Endpoint string `json:"endpoint,omitempty"`

	// 超时设置
	Timeout        time.Duration `json:"timeout,omitempty"`
	ConnectTimeout time.Duration `json:"connect_timeout,omitempty"`
	ReadTimeout    time.Duration `json:"read_timeout,omitempty"`

	// 重试设置
	MaxRetries      int           `json:"max_retries,omitempty"`
	RetryInterval   time.Duration `json:"retry_interval,omitempty"`
	RetryMaxBackoff time.Duration `json:"retry_max_backoff,omitempty"`

	// 调试设置
	Debug       bool   `json:"debug,omitempty"`
	LogLevel    string `json:"log_level,omitempty"`
	EnableTrace bool   `json:"enable_trace,omitempty"`

	// HTTP设置
	UserAgent     string `json:"user_agent,omitempty"`
	MaxIdleConns  int    `json:"max_idle_conns,omitempty"`
	IdleConnTime  time.Duration `json:"idle_conn_timeout,omitempty"`
	MaxConnsPerHost int    `json:"max_conns_per_host,omitempty"`

	// 扩展配置（各提供商特有配置）
	Extra map[string]interface{} `json:"extra,omitempty"`
}

// DefaultProviderConfig 返回默认配置
func DefaultProviderConfig(providerType ProviderType) *ProviderConfig {
	return &ProviderConfig{
		Type:            providerType,
		Timeout:         30 * time.Second,
		ConnectTimeout:  10 * time.Second,
		ReadTimeout:     20 * time.Second,
		MaxRetries:      3,
		RetryInterval:   1 * time.Second,
		RetryMaxBackoff: 30 * time.Second,
		Debug:           false,
		LogLevel:        "info",
		EnableTrace:     false,
		UserAgent:       "DNS-Manager/1.0",
		MaxIdleConns:    100,
		IdleConnTime:    90 * time.Second,
		MaxConnsPerHost: 10,
		Extra:           make(map[string]interface{}),
	}
}

// Validate 验证配置
func (c *ProviderConfig) Validate() error {
	if c.Type == "" {
		return fmt.Errorf("%w: provider type is required", ErrInvalidParameter)
	}

	// 验证认证信息
	switch c.Type {
	case ProviderAliyun, ProviderTencent:
		if c.AccessKeyID == "" || c.AccessKeySecret == "" {
			return fmt.Errorf("%w: access_key_id and access_key_secret are required for %s",
				ErrInvalidParameter, c.Type)
		}
	case ProviderGodaddy:
		if c.AccessKeyID == "" || c.AccessKeySecret == "" {
			return fmt.Errorf("%w: api key and secret are required for godaddy",
				ErrInvalidParameter)
		}
	case ProviderAkamai:
		if c.ConfigPath == "" {
			return fmt.Errorf("%w: config_path is required for akamai",
				ErrInvalidParameter)
		}
	default:
		return fmt.Errorf("%w: unsupported provider type: %s",
			ErrInvalidParameter, c.Type)
	}

	// 验证超时设置
	if c.Timeout <= 0 {
		c.Timeout = 30 * time.Second
	}
	if c.ConnectTimeout <= 0 {
		c.ConnectTimeout = 10 * time.Second
	}
	if c.ReadTimeout <= 0 {
		c.ReadTimeout = 20 * time.Second
	}

	// 验证重试设置
	if c.MaxRetries < 0 {
		c.MaxRetries = 0
	}
	if c.RetryInterval <= 0 {
		c.RetryInterval = 1 * time.Second
	}

	return nil
}

// AliyunConfig 阿里云专用配置
type AliyunConfig struct {
	*ProviderConfig
	RegionID string `json:"region_id"` // 如 cn-hangzhou
}

// NewAliyunConfig 创建阿里云配置
func NewAliyunConfig(accessKeyID, accessKeySecret string) *AliyunConfig {
	config := DefaultProviderConfig(ProviderAliyun)
	config.AccessKeyID = accessKeyID
	config.AccessKeySecret = accessKeySecret

	return &AliyunConfig{
		ProviderConfig: config,
		RegionID:       "cn-hangzhou", // 默认区域
	}
}

// GodaddyConfig GoDaddy专用配置
type GodaddyConfig struct {
	*ProviderConfig
	OTEAPI bool `json:"ote_api"` // 是否使用OTE测试环境
}

// NewGodaddyConfig 创建GoDaddy配置
func NewGodaddyConfig(apiKey, apiSecret string) *GodaddyConfig {
	config := DefaultProviderConfig(ProviderGodaddy)
	config.AccessKeyID = apiKey
	config.AccessKeySecret = apiSecret

	return &GodaddyConfig{
		ProviderConfig: config,
		OTEAPI:         false,
	}
}

// AkamaiConfig Akamai专用配置
type AkamaiConfig struct {
	*ProviderConfig
	Section string `json:"section"` // 配置文件section，默认为default
}

// NewAkamaiConfig 创建Akamai配置
func NewAkamaiConfig(configPath string) *AkamaiConfig {
	config := DefaultProviderConfig(ProviderAkamai)
	config.ConfigPath = configPath

	return &AkamaiConfig{
		ProviderConfig: config,
		Section:        "default",
	}
}

// TencentConfig 腾讯云专用配置
type TencentConfig struct {
	*ProviderConfig
	Region string `json:"region"` // 如 ap-guangzhou
}

// NewTencentConfig 创建腾讯云配置
func NewTencentConfig(secretID, secretKey string) *TencentConfig {
	config := DefaultProviderConfig(ProviderTencent)
	config.AccessKeyID = secretID
	config.AccessKeySecret = secretKey

	return &TencentConfig{
		ProviderConfig: config,
		Region:         "ap-guangzhou", // 默认区域
	}
}

// ClientOptions DNS客户端选项
type ClientOptions struct {
	// 默认提供商配置
	DefaultProvider ProviderType `json:"default_provider"`

	// 多提供商配置
	Providers map[ProviderType]*ProviderConfig `json:"providers"`

	// 全局设置
	EnableMetrics bool `json:"enable_metrics"`
	EnableCache   bool `json:"enable_cache"`
	CacheTTL      time.Duration `json:"cache_ttl"`

	// 日志设置
	Logger Logger `json:"-"` // 自定义日志接口
}

// DefaultClientOptions 返回默认客户端选项
func DefaultClientOptions() *ClientOptions {
	return &ClientOptions{
		DefaultProvider: ProviderAliyun,
		Providers:       make(map[ProviderType]*ProviderConfig),
		EnableMetrics:   false,
		EnableCache:     false,
		CacheTTL:        5 * time.Minute,
	}
}

// AddProvider 添加提供商配置
func (o *ClientOptions) AddProvider(config *ProviderConfig) error {
	if err := config.Validate(); err != nil {
		return err
	}
	o.Providers[config.Type] = config
	return nil
}

// GetProvider 获取提供商配置
func (o *ClientOptions) GetProvider(providerType ProviderType) (*ProviderConfig, error) {
	config, ok := o.Providers[providerType]
	if !ok {
		return nil, fmt.Errorf("provider %s not configured", providerType)
	}
	return config, nil
}
