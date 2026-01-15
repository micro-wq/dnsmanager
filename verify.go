package dnsmanager

import (
	"context"
	"fmt"
	"net"
	"strings"
	"time"
)

// DNSVerifier DNS验证器
type DNSVerifier struct {
	dnsServer string        // DNS服务器地址
	timeout   time.Duration // 查询超时时间
	resolver  *net.Resolver // DNS解析器
}

// DNSVerifierOption 验证器选项
type DNSVerifierOption func(*DNSVerifier)

// WithDNSServer 设置DNS服务器
func WithDNSServer(server string) DNSVerifierOption {
	return func(v *DNSVerifier) {
		v.dnsServer = server
	}
}

// WithTimeout 设置超时时间
func WithTimeout(timeout time.Duration) DNSVerifierOption {
	return func(v *DNSVerifier) {
		v.timeout = timeout
	}
}

// NewDNSVerifier 创建DNS验证器
func NewDNSVerifier(opts ...DNSVerifierOption) *DNSVerifier {
	v := &DNSVerifier{
		dnsServer: "8.8.8.8", // 默认使用Google DNS
		timeout:   10 * time.Second,
	}

	for _, opt := range opts {
		opt(v)
	}

	v.resolver = &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			d := net.Dialer{
				Timeout: v.timeout,
			}
			return d.DialContext(ctx, network, v.dnsServer+":53")
		},
	}

	return v
}

// VerifyRecord 验证DNS记录
func (v *DNSVerifier) VerifyRecord(ctx context.Context, domain string, recordType RecordType, expectedValue string) error {
	switch recordType {
	case RecordTypeA:
		return v.verifyARecord(ctx, domain, expectedValue)
	case RecordTypeAAAA:
		return v.verifyAAAARecord(ctx, domain, expectedValue)
	case RecordTypeCNAME:
		return v.verifyCNAMERecord(ctx, domain, expectedValue)
	case RecordTypeTXT:
		return v.verifyTXTRecord(ctx, domain, expectedValue)
	case RecordTypeMX:
		return v.verifyMXRecord(ctx, domain, expectedValue)
	case RecordTypeNS:
		return v.verifyNSRecord(ctx, domain, expectedValue)
	default:
		return fmt.Errorf("%w: unsupported record type %s", ErrUnsupportedOperation, recordType)
	}
}

// verifyARecord 验证A记录
func (v *DNSVerifier) verifyARecord(ctx context.Context, domain, expectedIP string) error {
	ips, err := v.resolver.LookupIP(ctx, "ip4", domain)
	if err != nil {
		return fmt.Errorf("failed to lookup A record: %w", err)
	}

	for _, ip := range ips {
		if ip.String() == expectedIP {
			return nil
		}
	}

	return fmt.Errorf("A record not found, expected: %s, got: %v", expectedIP, ips)
}

// verifyAAAARecord 验证AAAA记录
func (v *DNSVerifier) verifyAAAARecord(ctx context.Context, domain, expectedIP string) error {
	ips, err := v.resolver.LookupIP(ctx, "ip6", domain)
	if err != nil {
		return fmt.Errorf("failed to lookup AAAA record: %w", err)
	}

	for _, ip := range ips {
		if ip.String() == expectedIP {
			return nil
		}
	}

	return fmt.Errorf("AAAA record not found, expected: %s, got: %v", expectedIP, ips)
}

// verifyCNAMERecord 验证CNAME记录
func (v *DNSVerifier) verifyCNAMERecord(ctx context.Context, domain, expectedCNAME string) error {
	cname, err := v.resolver.LookupCNAME(ctx, domain)
	if err != nil {
		return fmt.Errorf("failed to lookup CNAME record: %w", err)
	}

	// 移除末尾的点
	cname = strings.TrimSuffix(cname, ".")
	expectedCNAME = strings.TrimSuffix(expectedCNAME, ".")

	if cname == expectedCNAME {
		return nil
	}

	return fmt.Errorf("CNAME record mismatch, expected: %s, got: %s", expectedCNAME, cname)
}

