package aliyun

import (
	"context"
	"fmt"

	alidns "github.com/alibabacloud-go/alidns-20150109/v4/client"
	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	util "github.com/alibabacloud-go/tea-utils/v2/service"
	"github.com/alibabacloud-go/tea/tea"
	"github.com/micro-wq/dnsmanager"
)

// Provider 阿里云DNS提供商
type Provider struct {
	*dnsmanager.BaseProvider
	client *alidns.Client
	config *dnsmanager.ProviderConfig
	logger dnsmanager.Logger
}

// NewProvider 创建阿里云DNS提供商
func NewProvider(config *dnsmanager.ProviderConfig) (dnsmanager.Provider, error) {
	if err := config.Validate(); err != nil {
		return nil, err
	}

	// 创建阿里云SDK客户端
	sdkConfig := &openapi.Config{
		AccessKeyId:     tea.String(config.AccessKeyID),
		AccessKeySecret: tea.String(config.AccessKeySecret),
		Endpoint:        tea.String("alidns.cn-hangzhou.aliyuncs.com"),
	}

	if config.Endpoint != "" {
		sdkConfig.Endpoint = tea.String(config.Endpoint)
	}

	if config.ConnectTimeout > 0 {
		sdkConfig.ConnectTimeout = tea.Int(int(config.ConnectTimeout.Milliseconds()))
	}

	if config.ReadTimeout > 0 {
		sdkConfig.ReadTimeout = tea.Int(int(config.ReadTimeout.Milliseconds()))
	}

	client, err := alidns.NewClient(sdkConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to create aliyun client: %w", err)
	}

	logger := config.Extra["logger"]
	if logger == nil {
		logger = dnsmanager.NewDefaultLogger(dnsmanager.LogLevelInfo)
	}

	return &Provider{
		BaseProvider: &dnsmanager.BaseProvider{},
		client:       client,
		config:       config,
		logger:       logger.(dnsmanager.Logger),
	}, nil
}

// GetProviderType 获取提供商类型
func (p *Provider) GetProviderType() dnsmanager.ProviderType {
	return dnsmanager.ProviderAliyun
}

// CreateRecord 创建DNS记录
// 参考: https://help.aliyun.com/zh/dns/api-alidns-2015-01-09-adddomainrecord
func (p *Provider) CreateRecord(ctx context.Context, req *dnsmanager.CreateRecordRequest) (*dnsmanager.OperationResult, error) {
	p.logger.Info("Creating aliyun DNS record", "domain", req.DomainName, "rr", req.RR, "type", req.Type)

	// 构建请求
	addRequest := &alidns.AddDomainRecordRequest{
		DomainName: tea.String(req.DomainName),
		RR:         tea.String(req.RR),
		Type:       tea.String(string(req.Type)),
		Value:      tea.String(req.Value),
	}

	if req.TTL > 0 {
		addRequest.TTL = tea.Int64(int64(req.TTL))
	}

	if req.Priority > 0 {
		addRequest.Priority = tea.Int64(int64(req.Priority))
	}

	if req.Line != "" {
		addRequest.Line = tea.String(req.Line)
	}

	runtime := &util.RuntimeOptions{}
	if p.config.ConnectTimeout > 0 {
		runtime.ConnectTimeout = tea.Int(int(p.config.ConnectTimeout.Milliseconds()))
	}
	if p.config.ReadTimeout > 0 {
		runtime.ReadTimeout = tea.Int(int(p.config.ReadTimeout.Milliseconds()))
	}

	// 发送请求
	resp, err := p.client.AddDomainRecordWithOptions(addRequest, runtime)
	if err != nil {
		p.logger.Error("Failed to create aliyun DNS record", "error", err)
		return nil, p.handleError(err, "AddDomainRecord")
	}

	p.logger.Info("Aliyun DNS record created", "record_id", tea.StringValue(resp.Body.RecordId))

	return &dnsmanager.OperationResult{
		Success:   true,
		RecordID:  tea.StringValue(resp.Body.RecordId),
		Message:   "Record created successfully",
		RequestID: tea.StringValue(resp.Body.RequestId),
	}, nil
}

// GetRecord 获取DNS记录
func (p *Provider) GetRecord(ctx context.Context, req *dnsmanager.GetRecordRequest) (*dnsmanager.Record, error) {
	p.logger.Info("Getting aliyun DNS record", "record_id", req.RecordID)

	describeRequest := &alidns.DescribeDomainRecordInfoRequest{
		RecordId: tea.String(req.RecordID),
	}

	runtime := &util.RuntimeOptions{}
	resp, err := p.client.DescribeDomainRecordInfoWithOptions(describeRequest, runtime)
	if err != nil {
		p.logger.Error("Failed to get aliyun DNS record", "error", err)
		return nil, p.handleError(err, "DescribeDomainRecordInfo")
	}

	return p.convertToRecord(resp.Body), nil
}

