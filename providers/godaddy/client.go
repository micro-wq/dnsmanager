package godaddy

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/micro-wq/dnsmanager"
)

const (
	// APIBaseURL GoDaddy生产环境API地址
	APIBaseURL = "https://api.godaddy.com"
	// OTEBaseURL GoDaddy测试环境API地址
	OTEBaseURL = "https://api.ote-godaddy.com"
)

// Provider GoDaddy DNS提供商
type Provider struct {
	*dnsmanager.BaseProvider
	apiKey     string
	apiSecret  string
	baseURL    string
	httpClient *http.Client
	config     *dnsmanager.ProviderConfig
	logger     dnsmanager.Logger
}

// NewProvider 创建GoDaddy DNS提供商
func NewProvider(config *dnsmanager.ProviderConfig) (dnsmanager.Provider, error) {
	if err := config.Validate(); err != nil {
		return nil, err
	}

	baseURL := APIBaseURL
	if oteAPI, ok := config.Extra["ote_api"].(bool); ok && oteAPI {
		baseURL = OTEBaseURL
	}

	httpClient := &http.Client{
		Timeout: config.Timeout,
		Transport: &http.Transport{
			MaxIdleConns:       config.MaxIdleConns,
			IdleConnTimeout:    config.IdleConnTime,
			MaxConnsPerHost:    config.MaxConnsPerHost,
			DisableKeepAlives:  false,
			DisableCompression: false,
		},
	}

	logger := config.Extra["logger"]
	if logger == nil {
		logger = dnsmanager.NewDefaultLogger(dnsmanager.LogLevelInfo)
	}

	return &Provider{
		BaseProvider: &dnsmanager.BaseProvider{},
		apiKey:       config.AccessKeyID,
		apiSecret:    config.AccessKeySecret,
		baseURL:      baseURL,
		httpClient:   httpClient,
		config:       config,
		logger:       logger.(dnsmanager.Logger),
	}, nil
}

// GetProviderType 获取提供商类型
func (p *Provider) GetProviderType() dnsmanager.ProviderType {
	return dnsmanager.ProviderGodaddy
}

// CreateRecord 创建DNS记录
// 参考: https://developer.godaddy.com/doc/endpoint/domains#/v1/recordAdd
func (p *Provider) CreateRecord(ctx context.Context, req *dnsmanager.CreateRecordRequest) (*dnsmanager.OperationResult, error) {
	p.logger.Info("Creating GoDaddy DNS record", "domain", req.DomainName, "rr", req.RR, "type", req.Type)

	// GoDaddy API使用记录数组格式
	records := []map[string]interface{}{
		{
			"type": string(req.Type),
			"name": req.RR,
			"data": req.Value,
			"ttl":  req.TTL,
		},
	}

	if req.Priority > 0 {
		records[0]["priority"] = req.Priority
	}

	if req.Weight > 0 {
		records[0]["weight"] = req.Weight
	}

	if req.Port > 0 {
		records[0]["port"] = req.Port
	}

	url := fmt.Sprintf("%s/v1/domains/%s/records", p.baseURL, req.DomainName)

	body, err := json.Marshal(records)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "PATCH", url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	httpReq.Header.Set("Authorization", fmt.Sprintf("sso-key %s:%s", p.apiKey, p.apiSecret))
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")

	resp, err := p.httpClient.Do(httpReq)
	if err != nil {
		p.logger.Error("Failed to create GoDaddy DNS record", "error", err)
		return nil, p.handleHTTPError(err, "CreateRecord")
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return nil, p.handleHTTPErrorResponse(resp, "CreateRecord")
	}

	p.logger.Info("GoDaddy DNS record created")

	// GoDaddy不直接返回recordID,需要通过查询获取
	recordID := fmt.Sprintf("%s.%s.%s", req.RR, string(req.Type), req.DomainName)

	return &dnsmanager.OperationResult{
		Success:  true,
		RecordID: recordID,
		Message:  "Record created successfully",
	}, nil
}

// GetRecord 获取DNS记录
func (p *Provider) GetRecord(ctx context.Context, req *dnsmanager.GetRecordRequest) (*dnsmanager.Record, error) {
	p.logger.Info("Getting GoDaddy DNS record", "record_id", req.RecordID)

	// recordID格式: rr.type.domain
	parts := strings.Split(req.RecordID, ".")
	if len(parts) < 3 {
		return nil, fmt.Errorf("invalid record ID format: %s", req.RecordID)
	}

	rr := parts[0]
	recordType := parts[1]
	domain := strings.Join(parts[2:], ".")

	records, err := p.ListRecords(ctx, &dnsmanager.ListRecordsRequest{
		DomainName: domain,
		RR:         rr,
		Type:       dnsmanager.RecordType(recordType),
	})

	if err != nil {
		return nil, err
	}

	if len(records.Records) == 0 {
		return nil, dnsmanager.ErrRecordNotFound
	}

	return records.Records[0], nil
}

