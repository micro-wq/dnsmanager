package dnsmanager

import (
	"context"
	"fmt"
	"sync"
)

// Client DNS管理客户端
// 统一管理多个DNS提供商
type Client struct {
	options   *ClientOptions
	providers map[ProviderType]Provider
	logger    Logger
	mu        sync.RWMutex
}

// NewClient 创建DNS客户端
func NewClient(options *ClientOptions) (*Client, error) {
	if options == nil {
		options = DefaultClientOptions()
	}

	// 设置默认日志器
	logger := options.Logger
	if logger == nil {
		logger = NewDefaultLogger(LogLevelInfo)
	}

	client := &Client{
		options:   options,
		providers: make(map[ProviderType]Provider),
		logger:    logger,
	}

	// 初始化所有配置的提供商
	for providerType, config := range options.Providers {
		provider, err := client.createProvider(providerType, config)
		if err != nil {
			logger.Error("Failed to create provider", "type", providerType, "error", err)
			continue
		}
		client.providers[providerType] = provider
		logger.Info("Provider initialized", "type", providerType)
	}

	if len(client.providers) == 0 {
		return nil, fmt.Errorf("no providers initialized")
	}

	return client, nil
}

// createProvider 创建提供商实例
func (c *Client) createProvider(providerType ProviderType, config *ProviderConfig) (Provider, error) {
	// 这里会根据类型创建对应的Provider
	// 具体实现在各个provider包中
	factory, ok := GetProviderFactory(providerType)
	if !ok {
		return nil, fmt.Errorf("provider factory not found for %s", providerType)
	}

	return factory(config)
}

// GetProvider 获取指定类型的提供商
func (c *Client) GetProvider(providerType ProviderType) (Provider, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	provider, ok := c.providers[providerType]
	if !ok {
		return nil, fmt.Errorf("provider %s not found", providerType)
	}

	return provider, nil
}

// GetDefaultProvider 获取默认提供商
func (c *Client) GetDefaultProvider() (Provider, error) {
	return c.GetProvider(c.options.DefaultProvider)
}

