package dnsmanager

import (
	"errors"
	"fmt"
)

// 预定义错误
var (
	// ErrRecordNotFound 记录不存在
	ErrRecordNotFound = errors.New("dns record not found")

	// ErrRecordAlreadyExists 记录已存在
	ErrRecordAlreadyExists = errors.New("dns record already exists")

	// ErrDomainNotFound 域名不存在
	ErrDomainNotFound = errors.New("domain not found")

	// ErrInvalidParameter 无效参数
	ErrInvalidParameter = errors.New("invalid parameter")

	// ErrUnsupportedOperation 不支持的操作
	ErrUnsupportedOperation = errors.New("unsupported operation")

	// ErrAuthenticationFailed 认证失败
	ErrAuthenticationFailed = errors.New("authentication failed")

	// ErrRateLimitExceeded 超出速率限制
	ErrRateLimitExceeded = errors.New("rate limit exceeded")

	// ErrTimeout 操作超时
	ErrTimeout = errors.New("operation timeout")

	// ErrNetworkError 网络错误
	ErrNetworkError = errors.New("network error")

	// ErrProviderError 提供商API错误
	ErrProviderError = errors.New("provider api error")
)

// DNSError DNS管理错误
type DNSError struct {
	Code       string // 错误代码
	Message    string // 错误消息
	Provider   string // 提供商
	RequestID  string // 请求ID
	StatusCode int    // HTTP状态码
	Cause      error  // 原始错误
}

// Error 实现error接口
func (e *DNSError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("[%s] %s: %s (RequestID: %s, StatusCode: %d, Cause: %v)",
			e.Provider, e.Code, e.Message, e.RequestID, e.StatusCode, e.Cause)
	}
	return fmt.Sprintf("[%s] %s: %s (RequestID: %s, StatusCode: %d)",
		e.Provider, e.Code, e.Message, e.RequestID, e.StatusCode)
}

// Unwrap 实现errors.Unwrap接口
func (e *DNSError) Unwrap() error {
	return e.Cause
}

// Is 实现errors.Is接口
func (e *DNSError) Is(target error) bool {
	if target == nil {
		return false
	}

	// 检查常见错误类型
	switch target {
	case ErrRecordNotFound:
		return e.Code == "RecordNotFound" || e.StatusCode == 404
	case ErrRecordAlreadyExists:
		return e.Code == "RecordAlreadyExists" || e.Code == "DuplicateRecord"
	case ErrAuthenticationFailed:
		return e.Code == "AuthenticationFailed" || e.StatusCode == 401 || e.StatusCode == 403
	case ErrRateLimitExceeded:
		return e.Code == "RateLimitExceeded" || e.StatusCode == 429
	case ErrTimeout:
		return e.Code == "Timeout" || e.Code == "RequestTimeout"
	case ErrProviderError:
		return true
	}

	// 检查是否为相同类型的DNSError
	if err, ok := target.(*DNSError); ok {
		return e.Code == err.Code && e.Provider == err.Provider
	}

	return false
}

// NewDNSError 创建DNS错误
func NewDNSError(provider, code, message string, cause error) *DNSError {
	return &DNSError{
		Code:     code,
		Message:  message,
		Provider: provider,
		Cause:    cause,
	}
}

// NewDNSErrorWithStatus 创建带状态码的DNS错误
func NewDNSErrorWithStatus(provider, code, message string, statusCode int, cause error) *DNSError {
	return &DNSError{
		Code:       code,
		Message:    message,
		Provider:   provider,
		StatusCode: statusCode,
		Cause:      cause,
	}
}

// NewDNSErrorWithRequestID 创建带请求ID的DNS错误
func NewDNSErrorWithRequestID(provider, code, message, requestID string, cause error) *DNSError {
	return &DNSError{
		Code:      code,
		Message:   message,
		Provider:  provider,
		RequestID: requestID,
		Cause:     cause,
	}
}

// IsRecordNotFoundError 判断是否为记录不存在错误
func IsRecordNotFoundError(err error) bool {
	return errors.Is(err, ErrRecordNotFound)
}

// IsRecordAlreadyExistsError 判断是否为记录已存在错误
func IsRecordAlreadyExistsError(err error) bool {
	return errors.Is(err, ErrRecordAlreadyExists)
}

// IsAuthenticationError 判断是否为认证错误
func IsAuthenticationError(err error) bool {
	return errors.Is(err, ErrAuthenticationFailed)
}

// IsRateLimitError 判断是否为速率限制错误
func IsRateLimitError(err error) bool {
	return errors.Is(err, ErrRateLimitExceeded)
}

// IsTimeoutError 判断是否为超时错误
func IsTimeoutError(err error) bool {
	return errors.Is(err, ErrTimeout)
}