// UpdateRecord 更新DNS记录
// 参考: https://help.aliyun.com/zh/dns/api-alidns-2015-01-09-updatedomainrecord
func (p *Provider) UpdateRecord(ctx context.Context, req *dnsmanager.UpdateRecordRequest) (*dnsmanager.OperationResult, error) {
	p.logger.Info("Updating aliyun DNS record", "record_id", req.RecordID)

	updateRequest := &alidns.UpdateDomainRecordRequest{
		RecordId: tea.String(req.RecordID),
		RR:       tea.String(req.RR),
		Type:     tea.String(string(req.Type)),
		Value:    tea.String(req.Value),
	}

	if req.TTL > 0 {
		updateRequest.TTL = tea.Int64(int64(req.TTL))
	}

	if req.Priority > 0 {
		updateRequest.Priority = tea.Int64(int64(req.Priority))
	}

	if req.Line != "" {
		updateRequest.Line = tea.String(req.Line)
	}

	runtime := &util.RuntimeOptions{}
	resp, err := p.client.UpdateDomainRecordWithOptions(updateRequest, runtime)
	if err != nil {
		p.logger.Error("Failed to update aliyun DNS record", "error", err)
		return nil, p.handleError(err, "UpdateDomainRecord")
	}

	p.logger.Info("Aliyun DNS record updated", "record_id", tea.StringValue(resp.Body.RecordId))

	return &dnsmanager.OperationResult{
		Success:   true,
		RecordID:  tea.StringValue(resp.Body.RecordId),
		Message:   "Record updated successfully",
		RequestID: tea.StringValue(resp.Body.RequestId),
	}, nil
}

// DeleteRecord 删除DNS记录
func (p *Provider) DeleteRecord(ctx context.Context, req *dnsmanager.DeleteRecordRequest) (*dnsmanager.OperationResult, error) {
	p.logger.Info("Deleting aliyun DNS record", "record_id", req.RecordID)

	deleteRequest := &alidns.DeleteDomainRecordRequest{
		RecordId: tea.String(req.RecordID),
	}

	runtime := &util.RuntimeOptions{}
	resp, err := p.client.DeleteDomainRecordWithOptions(deleteRequest, runtime)
	if err != nil {
		p.logger.Error("Failed to delete aliyun DNS record", "error", err)
		return nil, p.handleError(err, "DeleteDomainRecord")
	}

	p.logger.Info("Aliyun DNS record deleted", "record_id", req.RecordID)

	return &dnsmanager.OperationResult{
		Success:   true,
		RecordID:  req.RecordID,
		Message:   "Record deleted successfully",
		RequestID: tea.StringValue(resp.Body.RequestId),
	}, nil
}

// ListRecords 列出DNS记录
func (p *Provider) ListRecords(ctx context.Context, req *dnsmanager.ListRecordsRequest) (*dnsmanager.RecordSet, error) {
	p.logger.Info("Listing aliyun DNS records", "domain", req.DomainName)

	listRequest := &alidns.DescribeDomainRecordsRequest{
		DomainName: tea.String(req.DomainName),
	}

	if req.RR != "" {
		listRequest.RRKeyWord = tea.String(req.RR)
	}

	if req.Type != "" {
		listRequest.TypeKeyWord = tea.String(string(req.Type))
	}

	if req.Value != "" {
		listRequest.ValueKeyWord = tea.String(req.Value)
	}

	pageNumber := req.PageNumber
	if pageNumber <= 0 {
		pageNumber = 1
	}
	listRequest.PageNumber = tea.Int64(int64(pageNumber))

	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 100
	}
	if pageSize > 500 {
		pageSize = 500 // 阿里云最大500
	}
	listRequest.PageSize = tea.Int64(int64(pageSize))

	runtime := &util.RuntimeOptions{}
	resp, err := p.client.DescribeDomainRecordsWithOptions(listRequest, runtime)
	if err != nil {
		p.logger.Error("Failed to list aliyun DNS records", "error", err)
		return nil, p.handleError(err, "DescribeDomainRecords")
	}

	records := make([]*dnsmanager.Record, 0, len(resp.Body.DomainRecords.Record))
	for _, r := range resp.Body.DomainRecords.Record {
		records = append(records, p.convertRecordToStandard(r))
	}

	return &dnsmanager.RecordSet{
		Records: records,
		Total:   int(tea.Int64Value(resp.Body.TotalCount)),
	}, nil
}

// GetRecordByRRAndType 根据RR和类型获取记录
func (p *Provider) GetRecordByRRAndType(ctx context.Context, domainName, rr string, recordType dnsmanager.RecordType) (*dnsmanager.Record, error) {
	records, err := p.ListRecords(ctx, &dnsmanager.ListRecordsRequest{
		DomainName: domainName,
		RR:         rr,
		Type:       recordType,
		PageSize:   10,
	})

	if err != nil {
		return nil, err
	}

	if len(records.Records) == 0 {
		return nil, dnsmanager.ErrRecordNotFound
	}

	return records.Records[0], nil
}

