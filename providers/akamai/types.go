package akamai

import (
	"fmt"

	dnsv2 "github.com/akamai/AkamaiOPEN-edgegrid-golang/configdns-v2"
)

// AkamaiRecordSet Akamai记录集响应
type AkamaiRecordSet struct {
	Name       string   `json:"name"`
	Type       string   `json:"type"`
	TTL        int      `json:"ttl"`
	Rdata      []string `json:"rdata"`
	RecordType string   `json:"record_type,omitempty"`
}

// AkamaiZone Akamai区域信息
type AkamaiZone struct {
	Zone                string `json:"zone"`
	Type                string `json:"type"`
	Comment             string `json:"comment,omitempty"`
	SignAndServe        bool   `json:"sign_and_serve"`
	SignAndServeAlgorithm string `json:"sign_and_serve_algorithm,omitempty"`
}

// AkamaiZoneListResponse Akamai区域列表响应
type AkamaiZoneListResponse struct {
	Zones []AkamaiZone `json:"zones"`
}

// FromAkamaiRecord 将Akamai SDK的RecordBody转换为内部类型
func FromAkamaiRecord(r *dnsv2.RecordBody) *AkamaiRecordSet {
	if r == nil {
		return nil
	}

	return &AkamaiRecordSet{
		Name:       r.Name,
		Type:       r.RecordType,
		TTL:        r.TTL,
		Rdata:      r.Target,
		RecordType: r.RecordType,
	}
}

// ToAkamaiRecord 将内部类型转换为Akamai SDK的RecordBody
func ToAkamaiRecord(r *AkamaiRecordSet) *dnsv2.RecordBody {
	if r == nil {
		return nil
	}

	return &dnsv2.RecordBody{
		Name:       r.Name,
		RecordType: r.Type,
		TTL:        r.TTL,
		Target:     r.Rdata,
	}
}

// AkamaiError Akamai特定错误
type AkamaiError struct {
	StatusCode int    `json:"status_code"`
	Message    string `json:"message"`
	Detail     string `json:"detail,omitempty"`
}

func (e *AkamaiError) Error() string {
	if e.Detail != "" {
		return fmt.Sprintf("akamai error (status: %d): %s - %s", e.StatusCode, e.Message, e.Detail)
	}
	return fmt.Sprintf("akamai error (status: %d): %s", e.StatusCode, e.Message)
}

// IsNotFoundError 判断是否为记录不存在错误
func IsNotFoundError(err error) bool {
	if err == nil {
		return false
	}
	
	if dnsv2.IsConfigDNSError(err) {
		if dnsErr, ok := err.(dnsv2.ConfigDNSError); ok {
			return dnsErr.NotFound()
		}
	}
	
	return false
}
