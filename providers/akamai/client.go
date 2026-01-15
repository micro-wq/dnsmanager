package akamai

import (
	"context"
	"fmt"
	"strings"
	"sync"

	dnsv2 "github.com/akamai/AkamaiOPEN-edgegrid-golang/configdns-v2"
	"github.com/akamai/AkamaiOPEN-edgegrid-golang/edgegrid"
	"github.com/micro-wq/dnsmanager"
)

// Provider Akamai DNS提供商实现
type Provider struct {
	*dnsmanager.BaseProvider
	configPath string
	section    string
	config     edgegrid.Config
	mu         sync.RWMutex
	logger     dnsmanager.Logger
}

// NewProvider 创建新的Akamai提供商实例
func NewProvider(providerConfig *dnsmanager.ProviderConfig) (dnsmanager.Provider, error) {
	if providerConfig == nil {
		return nil, fmt.Errorf("%w: provider config is nil", dnsmanager.ErrInvalidParameter)
	}

	if providerConfig.ConfigPath == "" {
		return nil, fmt.Errorf("%w: config_path is required for akamai", dnsmanager.ErrInvalidParameter)
	}

	// 获取section配置，默认为"default"
	section := "default"
	if sectionVal, ok := providerConfig.Extra["section"].(string); ok && sectionVal != "" {
		section = sectionVal
	}

	// 初始化EdgeGrid配置
	config, err := edgegrid.Init(providerConfig.ConfigPath, section)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to init edgegrid config: %v", dnsmanager.ErrAuthenticationFailed, err)
	}

	// 初始化DNS v2客户端
	dnsv2.Init(config)

	provider := &Provider{
		BaseProvider: &dnsmanager.BaseProvider{},
		configPath:   providerConfig.ConfigPath,
		section:      section,
		config:       config,
		logger:       &dnsmanager.DefaultLogger{},
	}

	return provider, nil
}

// GetProviderType 返回提供商类型
func (p *Provider) GetProviderType() dnsmanager.ProviderType {
	return dnsmanager.ProviderAkamai
}

// HealthCheck 健康检查
func (p *Provider) HealthCheck(ctx context.Context) error {
	// 尝试列出zones来验证连接
	_, err := dnsv2.ListZones()
	if err != nil {
		return fmt.Errorf("akamai health check failed: %v", err)
	}
	return nil
}