// UpdateRecord 更新DNS记录
// 参考: https://developer.godaddy.com/doc/endpoint/domains#/v1/recordReplaceTypeName
func (p *Provider) UpdateRecord(ctx context.Context, req *dnsmanager.UpdateRecordRequest) (*dnsmanager.OperationResult, error) {
	p.logger.Info("Updating GoDaddy DNS record", "record_id", req.RecordID)

	// GoDaddy更新记录使用PUT方法，替换指定类型和名称的所有记录
	records := []map[string]interface{}{
		{
			"data": req.Value,
			"ttl":  req.TTL,
		},
	}

	if req.Priority > 0 {
		records[0]["priority"] = req.Priority
	}

	if req.Weight > 0 {
		records[0]["weight"] = req.Weight
	}

	if req.Port > 0 {
		records[0]["port"] = req.Port
	}

	url := fmt.Sprintf("%s/v1/domains/%s/records/%s/%s",
		p.baseURL, req.DomainName, string(req.Type), req.RR)

	body, err := json.Marshal(records)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "PUT", url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}

	httpReq.Header.Set("Authorization", fmt.Sprintf("sso-key %s:%s", p.apiKey, p.apiSecret))
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")

	resp, err := p.httpClient.Do(httpReq)
	if err != nil {
		p.logger.Error("Failed to update GoDaddy DNS record", "error", err)
		return nil, p.handleHTTPError(err, "UpdateRecord")
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, p.handleHTTPErrorResponse(resp, "UpdateRecord")
	}

	p.logger.Info("GoDaddy DNS record updated")

	return &dnsmanager.OperationResult{
		Success:  true,
		RecordID: req.RecordID,
		Message:  "Record updated successfully",
	}, nil
}

