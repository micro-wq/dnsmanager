package godaddy

// GoDaddyRecord GoDaddy DNS记录
type GoDaddyRecord struct {
	Type     string `json:"type"`
	Name     string `json:"name"`
	Data     string `json:"data"`
	TTL      int    `json:"ttl"`
	Priority int    `json:"priority,omitempty"`
	Weight   int    `json:"weight,omitempty"`
	Port     int    `json:"port,omitempty"`
}

// GoDaddyErrorResponse GoDaddy错误响应
type GoDaddyErrorResponse struct {
	Code    string                 `json:"code"`
	Message string                 `json:"message"`
	Fields  []GoDaddyErrorField    `json:"fields,omitempty"`
	Details map[string]interface{} `json:"details,omitempty"`
}

// GoDaddyErrorField 错误字段
type GoDaddyErrorField struct {
	Code        string `json:"code"`
	Message     string `json:"message"`
	Path        string `json:"path"`
	PathRelated string `json:"pathRelated,omitempty"`
}