// verifyTXTRecord 验证TXT记录
func (v *DNSVerifier) verifyTXTRecord(ctx context.Context, domain, expectedValue string) error {
	txts, err := v.resolver.LookupTXT(ctx, domain)
	if err != nil {
		return fmt.Errorf("failed to lookup TXT record: %w", err)
	}

	for _, txt := range txts {
		if txt == expectedValue {
			return nil
		}
	}

	return fmt.Errorf("TXT record not found, expected: %s, got: %v", expectedValue, txts)
}

// verifyMXRecord 验证MX记录
func (v *DNSVerifier) verifyMXRecord(ctx context.Context, domain, expectedMX string) error {
	mxs, err := v.resolver.LookupMX(ctx, domain)
	if err != nil {
		return fmt.Errorf("failed to lookup MX record: %w", err)
	}

	expectedMX = strings.TrimSuffix(expectedMX, ".")

	for _, mx := range mxs {
		host := strings.TrimSuffix(mx.Host, ".")
		if host == expectedMX {
			return nil
		}
	}

	return fmt.Errorf("MX record not found, expected: %s, got: %v", expectedMX, mxs)
}

// verifyNSRecord 验证NS记录
func (v *DNSVerifier) verifyNSRecord(ctx context.Context, domain, expectedNS string) error {
	nss, err := v.resolver.LookupNS(ctx, domain)
	if err != nil {
		return fmt.Errorf("failed to lookup NS record: %w", err)
	}

	expectedNS = strings.TrimSuffix(expectedNS, ".")

	for _, ns := range nss {
		host := strings.TrimSuffix(ns.Host, ".")
		if host == expectedNS {
			return nil
		}
	}

	return fmt.Errorf("NS record not found, expected: %s, got: %v", expectedNS, nss)
}

// WaitForPropagation 等待DNS传播
func (v *DNSVerifier) WaitForPropagation(ctx context.Context, domain string, recordType RecordType, expectedValue string, maxWait time.Duration) error {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	deadline := time.Now().Add(maxWait)

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if time.Now().After(deadline) {
				return fmt.Errorf("DNS propagation timeout after %v", maxWait)
			}

			verifyCtx, cancel := context.WithTimeout(ctx, v.timeout)
			err := v.VerifyRecord(verifyCtx, domain, recordType, expectedValue)
			cancel()

			if err == nil {
				return nil
			}
		}
	}
}

// VerifyRecordWithRetry 带重试的验证DNS记录
func (v *DNSVerifier) VerifyRecordWithRetry(ctx context.Context, domain string, recordType RecordType, expectedValue string, maxRetries int, retryInterval time.Duration) error {
	var lastErr error

	for i := 0; i < maxRetries; i++ {
		verifyCtx, cancel := context.WithTimeout(ctx, v.timeout)
		err := v.VerifyRecord(verifyCtx, domain, recordType, expectedValue)
		cancel()

		if err == nil {
			return nil
		}

		lastErr = err

		if i < maxRetries-1 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(retryInterval):
				// 继续重试
			}
		}
	}

	return fmt.Errorf("verification failed after %d retries: %w", maxRetries, lastErr)
}

// VerificationResult 验证结果
type VerificationResult struct {
	DNSServer string        // DNS服务器
	Success   bool          // 是否成功
	Error     error         // 错误信息
	Duration  time.Duration // 验证耗时
	Values    []string      // 实际解析的值
}

// VerifyWithMultipleDNS 使用多个DNS服务器验证
func VerifyWithMultipleDNS(ctx context.Context, domain string, recordType RecordType, expectedValue string, dnsServers []string) map[string]*VerificationResult {
	results := make(map[string]*VerificationResult)

	for _, server := range dnsServers {
		result := &VerificationResult{
			DNSServer: server,
		}

		start := time.Now()
		verifier := NewDNSVerifier(WithDNSServer(server), WithTimeout(5*time.Second))
		
		verifyCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		err := verifier.VerifyRecord(verifyCtx, domain, recordType, expectedValue)
		cancel()

		result.Duration = time.Since(start)
		result.Success = (err == nil)
		result.Error = err

		// 获取实际解析的值
		result.Values = getActualValues(verifyCtx, verifier, domain, recordType)

		results[server] = result
	}

	return results
}

