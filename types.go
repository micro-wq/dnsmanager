package dnsmanager

import "time"

// ProviderType DNS提供商类型
type ProviderType string

const (
	ProviderAliyun  ProviderType = "aliyun"
	ProviderGodaddy ProviderType = "godaddy"
	ProviderAkamai  ProviderType = "akamai"
	ProviderTencent ProviderType = "tencent"
)

// RecordType DNS记录类型
type RecordType string

const (
	RecordTypeA     RecordType = "A"
	RecordTypeAAAA  RecordType = "AAAA"
	RecordTypeCNAME RecordType = "CNAME"
	RecordTypeMX    RecordType = "MX"
	RecordTypeTXT   RecordType = "TXT"
	RecordTypeNS    RecordType = "NS"
	RecordTypeSRV   RecordType = "SRV"
	RecordTypeCAA   RecordType = "CAA"
	RecordTypePTR   RecordType = "PTR"
)

// RecordStatus DNS记录状态
type RecordStatus string

const (
	RecordStatusEnabled  RecordStatus = "ENABLE"
	RecordStatusDisabled RecordStatus = "DISABLE"
)

// Record DNS记录的通用表示
type Record struct {
	// 记录ID（各厂商的唯一标识）
	ID string `json:"id"`

	// 域名（完整域名，如 example.com）
	DomainName string `json:"domain_name"`

	// 主机记录（如 www, @, *, _acme-challenge）
	RR string `json:"rr"`

	// 记录类型
	Type RecordType `json:"type"`

	// 记录值（单个值）
	Value string `json:"value"`

	// 记录值列表（多个值，某些记录类型支持）
	Values []string `json:"values,omitempty"`

	// TTL（生存时间，单位：秒）
	TTL int `json:"ttl"`

	// 优先级（MX和SRV记录使用）
	Priority int `json:"priority,omitempty"`

	// 权重（SRV记录使用）
	Weight int `json:"weight,omitempty"`

	// 端口（SRV记录使用）
	Port int `json:"port,omitempty"`

	// 解析线路（阿里云支持，如 default, telecom, unicom等）
	Line string `json:"line,omitempty"`

	// 记录状态
	Status RecordStatus `json:"status"`

	// 备注
	Remark string `json:"remark,omitempty"`

	// 创建时间
	CreateTime *time.Time `json:"create_time,omitempty"`

	// 更新时间
	UpdateTime *time.Time `json:"update_time,omitempty"`

	// 扩展字段（各厂商特有字段）
	Extra map[string]interface{} `json:"extra,omitempty"`
}

// RecordSet 记录集合（支持批量操作）
type RecordSet struct {
	Records []*Record `json:"records"`
	Total   int       `json:"total"`
}

// CreateRecordRequest 创建记录请求
type CreateRecordRequest struct {
	DomainName string     `json:"domain_name" validate:"required"`
	RR         string     `json:"rr" validate:"required"`
	Type       RecordType `json:"type" validate:"required"`
	Value      string     `json:"value"`
	Values     []string   `json:"values,omitempty"`
	TTL        int        `json:"ttl,omitempty"`
	Priority   int        `json:"priority,omitempty"`
	Weight     int        `json:"weight,omitempty"`
	Port       int        `json:"port,omitempty"`
	Line       string     `json:"line,omitempty"`
	Remark     string     `json:"remark,omitempty"`
}

// UpdateRecordRequest 更新记录请求
type UpdateRecordRequest struct {
	RecordID   string     `json:"record_id" validate:"required"`
	DomainName string     `json:"domain_name" validate:"required"`
	RR         string     `json:"rr,omitempty"`
	Type       RecordType `json:"type,omitempty"`
	Value      string     `json:"value,omitempty"`
	Values     []string   `json:"values,omitempty"`
	TTL        int        `json:"ttl,omitempty"`
	Priority   int        `json:"priority,omitempty"`
	Weight     int        `json:"weight,omitempty"`
	Port       int        `json:"port,omitempty"`
	Line       string     `json:"line,omitempty"`
	Remark     string     `json:"remark,omitempty"`
}

// DeleteRecordRequest 删除记录请求
type DeleteRecordRequest struct {
	RecordID   string `json:"record_id" validate:"required"`
	DomainName string `json:"domain_name" validate:"required"`
}

// GetRecordRequest 获取单条记录请求
type GetRecordRequest struct {
	RecordID   string `json:"record_id" validate:"required"`
	DomainName string `json:"domain_name" validate:"required"`
}

// ListRecordsRequest 列出记录请求
type ListRecordsRequest struct {
	DomainName string     `json:"domain_name" validate:"required"`
	RR         string     `json:"rr,omitempty"`
	Type       RecordType `json:"type,omitempty"`
	Value      string     `json:"value,omitempty"`
	PageNumber int        `json:"page_number,omitempty"`
	PageSize   int        `json:"page_size,omitempty"`
}

// OperationResult 操作结果
type OperationResult struct {
	Success   bool   `json:"success"`
	RecordID  string `json:"record_id,omitempty"`
	Message   string `json:"message,omitempty"`
	RequestID string `json:"request_id,omitempty"`
}

// Domain 域名信息
type Domain struct {
	DomainName    string     `json:"domain_name"`
	RecordCount   int        `json:"record_count"`
	CreateTime    *time.Time `json:"create_time,omitempty"`
	ExpireTime    *time.Time `json:"expire_time,omitempty"`
	Status        string     `json:"status,omitempty"`
	AutoRenewal   bool       `json:"auto_renewal,omitempty"`
	NameServers   []string   `json:"name_servers,omitempty"`
	DnsSec        bool       `json:"dnssec,omitempty"`
	DomainPrivacy bool       `json:"domain_privacy,omitempty"`
}

// ListDomainsRequest 列出域名请求
type ListDomainsRequest struct {
	SearchKeyword string `json:"search_keyword,omitempty"`
	PageNumber    int    `json:"page_number,omitempty"`
	PageSize      int    `json:"page_size,omitempty"`
}

// DomainSet 域名集合
type DomainSet struct {
	Domains []*Domain `json:"domains"`
	Total   int       `json:"total"`
}