// AddProvider 动态添加提供商
func (c *Client) AddProvider(config *ProviderConfig) error {
	if err := config.Validate(); err != nil {
		return err
	}

	provider, err := c.createProvider(config.Type, config)
	if err != nil {
		return err
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	c.providers[config.Type] = provider
	c.options.Providers[config.Type] = config

	c.logger.Info("Provider added", "type", config.Type)
	return nil
}

// RemoveProvider 移除提供商
func (c *Client) RemoveProvider(providerType ProviderType) {
	c.mu.Lock()
	defer c.mu.Unlock()

	delete(c.providers, providerType)
	delete(c.options.Providers, providerType)

	c.logger.Info("Provider removed", "type", providerType)
}

// ListProviders 列出所有已配置的提供商
func (c *Client) ListProviders() []ProviderType {
	c.mu.RLock()
	defer c.mu.RUnlock()

	types := make([]ProviderType, 0, len(c.providers))
	for t := range c.providers {
		types = append(types, t)
	}
	return types
}

// ==================== 记录管理方法（委托给提供商） ====================

// CreateRecord 创建DNS记录（使用默认提供商）
func (c *Client) CreateRecord(ctx context.Context, req *CreateRecordRequest) (*OperationResult, error) {
	provider, err := c.GetDefaultProvider()
	if err != nil {
		return nil, err
	}
	return provider.CreateRecord(ctx, req)
}

// CreateRecordWith 使用指定提供商创建DNS记录
func (c *Client) CreateRecordWith(ctx context.Context, providerType ProviderType, req *CreateRecordRequest) (*OperationResult, error) {
	provider, err := c.GetProvider(providerType)
	if err != nil {
		return nil, err
	}
	return provider.CreateRecord(ctx, req)
}

// GetRecord 获取DNS记录（使用默认提供商）
func (c *Client) GetRecord(ctx context.Context, req *GetRecordRequest) (*Record, error) {
	provider, err := c.GetDefaultProvider()
	if err != nil {
		return nil, err
	}
	return provider.GetRecord(ctx, req)
}

// GetRecordWith 使用指定提供商获取DNS记录
func (c *Client) GetRecordWith(ctx context.Context, providerType ProviderType, req *GetRecordRequest) (*Record, error) {
	provider, err := c.GetProvider(providerType)
	if err != nil {
		return nil, err
	}
	return provider.GetRecord(ctx, req)
}

// UpdateRecord 更新DNS记录（使用默认提供商）
func (c *Client) UpdateRecord(ctx context.Context, req *UpdateRecordRequest) (*OperationResult, error) {
	provider, err := c.GetDefaultProvider()
	if err != nil {
		return nil, err
	}
	return provider.UpdateRecord(ctx, req)
}

// UpdateRecordWith 使用指定提供商更新DNS记录
func (c *Client) UpdateRecordWith(ctx context.Context, providerType ProviderType, req *UpdateRecordRequest) (*OperationResult, error) {
	provider, err := c.GetProvider(providerType)
	if err != nil {
		return nil, err
	}
	return provider.UpdateRecord(ctx, req)
}

// DeleteRecord 删除DNS记录（使用默认提供商）
func (c *Client) DeleteRecord(ctx context.Context, req *DeleteRecordRequest) (*OperationResult, error) {
	provider, err := c.GetDefaultProvider()
	if err != nil {
		return nil, err
	}
	return provider.DeleteRecord(ctx, req)
}

// DeleteRecordWith 使用指定提供商删除DNS记录
func (c *Client) DeleteRecordWith(ctx context.Context, providerType ProviderType, req *DeleteRecordRequest) (*OperationResult, error) {
	provider, err := c.GetProvider(providerType)
	if err != nil {
		return nil, err
	}
	return provider.DeleteRecord(ctx, req)
}

// ListRecords 列出DNS记录（使用默认提供商）
func (c *Client) ListRecords(ctx context.Context, req *ListRecordsRequest) (*RecordSet, error) {
	provider, err := c.GetDefaultProvider()
	if err != nil {
		return nil, err
	}
	return provider.ListRecords(ctx, req)
}

// ListRecordsWith 使用指定提供商列出DNS记录
func (c *Client) ListRecordsWith(ctx context.Context, providerType ProviderType, req *ListRecordsRequest) (*RecordSet, error) {
	provider, err := c.GetProvider(providerType)
	if err != nil {
		return nil, err
	}
	return provider.ListRecords(ctx, req)
}

// UpsertRecord 创建或更新记录（使用默认提供商）
func (c *Client) UpsertRecord(ctx context.Context, req *CreateRecordRequest) (*OperationResult, error) {
	provider, err := c.GetDefaultProvider()
	if err != nil {
		return nil, err
	}
	return provider.UpsertRecord(ctx, req)
}

// UpsertRecordWith 使用指定提供商创建或更新记录
func (c *Client) UpsertRecordWith(ctx context.Context, providerType ProviderType, req *CreateRecordRequest) (*OperationResult, error) {
	provider, err := c.GetProvider(providerType)
	if err != nil {
		return nil, err
	}
	return provider.UpsertRecord(ctx, req)
}

// BatchCreateRecords 批量创建记录（使用默认提供商）
func (c *Client) BatchCreateRecords(ctx context.Context, reqs []*CreateRecordRequest) ([]*OperationResult, error) {
	provider, err := c.GetDefaultProvider()
	if err != nil {
		return nil, err
	}
	return provider.BatchCreateRecords(ctx, reqs)
}

// BatchDeleteRecords 批量删除记录（使用默认提供商）
func (c *Client) BatchDeleteRecords(ctx context.Context, reqs []*DeleteRecordRequest) ([]*OperationResult, error) {
	provider, err := c.GetDefaultProvider()
	if err != nil {
		return nil, err
	}
	return provider.BatchDeleteRecords(ctx, reqs)
}

// ==================== 便捷方法 ====================

// GetRecordByRRAndType 根据RR和类型获取记录
func (c *Client) GetRecordByRRAndType(ctx context.Context, providerType ProviderType, domainName, rr string, recordType RecordType) (*Record, error) {
	provider, err := c.GetProvider(providerType)
	if err != nil {
		return nil, err
	}
	return provider.GetRecordByRRAndType(ctx, domainName, rr, recordType)
}

// ==================== 域名管理 ====================

// GetDomain 获取域名信息
func (c *Client) GetDomain(ctx context.Context, providerType ProviderType, domainName string) (*Domain, error) {
	provider, err := c.GetProvider(providerType)
	if err != nil {
		return nil, err
	}
	return provider.GetDomain(ctx, domainName)
}

// ListDomains 列出域名
func (c *Client) ListDomains(ctx context.Context, providerType ProviderType, req *ListDomainsRequest) (*DomainSet, error) {
	provider, err := c.GetProvider(providerType)
	if err != nil {
		return nil, err
	}
	return provider.ListDomains(ctx, req)
}

// ==================== 健康检查 ====================

// HealthCheckAll 检查所有提供商的健康状态
func (c *Client) HealthCheckAll(ctx context.Context) map[ProviderType]error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	results := make(map[ProviderType]error)
	for providerType, provider := range c.providers {
		err := provider.HealthCheck(ctx)
		results[providerType] = err
	}

	return results
}

// HealthCheck 检查指定提供商的健康状态
func (c *Client) HealthCheck(ctx context.Context, providerType ProviderType) error {
	provider, err := c.GetProvider(providerType)
	if err != nil {
		return err
	}
	return provider.HealthCheck(ctx)
}

// Close 关闭客户端，释放资源
func (c *Client) Close() error {
	c.logger.Info("Closing DNS client")
	// 这里可以添加资源清理逻辑
	return nil
}

// ==================== 提供商工厂注册 ====================

var (
	providerFactories = make(map[ProviderType]ProviderFactory)
	factoryMu         sync.RWMutex
)

// RegisterProviderFactory 注册提供商工厂
func RegisterProviderFactory(providerType ProviderType, factory ProviderFactory) {
	factoryMu.Lock()
	defer factoryMu.Unlock()
	providerFactories[providerType] = factory
}

// GetProviderFactory 获取提供商工厂
func GetProviderFactory(providerType ProviderType) (ProviderFactory, bool) {
	factoryMu.RLock()
	defer factoryMu.RUnlock()
	factory, ok := providerFactories[providerType]
	return factory, ok
}
