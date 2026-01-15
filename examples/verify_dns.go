package main

import (
	"context"
	"fmt"
	"net"
	"time"

	"github.com/micro-wq/dnsmanager"
)

// VerifyDNSRecord 验证DNS记录是否生效
func VerifyDNSRecord(domain, recordType, expectedValue string, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	switch recordType {
	case "A":
		return verifyARecord(ctx, domain, expectedValue)
	case "AAAA":
		return verifyAAAARecord(ctx, domain, expectedValue)
	case "CNAME":
		return verifyCNAMERecord(ctx, domain, expectedValue)
	case "TXT":
		return verifyTXTRecord(ctx, domain, expectedValue)
	case "MX":
		return verifyMXRecord(ctx, domain, expectedValue)
	default:
		return fmt.Errorf("unsupported record type: %s", recordType)
	}
}

// verifyARecord 验证A记录
func verifyARecord(ctx context.Context, domain, expectedIP string) error {
	resolver := &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			d := net.Dialer{
				Timeout: 5 * time.Second,
			}
			// 使用Google DNS验证
			return d.DialContext(ctx, network, "8.8.8.8:53")
		},
	}

	ips, err := resolver.LookupIP(ctx, "ip4", domain)
	if err != nil {
		return fmt.Errorf("failed to lookup A record: %v", err)
	}

	for _, ip := range ips {
		if ip.String() == expectedIP {
			fmt.Printf("✓ A记录验证成功: %s -> %s\n", domain, expectedIP)
			return nil
		}
	}

	return fmt.Errorf("A记录未找到期望的IP %s，实际解析: %v", expectedIP, ips)
}

// verifyAAAARecord 验证AAAA记录
func verifyAAAARecord(ctx context.Context, domain, expectedIP string) error {
	resolver := &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			d := net.Dialer{
				Timeout: 5 * time.Second,
			}
			return d.DialContext(ctx, network, "8.8.8.8:53")
		},
	}

	ips, err := resolver.LookupIP(ctx, "ip6", domain)
	if err != nil {
		return fmt.Errorf("failed to lookup AAAA record: %v", err)
	}

	for _, ip := range ips {
		if ip.String() == expectedIP {
			fmt.Printf("✓ AAAA记录验证成功: %s -> %s\n", domain, expectedIP)
			return nil
		}
	}

	return fmt.Errorf("AAAA记录未找到期望的IP %s，实际解析: %v", expectedIP, ips)
}

// verifyCNAMERecord 验证CNAME记录
func verifyCNAMERecord(ctx context.Context, domain, expectedCNAME string) error {
	resolver := &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			d := net.Dialer{
				Timeout: 5 * time.Second,
			}
			return d.DialContext(ctx, network, "8.8.8.8:53")
		},
	}

	cname, err := resolver.LookupCNAME(ctx, domain)
	if err != nil {
		return fmt.Errorf("failed to lookup CNAME record: %v", err)
	}

	// 移除末尾的点
	if len(cname) > 0 && cname[len(cname)-1] == '.' {
		cname = cname[:len(cname)-1]
	}

	if cname == expectedCNAME {
		fmt.Printf("✓ CNAME记录验证成功: %s -> %s\n", domain, expectedCNAME)
		return nil
	}

	return fmt.Errorf("CNAME记录不匹配，期望: %s，实际: %s", expectedCNAME, cname)
}

// verifyTXTRecord 验证TXT记录
func verifyTXTRecord(ctx context.Context, domain, expectedValue string) error {
	resolver := &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			d := net.Dialer{
				Timeout: 5 * time.Second,
			}
			return d.DialContext(ctx, network, "8.8.8.8:53")
		},
	}

	txts, err := resolver.LookupTXT(ctx, domain)
	if err != nil {
		return fmt.Errorf("failed to lookup TXT record: %v", err)
	}

	for _, txt := range txts {
		if txt == expectedValue {
			fmt.Printf("✓ TXT记录验证成功: %s -> %s\n", domain, expectedValue)
			return nil
		}
	}

	return fmt.Errorf("TXT记录未找到期望的值 %s，实际解析: %v", expectedValue, txts)
}

// verifyMXRecord 验证MX记录
func verifyMXRecord(ctx context.Context, domain, expectedMX string) error {
	resolver := &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			d := net.Dialer{
				Timeout: 5 * time.Second,
			}
			return d.DialContext(ctx, network, "8.8.8.8:53")
		},
	}

	mxs, err := resolver.LookupMX(ctx, domain)
	if err != nil {
		return fmt.Errorf("failed to lookup MX record: %v", err)
	}

	for _, mx := range mxs {
		host := mx.Host
		// 移除末尾的点
		if len(host) > 0 && host[len(host)-1] == '.' {
			host = host[:len(host)-1]
		}
		if host == expectedMX {
			fmt.Printf("✓ MX记录验证成功: %s -> %s (优先级: %d)\n", domain, expectedMX, mx.Pref)
			return nil
		}
	}

	return fmt.Errorf("MX记录未找到期望的值 %s，实际解析: %v", expectedMX, mxs)
}

// WaitForDNSPropagation 等待DNS传播
func WaitForDNSPropagation(domain, recordType, expectedValue string, maxWait time.Duration) error {
	fmt.Printf("等待DNS传播: %s (%s)\n", domain, recordType)

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	timeout := time.After(maxWait)
	attempt := 0

	for {
		select {
		case <-timeout:
			return fmt.Errorf("DNS传播超时(%v)，记录仍未生效", maxWait)
		case <-ticker.C:
			attempt++
			fmt.Printf("  尝试 #%d...\n", attempt)

			err := VerifyDNSRecord(domain, recordType, expectedValue, 10*time.Second)
			if err == nil {
				fmt.Printf("✓ DNS记录已生效 (耗时: %d秒)\n", attempt*5)
				return nil
			}

			fmt.Printf("  ✗ 尚未生效: %v\n", err)
		}
	}
}