// getActualValues 获取实际解析的值
func getActualValues(ctx context.Context, verifier *DNSVerifier, domain string, recordType RecordType) []string {
	var values []string

	switch recordType {
	case RecordTypeA:
		if ips, err := verifier.resolver.LookupIP(ctx, "ip4", domain); err == nil {
			for _, ip := range ips {
				values = append(values, ip.String())
			}
		}
	case RecordTypeAAAA:
		if ips, err := verifier.resolver.LookupIP(ctx, "ip6", domain); err == nil {
			for _, ip := range ips {
				values = append(values, ip.String())
			}
		}
	case RecordTypeCNAME:
		if cname, err := verifier.resolver.LookupCNAME(ctx, domain); err == nil {
			values = append(values, strings.TrimSuffix(cname, "."))
		}
	case RecordTypeTXT:
		if txts, err := verifier.resolver.LookupTXT(ctx, domain); err == nil {
			values = txts
		}
	case RecordTypeMX:
		if mxs, err := verifier.resolver.LookupMX(ctx, domain); err == nil {
			for _, mx := range mxs {
				values = append(values, strings.TrimSuffix(mx.Host, "."))
			}
		}
	case RecordTypeNS:
		if nss, err := verifier.resolver.LookupNS(ctx, domain); err == nil {
			for _, ns := range nss {
				values = append(values, strings.TrimSuffix(ns.Host, "."))
			}
		}
	}

	return values
}

// CommonDNSServers 常用的公共DNS服务器
var CommonDNSServers = []string{
	"8.8.8.8",         // Google DNS
	"8.8.4.4",         // Google DNS备用
	"1.1.1.1",         // Cloudflare DNS
	"1.0.0.1",         // Cloudflare DNS备用
	"208.67.222.222",  // OpenDNS
	"208.67.220.220",  // OpenDNS备用
	"114.114.114.114", // 114 DNS（中国）
	"223.5.5.5",       // 阿里DNS（中国）
}

// QuickVerify 快速验证（使用Google DNS）
func QuickVerify(ctx context.Context, domain string, recordType RecordType, expectedValue string) error {
	verifier := NewDNSVerifier()
	return verifier.VerifyRecord(ctx, domain, recordType, expectedValue)
}

// QuickWaitForPropagation 快速等待DNS传播（使用Google DNS，最多等待5分钟）
func QuickWaitForPropagation(ctx context.Context, domain string, recordType RecordType, expectedValue string) error {
	verifier := NewDNSVerifier()
	return verifier.WaitForPropagation(ctx, domain, recordType, expectedValue, 5*time.Minute)
}

// VerifyRecordCreation 验证记录创建后是否生效
func (c *Client) VerifyRecordCreation(ctx context.Context, domain, rr string, recordType RecordType, expectedValue string, maxWait time.Duration) error {
	fullDomain := domain
	if rr != "" && rr != "@" {
		fullDomain = fmt.Sprintf("%s.%s", rr, domain)
	}

	verifier := NewDNSVerifier()
	return verifier.WaitForPropagation(ctx, fullDomain, recordType, expectedValue, maxWait)
}

// VerifyRecordCreationWithMultipleDNS 使用多个DNS服务器验证记录创建
func (c *Client) VerifyRecordCreationWithMultipleDNS(ctx context.Context, domain, rr string, recordType RecordType, expectedValue string) map[string]*VerificationResult {
	fullDomain := domain
	if rr != "" && rr != "@" {
		fullDomain = fmt.Sprintf("%s.%s", rr, domain)
	}

	return VerifyWithMultipleDNS(ctx, fullDomain, recordType, expectedValue, CommonDNSServers)
}