// CreateRecord 创建DNS记录
func (p *Provider) CreateRecord(ctx context.Context, req *dnsmanager.CreateRecordRequest) (*dnsmanager.OperationResult, error) {
	if err := p.validateCreateRequest(req); err != nil {
		return nil, err
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	// 初始化配置
	dnsv2.Init(p.config)

	// 构建完整的记录名称
	fullName := p.buildFullRecordName(req.DomainName, req.RR)

	// 检查记录是否已存在
	existingRecord, err := dnsv2.GetRecord(req.DomainName, fullName, string(req.Type))
	if err == nil && existingRecord != nil {
		return nil, fmt.Errorf("%w: record %s.%s already exists", dnsmanager.ErrRecordAlreadyExists, req.RR, req.DomainName)
	}

	// 如果不是NotFound错误，返回错误
	if err != nil && !IsNotFoundError(err) {
		p.logger.Error("failed to check existing record", "error", err)
		return nil, fmt.Errorf("failed to check record existence: %v", err)
	}

	// 创建新记录
	newRecord := &dnsv2.RecordBody{
		Name:       fullName,
		RecordType: string(req.Type),
		TTL:        int(req.TTL),
		Target:     []string{req.Value},
	}

	// 保存记录到Akamai
	err = newRecord.Save(req.DomainName, true) // true表示锁定zone
	if err != nil {
		p.logger.Error("failed to create record", "error", err)
		return nil, fmt.Errorf("failed to create akamai record: %v", err)
	}

	p.logger.Info("successfully created record", "rr", req.RR, "domain", req.DomainName, "type", req.Type)

	// 返回创建结果
	recordID := fmt.Sprintf("%s.%s.%s", fullName, req.DomainName, req.Type)
	return &dnsmanager.OperationResult{
		Success:  true,
		RecordID: recordID,
		Message:  "Record created successfully",
	}, nil
}

// GetRecord 获取DNS记录
func (p *Provider) GetRecord(ctx context.Context, req *dnsmanager.GetRecordRequest) (*dnsmanager.Record, error) {
	if req.DomainName == "" {
		return nil, fmt.Errorf("%w: domain_name is required", dnsmanager.ErrInvalidParameter)
	}

	p.mu.RLock()
	defer p.mu.RUnlock()

	// Akamai需要通过RecordID来解析RR和Type
	// RecordID格式: fullname.domain.type
	// 这里我们需要从RecordID中提取信息
	// 但由于GetRecordRequest只有RecordID和DomainName，我们无法直接获取
	// 所以这个方法在Akamai中不太适用，应该使用GetRecordByRRAndType

	return nil, fmt.Errorf("%w: please use GetRecordByRRAndType for Akamai", dnsmanager.ErrUnsupportedOperation)
}

// UpdateRecord 更新DNS记录
func (p *Provider) UpdateRecord(ctx context.Context, req *dnsmanager.UpdateRecordRequest) (*dnsmanager.OperationResult, error) {
	if err := p.validateUpdateRequest(req); err != nil {
		return nil, err
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	// 初始化配置
	dnsv2.Init(p.config)

	// 构建完整的记录名称
	fullName := p.buildFullRecordName(req.DomainName, req.RR)

	// 先获取现有记录
	record, err := dnsv2.GetRecord(req.DomainName, fullName, string(req.Type))
	if err != nil {
		if IsNotFoundError(err) {
			return nil, fmt.Errorf("%w: record %s.%s not found", dnsmanager.ErrRecordNotFound, req.RR, req.DomainName)
		}
		p.logger.Error("failed to get record for update", "error", err)
		return nil, fmt.Errorf("failed to get record for update: %v", err)
	}

	// 更新记录字段
	if req.Value != "" {
		record.Target = []string{req.Value}
	}
	if req.TTL > 0 {
		record.TTL = int(req.TTL)
	}

	// 保存更新
	err = record.Update(req.DomainName, true) // true表示锁定zone
	if err != nil {
		p.logger.Error("failed to update record", "error", err)
		return nil, fmt.Errorf("failed to update akamai record: %v", err)
	}

	p.logger.Info("successfully updated record", "rr", req.RR, "domain", req.DomainName, "type", req.Type)

	// 返回更新结果
	return &dnsmanager.OperationResult{
		Success: true,
		Message: "Record updated successfully",
	}, nil
}

// DeleteRecord 删除DNS记录
func (p *Provider) DeleteRecord(ctx context.Context, req *dnsmanager.DeleteRecordRequest) (*dnsmanager.OperationResult, error) {
	if req.DomainName == "" {
		return nil, fmt.Errorf("%w: domain_name is required", dnsmanager.ErrInvalidParameter)
	}

	// Akamai的DeleteRecord需要通过RecordID解析出RR和Type
	// 但标准的DeleteRecordRequest只有RecordID和DomainName
	// 这里返回不支持的操作错误
	return nil, fmt.Errorf("%w: please use custom delete method with RR and Type for Akamai", dnsmanager.ErrUnsupportedOperation)
}

// ListRecords 列出DNS记录
func (p *Provider) ListRecords(ctx context.Context, req *dnsmanager.ListRecordsRequest) (*dnsmanager.RecordSet, error) {
	if req.DomainName == "" {
		return nil, fmt.Errorf("%w: domain_name is required", dnsmanager.ErrInvalidParameter)
	}

	p.mu.RLock()
	defer p.mu.RUnlock()

	// 初始化配置
	dnsv2.Init(p.config)

	records := make([]*dnsmanager.Record, 0)

	// 根据类型过滤获取记录
	if req.Type != "" {
		// 获取特定类型的记录
		recordType := strings.ToLower(string(req.Type))
		recordName := fmt.Sprintf("all_%s", recordType)

		recordSet, err := dnsv2.GetRecordList(req.DomainName, recordName, recordType)
		if err != nil && !IsNotFoundError(err) {
			p.logger.Error("failed to list records", "type", req.Type, "error", err)
			return nil, fmt.Errorf("failed to list akamai records: %v", err)
		}

		if recordSet != nil {
			for _, rs := range recordSet.Recordsets {
				records = append(records, p.convertAkamaiRecordSet(req.DomainName, &rs))
			}
		}
	} else {
		// 获取所有类型的记录
		commonTypes := []string{"a", "aaaa", "cname", "txt", "mx", "ns"}
		for _, recordType := range commonTypes {
			recordName := fmt.Sprintf("all_%s", recordType)
			recordSet, err := dnsv2.GetRecordList(req.DomainName, recordName, recordType)
			if err != nil {
				// 忽略NotFound错误，某些类型可能不存在
				if IsNotFoundError(err) {
					continue
				}
				p.logger.Warn("failed to list records", "type", recordType, "error", err)
				continue
			}

			if recordSet != nil {
				for _, rs := range recordSet.Recordsets {
					records = append(records, p.convertAkamaiRecordSet(req.DomainName, &rs))
				}
			}
		}
	}

	return &dnsmanager.RecordSet{
		Records: records,
		Total:   len(records),
	}, nil
}

// GetRecordByRRAndType 根据RR和类型获取记录
func (p *Provider) GetRecordByRRAndType(ctx context.Context, domainName, rr string, recordType dnsmanager.RecordType) (*dnsmanager.Record, error) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	// 初始化配置
	dnsv2.Init(p.config)

	// 构建完整的记录名称
	fullName := p.buildFullRecordName(domainName, rr)

	// 获取记录
	record, err := dnsv2.GetRecord(domainName, fullName, string(recordType))
	if err != nil {
		if IsNotFoundError(err) {
			return nil, fmt.Errorf("%w: record %s.%s not found", dnsmanager.ErrRecordNotFound, rr, domainName)
		}
		p.logger.Error("failed to get record", "error", err)
		return nil, fmt.Errorf("failed to get akamai record: %v", err)
	}

	// 转换为统一格式
	return p.convertAkamaiRecord(domainName, rr, record), nil
}

// UpsertRecord 创建或更新记录
func (p *Provider) UpsertRecord(ctx context.Context, req *dnsmanager.CreateRecordRequest) (*dnsmanager.OperationResult, error) {
	// 先尝试获取记录
	_, err := p.GetRecordByRRAndType(ctx, req.DomainName, req.RR, req.Type)

	if err != nil {
		// 如果记录不存在，创建新记录
		if dnsmanager.IsRecordNotFoundError(err) {
			return p.CreateRecord(ctx, req)
		}
		return nil, err
	}

	// 如果记录存在，更新记录
	return p.UpdateRecord(ctx, &dnsmanager.UpdateRecordRequest{
		DomainName: req.DomainName,
		RR:         req.RR,
		Type:       req.Type,
		Value:      req.Value,
		TTL:        req.TTL,
		Line:       req.Line,
		Priority:   req.Priority,
		Weight:     req.Weight,
		Port:       req.Port,
		Remark:     req.Remark,
	})
}

// SetLogger 设置日志记录器
func (p *Provider) SetLogger(logger dnsmanager.Logger) {
	if logger != nil {
		p.logger = logger
	}
}

// 辅助方法

// buildFullRecordName 构建完整的记录名称
func (p *Provider) buildFullRecordName(domainName, rr string) string {
	if rr == "@" || rr == "" {
		return domainName
	}
	return fmt.Sprintf("%s.%s", rr, domainName)
}

// convertAkamaiRecord 将Akamai记录转换为统一格式
func (p *Provider) convertAkamaiRecord(domainName, rr string, record *dnsv2.RecordBody) *dnsmanager.Record {
	if record == nil {
		return nil
	}

	value := ""
	if len(record.Target) > 0 {
		value = record.Target[0]
	}

	return &dnsmanager.Record{
		ID:         fmt.Sprintf("%s.%s.%s", record.Name, domainName, record.RecordType),
		DomainName: domainName,
		RR:         rr,
		Type:       dnsmanager.RecordType(record.RecordType),
		Value:      value,
		TTL:        int(record.TTL),
	}
}

// convertAkamaiRecordSet 将Akamai RecordSet转换为统一格式
func (p *Provider) convertAkamaiRecordSet(domainName string, rs *dnsv2.Recordset) *dnsmanager.Record {
	if rs == nil {
		return nil
	}

	// 从完整名称中提取RR
	fullName := rs.Name
	rr := strings.TrimSuffix(fullName, "."+domainName)
	if rr == domainName {
		rr = "@"
	}

	value := ""
	if len(rs.Rdata) > 0 {
		value = rs.Rdata[0]
	}

	return &dnsmanager.Record{
		ID:         fmt.Sprintf("%s.%s.%s", fullName, domainName, rs.Type),
		DomainName: domainName,
		RR:         rr,
		Type:       dnsmanager.RecordType(rs.Type),
		Value:      value,
		TTL:        int(rs.TTL),
	}
}

// validateCreateRequest 验证创建请求
func (p *Provider) validateCreateRequest(req *dnsmanager.CreateRecordRequest) error {
	if req.DomainName == "" {
		return fmt.Errorf("%w: domain_name is required", dnsmanager.ErrInvalidParameter)
	}
	if req.RR == "" {
		return fmt.Errorf("%w: rr is required", dnsmanager.ErrInvalidParameter)
	}
	if req.Type == "" {
		return fmt.Errorf("%w: type is required", dnsmanager.ErrInvalidParameter)
	}
	if req.Value == "" {
		return fmt.Errorf("%w: value is required", dnsmanager.ErrInvalidParameter)
	}
	if req.TTL <= 0 {
		req.TTL = 600 // 默认TTL
	}
	return nil
}

// validateUpdateRequest 验证更新请求
func (p *Provider) validateUpdateRequest(req *dnsmanager.UpdateRecordRequest) error {
	if req.DomainName == "" {
		return fmt.Errorf("%w: domain_name is required", dnsmanager.ErrInvalidParameter)
	}
	if req.RR == "" {
		return fmt.Errorf("%w: rr is required", dnsmanager.ErrInvalidParameter)
	}
	if req.Type == "" {
		return fmt.Errorf("%w: type is required", dnsmanager.ErrInvalidParameter)
	}
	return nil
}

// 注册Akamai提供商工厂
func init() {
	dnsmanager.RegisterProviderFactory(dnsmanager.ProviderAkamai, NewProvider)
}