// 示例：创建记录并验证
func main() {
	fmt.Println("========== DNS验证示例 ==========\n")

	// 示例1: 创建A记录并验证
	example1CreateAndVerifyARecord()

	// 示例2: 创建TXT记录并验证（ACME挑战）
	example2CreateAndVerifyTXTRecord()

	// 示例3: 使用多个DNS服务器验证
	example3VerifyWithMultipleDNS()
}

func example1CreateAndVerifyARecord() {
	fmt.Println("========== 示例1: 创建A记录并验证 ==========")

	// 1. 创建DNS记录
	config := dnsmanager.NewAliyunConfig("your_access_key", "your_access_secret")
	options := dnsmanager.DefaultClientOptions()
	options.AddProvider(config.ProviderConfig)

	client, err := dnsmanager.NewClient(options)
	if err != nil {
		fmt.Printf("创建客户端失败: %v\n", err)
		return
	}
	defer client.Close()

	ctx := context.Background()
	domain := "example.com"
	subdomain := "test"
	ip := "192.168.1.100"

	fmt.Printf("创建DNS记录: %s.%s -> %s\n", subdomain, domain, ip)

	result, err := client.CreateRecord(ctx, &dnsmanager.CreateRecordRequest{
		DomainName: domain,
		RR:         subdomain,
		Type:       dnsmanager.RecordTypeA,
		Value:      ip,
		TTL:        600,
	})
	if err != nil {
		fmt.Printf("创建记录失败: %v\n", err)
		return
	}
	fmt.Printf("✓ 记录创建成功，RecordID: %s\n\n", result.RecordID)

	// 2. 立即验证（可能失败）
	fmt.Println("立即验证DNS记录...")
	fullDomain := fmt.Sprintf("%s.%s", subdomain, domain)
	err = VerifyDNSRecord(fullDomain, "A", ip, 10*time.Second)
	if err != nil {
		fmt.Printf("✗ 立即验证失败（预期）: %v\n\n", err)
	}

	// 3. 等待DNS传播
	fmt.Println("等待DNS传播...")
	err = WaitForDNSPropagation(fullDomain, "A", ip, 5*time.Minute)
	if err != nil {
		fmt.Printf("✗ DNS传播失败: %v\n", err)
		return
	}

	fmt.Println("\n✓ A记录验证完成！\n")
}

func example2CreateAndVerifyTXTRecord() {
	fmt.Println("========== 示例2: ACME挑战验证 ==========")

	config := dnsmanager.NewAliyunConfig("your_access_key", "your_access_secret")
	options := dnsmanager.DefaultClientOptions()
	options.AddProvider(config.ProviderConfig)

	client, err := dnsmanager.NewClient(options)
	if err != nil {
		fmt.Printf("创建客户端失败: %v\n", err)
		return
	}
	defer client.Close()

	ctx := context.Background()
	domain := "example.com"
	token := "acme_challenge_token_12345"

	// 1. 创建ACME挑战记录
	fmt.Printf("创建ACME挑战记录: _acme-challenge.%s\n", domain)

	_, err = client.UpsertRecord(ctx, &dnsmanager.CreateRecordRequest{
		DomainName: domain,
		RR:         "_acme-challenge",
		Type:       dnsmanager.RecordTypeTXT,
		Value:      token,
		TTL:        60, // 短TTL便于快速验证
	})
	if err != nil {
		fmt.Printf("创建记录失败: %v\n", err)
		return
	}
	fmt.Println("✓ ACME挑战记录创建成功\n")

	// 2. 等待DNS传播
	fullDomain := fmt.Sprintf("_acme-challenge.%s", domain)
	err = WaitForDNSPropagation(fullDomain, "TXT", token, 5*time.Minute)
	if err != nil {
		fmt.Printf("✗ DNS传播失败: %v\n", err)
		return
	}

	fmt.Println("\n✓ ACME挑战记录验证完成！\n")
}

func example3VerifyWithMultipleDNS() {
	fmt.Println("========== 示例3: 多DNS服务器验证 ==========")

	domain := "www.example.com"
	expectedIP := "192.168.1.100"

	dnsServers := []struct {
		Name string
		IP   string
	}{
		{"Google DNS", "8.8.8.8"},
		{"Cloudflare DNS", "1.1.1.1"},
		{"OpenDNS", "208.67.222.222"},
		{"本地DNS", ""},
	}

	for _, server := range dnsServers {
		fmt.Printf("使用 %s (%s) 验证...\n", server.Name, server.IP)

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)

		var resolver *net.Resolver
		if server.IP != "" {
			resolver = &net.Resolver{
				PreferGo: true,
				Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
					d := net.Dialer{Timeout: 5 * time.Second}
					return d.DialContext(ctx, network, server.IP+":53")
				},
			}
		} else {
			resolver = net.DefaultResolver
		}

		ips, err := resolver.LookupIP(ctx, "ip4", domain)
		cancel()

		if err != nil {
			fmt.Printf("  ✗ 查询失败: %v\n", err)
			continue
		}

		found := false
		for _, ip := range ips {
			if ip.String() == expectedIP {
				found = true
				break
			}
		}

		if found {
			fmt.Printf("  ✓ 验证成功: %s -> %s\n", domain, expectedIP)
		} else {
			fmt.Printf("  ✗ 验证失败，实际解析: %v\n", ips)
		}
	}

	fmt.Println()
}