// UpsertRecord 创建或更新记录
func (p *Provider) UpsertRecord(ctx context.Context, req *dnsmanager.CreateRecordRequest) (*dnsmanager.OperationResult, error) {
	// 先查询记录是否存在
	existingRecord, err := p.GetRecordByRRAndType(ctx, req.DomainName, req.RR, req.Type)

	if err != nil && !dnsmanager.IsRecordNotFoundError(err) {
		return nil, err
	}

	// 记录不存在，创建新记录
	if existingRecord == nil {
		return p.CreateRecord(ctx, req)
	}

	// 记录存在，更新记录
	updateReq := &dnsmanager.UpdateRecordRequest{
		RecordID:   existingRecord.ID,
		DomainName: req.DomainName,
		RR:         req.RR,
		Type:       req.Type,
		Value:      req.Value,
		TTL:        req.TTL,
		Priority:   req.Priority,
		Line:       req.Line,
		Remark:     req.Remark,
	}

	return p.UpdateRecord(ctx, updateReq)
}

// HealthCheck 健康检查
func (p *Provider) HealthCheck(ctx context.Context) error {
	// 尝试列出域名记录来验证连接
	_, err := p.client.DescribeDomainsWithOptions(&alidns.DescribeDomainsRequest{
		PageSize:   tea.Int64(1),
		PageNumber: tea.Int64(1),
	}, &util.RuntimeOptions{})

	if err != nil {
		return fmt.Errorf("aliyun health check failed: %w", err)
	}

	return nil
}

// ==================== 辅助方法 ====================

// convertToRecord 转换阿里云记录为标准格式
func (p *Provider) convertToRecord(body *alidns.DescribeDomainRecordInfoResponseBody) *dnsmanager.Record {
	record := &dnsmanager.Record{
		ID:         tea.StringValue(body.RecordId),
		DomainName: tea.StringValue(body.DomainName),
		RR:         tea.StringValue(body.RR),
		Type:       dnsmanager.RecordType(tea.StringValue(body.Type)),
		Value:      tea.StringValue(body.Value),
		TTL:        int(tea.Int64Value(body.TTL)),
		Line:       tea.StringValue(body.Line),
		Status:     dnsmanager.RecordStatus(tea.StringValue(body.Status)),
		Extra:      make(map[string]interface{}),
	}

	if body.Priority != nil {
		record.Priority = int(tea.Int64Value(body.Priority))
	}

	return record
}

// convertRecordToStandard 转换阿里云记录列表项为标准格式
func (p *Provider) convertRecordToStandard(r *alidns.DescribeDomainRecordsResponseBodyDomainRecordsRecord) *dnsmanager.Record {
	record := &dnsmanager.Record{
		ID:         tea.StringValue(r.RecordId),
		DomainName: tea.StringValue(r.DomainName),
		RR:         tea.StringValue(r.RR),
		Type:       dnsmanager.RecordType(tea.StringValue(r.Type)),
		Value:      tea.StringValue(r.Value),
		TTL:        int(tea.Int64Value(r.TTL)),
		Line:       tea.StringValue(r.Line),
		Status:     dnsmanager.RecordStatus(tea.StringValue(r.Status)),
		Remark:     tea.StringValue(r.Remark),
		Extra:      make(map[string]interface{}),
	}

	if r.Priority != nil {
		record.Priority = int(tea.Int64Value(r.Priority))
	}

	if r.Weight != nil {
		record.Weight = int(tea.Int32Value(r.Weight))
	}

	return record
}

// handleError 处理阿里云SDK错误
func (p *Provider) handleError(err error, operation string) error {
	if err == nil {
		return nil
	}

	// 解析阿里云SDK错误
	errMsg := err.Error()

	// 判断常见错误类型
	switch {
	case contains(errMsg, "InvalidDomainName"), contains(errMsg, "InvalidRR"):
		return dnsmanager.NewDNSError("aliyun", "InvalidParameter", errMsg, err)
	case contains(errMsg, "RecordNotFound"), contains(errMsg, "DomainRecordNotBelongToUser"):
		return dnsmanager.NewDNSError("aliyun", "RecordNotFound", errMsg, err)
	case contains(errMsg, "DomainRecordDuplicate"):
		return dnsmanager.NewDNSError("aliyun", "RecordAlreadyExists", errMsg, err)
	case contains(errMsg, "Forbidden.RAM"), contains(errMsg, "InvalidAccessKeyId"):
		return dnsmanager.NewDNSError("aliyun", "AuthenticationFailed", errMsg, err)
	case contains(errMsg, "Throttling"):
		return dnsmanager.NewDNSError("aliyun", "RateLimitExceeded", errMsg, err)
	default:
		return dnsmanager.NewDNSError("aliyun", "ProviderError", errMsg, err)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && (s[:len(substr)] == substr || s[len(s)-len(substr):] == substr))
}

// 注册阿里云提供商工厂
func init() {
	dnsmanager.RegisterProviderFactory(dnsmanager.ProviderAliyun, NewProvider)
}
