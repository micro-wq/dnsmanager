package dnsmanager

import (
	"context"
)

// Provider DNS服务提供商接口
// 所有DNS提供商都需要实现此接口
type Provider interface {
	// GetProviderType 获取提供商类型
	GetProviderType() ProviderType

	// ==================== 记录管理 ====================

	// CreateRecord 创建DNS记录
	CreateRecord(ctx context.Context, req *CreateRecordRequest) (*OperationResult, error)

	// GetRecord 获取单条DNS记录
	GetRecord(ctx context.Context, req *GetRecordRequest) (*Record, error)

	// UpdateRecord 更新DNS记录
	UpdateRecord(ctx context.Context, req *UpdateRecordRequest) (*OperationResult, error)

	// DeleteRecord 删除DNS记录
	DeleteRecord(ctx context.Context, req *DeleteRecordRequest) (*OperationResult, error)

	// ListRecords 列出DNS记录
	ListRecords(ctx context.Context, req *ListRecordsRequest) (*RecordSet, error)

	// BatchCreateRecords 批量创建DNS记录
	BatchCreateRecords(ctx context.Context, reqs []*CreateRecordRequest) ([]*OperationResult, error)

	// BatchDeleteRecords 批量删除DNS记录
	BatchDeleteRecords(ctx context.Context, reqs []*DeleteRecordRequest) ([]*OperationResult, error)

	// ==================== 便捷方法 ====================

	// GetRecordByRRAndType 根据主机记录和类型获取记录
	GetRecordByRRAndType(ctx context.Context, domainName, rr string, recordType RecordType) (*Record, error)

	// UpsertRecord 创建或更新记录（如果存在则更新，不存在则创建）
	UpsertRecord(ctx context.Context, req *CreateRecordRequest) (*OperationResult, error)

	// EnableRecord 启用记录
	EnableRecord(ctx context.Context, recordID, domainName string) (*OperationResult, error)

	// DisableRecord 禁用记录
	DisableRecord(ctx context.Context, recordID, domainName string) (*OperationResult, error)

	// ==================== 域名管理 ====================

	// GetDomain 获取域名信息
	GetDomain(ctx context.Context, domainName string) (*Domain, error)

	// ListDomains 列出所有域名
	ListDomains(ctx context.Context, req *ListDomainsRequest) (*DomainSet, error)

	// ==================== 健康检查 ====================

	// HealthCheck 健康检查
	HealthCheck(ctx context.Context) error
}

// ProviderFactory 提供商工厂函数类型
type ProviderFactory func(config *ProviderConfig) (Provider, error)

// BaseProvider 基础Provider实现（提供部分默认实现）
type BaseProvider struct {
	providerType ProviderType
	config       *ProviderConfig
}

// GetProviderType 获取提供商类型
func (b *BaseProvider) GetProviderType() ProviderType {
	return b.providerType
}

// BatchCreateRecords 默认的批量创建实现（逐个创建）
func (b *BaseProvider) BatchCreateRecords(ctx context.Context, reqs []*CreateRecordRequest) ([]*OperationResult, error) {
	results := make([]*OperationResult, 0, len(reqs))
	// for _ := range reqs {
	// 	// 需要子类实现CreateRecord
	// 	results = append(results, &OperationResult{
	// 		Success: false,
	// 		Message: "BatchCreateRecords not implemented",
	// 	})
	// }
	return results, ErrUnsupportedOperation
}

// BatchDeleteRecords 默认的批量删除实现（逐个删除）
func (b *BaseProvider) BatchDeleteRecords(ctx context.Context, reqs []*DeleteRecordRequest) ([]*OperationResult, error) {
	results := make([]*OperationResult, 0, len(reqs))
	// for _, req := range reqs {
	// 	// 需要子类实现DeleteRecord
	// 	results = append(results, &OperationResult{
	// 		Success: false,
	// 		Message: "BatchDeleteRecords not implemented",
	// 	})
	// }
	return results, ErrUnsupportedOperation
}

// GetRecordByRRAndType 根据RR和类型获取记录的默认实现
func (b *BaseProvider) GetRecordByRRAndType(ctx context.Context, domainName, rr string, recordType RecordType) (*Record, error) {
	// 通过ListRecords过滤
	records, err := b.listRecordsForFilter(ctx, domainName, rr, recordType)
	if err != nil {
		return nil, err
	}

	if len(records.Records) == 0 {
		return nil, ErrRecordNotFound
	}

	return records.Records[0], nil
}

// listRecordsForFilter 内部方法，子类需要实现实际的ListRecords
func (b *BaseProvider) listRecordsForFilter(ctx context.Context, domainName, rr string, recordType RecordType) (*RecordSet, error) {
	return nil, ErrUnsupportedOperation
}

// EnableRecord 默认实现（部分提供商可能不支持）
func (b *BaseProvider) EnableRecord(ctx context.Context, recordID, domainName string) (*OperationResult, error) {
	return nil, ErrUnsupportedOperation
}

// DisableRecord 默认实现（部分提供商可能不支持）
func (b *BaseProvider) DisableRecord(ctx context.Context, recordID, domainName string) (*OperationResult, error) {
	return nil, ErrUnsupportedOperation
}

// GetDomain 默认实现
func (b *BaseProvider) GetDomain(ctx context.Context, domainName string) (*Domain, error) {
	return nil, ErrUnsupportedOperation
}

// ListDomains 默认实现
func (b *BaseProvider) ListDomains(ctx context.Context, req *ListDomainsRequest) (*DomainSet, error) {
	return nil, ErrUnsupportedOperation
}

// HealthCheck 默认实现
func (b *BaseProvider) HealthCheck(ctx context.Context) error {
	return nil
}