// DeleteRecord 删除DNS记录
// 参考: https://developer.godaddy.com/doc/endpoint/domains#/v1/recordDeleteTypeName
func (p *Provider) DeleteRecord(ctx context.Context, req *dnsmanager.DeleteRecordRequest) (*dnsmanager.OperationResult, error) {
	p.logger.Info("Deleting GoDaddy DNS record", "record_id", req.RecordID)

	// 解析recordID
	parts := strings.Split(req.RecordID, ".")
	if len(parts) < 3 {
		return nil, fmt.Errorf("invalid record ID format: %s", req.RecordID)
	}

	rr := parts[0]
	recordType := parts[1]

	url := fmt.Sprintf("%s/v1/domains/%s/records/%s/%s",
		p.baseURL, req.DomainName, recordType, rr)

	httpReq, err := http.NewRequestWithContext(ctx, "DELETE", url, nil)
	if err != nil {
		return nil, err
	}

	httpReq.Header.Set("Authorization", fmt.Sprintf("sso-key %s:%s", p.apiKey, p.apiSecret))
	httpReq.Header.Set("Accept", "application/json")

	resp, err := p.httpClient.Do(httpReq)
	if err != nil {
		p.logger.Error("Failed to delete GoDaddy DNS record", "error", err)
		return nil, p.handleHTTPError(err, "DeleteRecord")
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent && resp.StatusCode != http.StatusOK {
		return nil, p.handleHTTPErrorResponse(resp, "DeleteRecord")
	}

	p.logger.Info("GoDaddy DNS record deleted")

	return &dnsmanager.OperationResult{
		Success:  true,
		RecordID: req.RecordID,
		Message:  "Record deleted successfully",
	}, nil
}

// ListRecords 列出DNS记录
// 参考: https://developer.godaddy.com/doc/endpoint/domains#/v1/recordGet
func (p *Provider) ListRecords(ctx context.Context, req *dnsmanager.ListRecordsRequest) (*dnsmanager.RecordSet, error) {
	p.logger.Info("Listing GoDaddy DNS records", "domain", req.DomainName)

	url := fmt.Sprintf("%s/v1/domains/%s/records", p.baseURL, req.DomainName)

	// GoDaddy支持按类型和名称过滤
	if req.Type != "" && req.RR != "" {
		url = fmt.Sprintf("%s/%s/%s", url, string(req.Type), req.RR)
	} else if req.Type != "" {
		url = fmt.Sprintf("%s/%s", url, string(req.Type))
	}

	httpReq, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	httpReq.Header.Set("Authorization", fmt.Sprintf("sso-key %s:%s", p.apiKey, p.apiSecret))
	httpReq.Header.Set("Accept", "application/json")

	resp, err := p.httpClient.Do(httpReq)
	if err != nil {
		p.logger.Error("Failed to list GoDaddy DNS records", "error", err)
		return nil, p.handleHTTPError(err, "ListRecords")
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, p.handleHTTPErrorResponse(resp, "ListRecords")
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	var godaddyRecords []GoDaddyRecord
	if err := json.Unmarshal(bodyBytes, &godaddyRecords); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	records := make([]*dnsmanager.Record, 0, len(godaddyRecords))
	for _, r := range godaddyRecords {
		records = append(records, p.convertToStandardRecord(&r, req.DomainName))
	}

	return &dnsmanager.RecordSet{
		Records: records,
		Total:   len(records),
	}, nil
}

// GetRecordByRRAndType 根据RR和类型获取记录
func (p *Provider) GetRecordByRRAndType(ctx context.Context, domainName, rr string, recordType dnsmanager.RecordType) (*dnsmanager.Record, error) {
	records, err := p.ListRecords(ctx, &dnsmanager.ListRecordsRequest{
		DomainName: domainName,
		RR:         rr,
		Type:       recordType,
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
	// GoDaddy的PUT方法本身就是upsert语义
	updateReq := &dnsmanager.UpdateRecordRequest{
		RecordID:   fmt.Sprintf("%s.%s.%s", req.RR, string(req.Type), req.DomainName),
		DomainName: req.DomainName,
		RR:         req.RR,
		Type:       req.Type,
		Value:      req.Value,
		TTL:        req.TTL,
		Priority:   req.Priority,
		Weight:     req.Weight,
		Port:       req.Port,
	}

	return p.UpdateRecord(ctx, updateReq)
}

// HealthCheck 健康检查
func (p *Provider) HealthCheck(ctx context.Context) error {
	url := fmt.Sprintf("%s/v1/domains", p.baseURL)

	httpReq, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return err
	}

	httpReq.Header.Set("Authorization", fmt.Sprintf("sso-key %s:%s", p.apiKey, p.apiSecret))
	httpReq.Header.Set("Accept", "application/json")

	resp, err := p.httpClient.Do(httpReq)
	if err != nil {
		return fmt.Errorf("godaddy health check failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("godaddy health check failed with status: %d", resp.StatusCode)
	}

	return nil
}

// ==================== 辅助方法 ====================

// convertToStandardRecord 转换GoDaddy记录为标准格式
func (p *Provider) convertToStandardRecord(r *GoDaddyRecord, domainName string) *dnsmanager.Record {
	recordID := fmt.Sprintf("%s.%s.%s", r.Name, r.Type, domainName)

	return &dnsmanager.Record{
		ID:         recordID,
		DomainName: domainName,
		RR:         r.Name,
		Type:       dnsmanager.RecordType(r.Type),
		Value:      r.Data,
		TTL:        r.TTL,
		Priority:   r.Priority,
		Weight:     r.Weight,
		Port:       r.Port,
		Status:     dnsmanager.RecordStatusEnabled,
		Extra:      make(map[string]interface{}),
	}
}

// handleHTTPError 处理HTTP错误
func (p *Provider) handleHTTPError(err error, operation string) error {
	return dnsmanager.NewDNSError("godaddy", "NetworkError", err.Error(), err)
}

// handleHTTPErrorResponse 处理HTTP错误响应
func (p *Provider) handleHTTPErrorResponse(resp *http.Response, operation string) error {
	bodyBytes, _ := io.ReadAll(resp.Body)
	errMsg := string(bodyBytes)

	switch resp.StatusCode {
	case 400:
		return dnsmanager.NewDNSErrorWithStatus("godaddy", "InvalidParameter", errMsg, resp.StatusCode, nil)
	case 401, 403:
		return dnsmanager.NewDNSErrorWithStatus("godaddy", "AuthenticationFailed", errMsg, resp.StatusCode, nil)
	case 404:
		return dnsmanager.NewDNSErrorWithStatus("godaddy", "RecordNotFound", errMsg, resp.StatusCode, nil)
	case 409:
		return dnsmanager.NewDNSErrorWithStatus("godaddy", "RecordAlreadyExists", errMsg, resp.StatusCode, nil)
	case 429:
		return dnsmanager.NewDNSErrorWithStatus("godaddy", "RateLimitExceeded", errMsg, resp.StatusCode, nil)
	default:
		return dnsmanager.NewDNSErrorWithStatus("godaddy", "ProviderError", errMsg, resp.StatusCode, nil)
	}
}

// 注册GoDaddy提供商工厂
func init() {
	dnsmanager.RegisterProviderFactory(dnsmanager.ProviderGodaddy, NewProvider)
}
