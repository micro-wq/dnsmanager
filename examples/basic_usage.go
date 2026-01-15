package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/micro-wq/dnsmanager"
)

func ExampleBasicUsage() {
	// 示例1: 基本使用 - 阿里云
	basicUsageAliyun()

	// 示例2: 基本使用 - GoDaddy
	basicUsageGodaddy()

	// 示例3: 基本使用 - Akamai
	basicUsageAkamai()

	// 示例4: 多提供商使用
	multiProviderUsage()

	// 示例5: 错误处理
	errorHandling()

	// 示例6: ACME证书挑战
	acmeChallenge()
}

// 基本使用 - 阿里云
func basicUsageAliyun() {
	fmt.Println("========== 示例1: 阿里云基本使用 ==========")

	// 创建阿里云配置
	config := dnsmanager.NewAliyunConfig("your_access_key_id", "your_access_key_secret")

	// 创建客户端选项
	options := dnsmanager.DefaultClientOptions()
	options.DefaultProvider = dnsmanager.ProviderAliyun
	options.AddProvider(config.ProviderConfig)

	// 创建客户端
	client, err := dnsmanager.NewClient(options)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}
	defer client.Close()

	ctx := context.Background()

	// 创建A记录
	fmt.Println("创建A记录...")
	createResult, err := client.CreateRecord(ctx, &dnsmanager.CreateRecordRequest{
		DomainName: "example.com",
		RR:         "www",
		Type:       dnsmanager.RecordTypeA,
		Value:      "192.168.1.1",
		TTL:        600,
		Line:       "default",
		Remark:     "测试记录",
	})
	if err != nil {
		log.Printf("Failed to create record: %v", err)
		return
	}
	fmt.Printf("✓ 记录创建成功，RecordID: %s\n", createResult.RecordID)

	// 获取记录
	fmt.Println("\n获取记录...")
	record, err := client.GetRecord(ctx, &dnsmanager.GetRecordRequest{
		RecordID:   createResult.RecordID,
		DomainName: "example.com",
	})
	if err != nil {
		log.Printf("Failed to get record: %v", err)
		return
	}
	fmt.Printf("✓ 记录详情: %s.%s -> %s (TTL: %d)\n",
		record.RR, record.DomainName, record.Value, record.TTL)

	// 更新记录
	fmt.Println("\n更新记录...")
	_, err = client.UpdateRecord(ctx, &dnsmanager.UpdateRecordRequest{
		RecordID:   createResult.RecordID,
		DomainName: "example.com",
		RR:         "www",
		Type:       dnsmanager.RecordTypeA,
		Value:      "192.168.1.2",
		TTL:        300,
	})
	if err != nil {
		log.Printf("Failed to update record: %v", err)
		return
	}
	fmt.Printf("✓ 记录更新成功\n")

	// 列出记录
	fmt.Println("\n列出所有A记录...")
	records, err := client.ListRecords(ctx, &dnsmanager.ListRecordsRequest{
		DomainName: "example.com",
		Type:       dnsmanager.RecordTypeA,
		PageSize:   10,
	})
	if err != nil {
		log.Printf("Failed to list records: %v", err)
		return
	}
	fmt.Printf("✓ 找到 %d 条记录:\n", records.Total)
	for i, r := range records.Records {
		fmt.Printf("  %d. %s.%s -> %s\n", i+1, r.RR, r.DomainName, r.Value)
	}

	// 删除记录
	fmt.Println("\n删除记录...")
	_, err = client.DeleteRecord(ctx, &dnsmanager.DeleteRecordRequest{
		RecordID:   createResult.RecordID,
		DomainName: "example.com",
	})
	if err != nil {
		log.Printf("Failed to delete record: %v", err)
		return
	}
	fmt.Printf("✓ 记录删除成功\n")

	fmt.Println()
}

// 基本使用 - GoDaddy
func basicUsageGodaddy() {
	fmt.Println("========== 示例2: GoDaddy基本使用 ==========")

	// 创建GoDaddy配置
	config := dnsmanager.NewGodaddyConfig("your_api_key", "your_api_secret")

	// 创建客户端
	options := dnsmanager.DefaultClientOptions()
	options.DefaultProvider = dnsmanager.ProviderGodaddy
	options.AddProvider(config.ProviderConfig)

	client, err := dnsmanager.NewClient(options)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}
	defer client.Close()

	ctx := context.Background()

	// 使用Upsert方法（创建或更新）
	fmt.Println("创建或更新记录...")
	_, err = client.UpsertRecord(ctx, &dnsmanager.CreateRecordRequest{
		DomainName: "example.net",
		RR:         "www",
		Type:       dnsmanager.RecordTypeA,
		Value:      "192.168.2.1",
		TTL:        3600,
	})
	if err != nil {
		log.Printf("Failed to upsert record: %v", err)
		return
	}
	fmt.Printf("✓ 记录已保存\n")

	fmt.Println()
}

// 基本使用 - Akamai
func basicUsageAkamai() {
	fmt.Println("========== 示例3: Akamai基本使用 ==========")

	// 创建Akamai配置
	// 需要先配置 .edgerc 文件
	config := dnsmanager.NewAkamaiConfig("/path/to/.edgerc")
	// 如果使用非默认section
	// config.Section = "production"
	// config.ProviderConfig.Extra["section"] = "production"

	// 创建客户端
	options := dnsmanager.DefaultClientOptions()
	options.DefaultProvider = dnsmanager.ProviderAkamai
	options.AddProvider(config.ProviderConfig)

	client, err := dnsmanager.NewClient(options)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}
	defer client.Close()

	ctx := context.Background()

	// 创建A记录
	fmt.Println("创建A记录...")
	_, err = client.CreateRecord(ctx, &dnsmanager.CreateRecordRequest{
		DomainName: "example.org",
		RR:         "www",
		Type:       dnsmanager.RecordTypeA,
		Value:      "192.168.3.1",
		TTL:        600,
	})
	if err != nil {
		log.Printf("Failed to create record: %v", err)
		return
	}
	fmt.Printf("✓ 记录创建成功\n")

	// 获取记录
	fmt.Println("\n获取记录...")
	record, err := client.GetRecord(ctx, &dnsmanager.GetRecordRequest{
		DomainName: "example.org",
	})
	if err != nil {
		log.Printf("Failed to get record: %v", err)
		return
	}
	fmt.Printf("✓ 记录详情: %s.%s -> %s (TTL: %d)\n",
		record.RR, record.DomainName, record.Value, record.TTL)

	// 更新记录 (Akamai只能更新TTL和值，不能更新名称和类型)
	fmt.Println("\n更新记录...")
	_, err = client.UpdateRecord(ctx, &dnsmanager.UpdateRecordRequest{
		DomainName: "example.org",
		RR:         "www",
		Type:       dnsmanager.RecordTypeA,
		Value:      "192.168.3.2",
		TTL:        300,
	})
	if err != nil {
		log.Printf("Failed to update record: %v", err)
		return
	}
	fmt.Printf("✓ 记录更新成功\n")

	// 列出记录
	fmt.Println("\n列出所有A记录...")
	records, err := client.ListRecords(ctx, &dnsmanager.ListRecordsRequest{
		DomainName: "example.org",
		Type:       dnsmanager.RecordTypeA,
	})
	if err != nil {
		log.Printf("Failed to list records: %v", err)
		return
	}
	fmt.Printf("✓ 找到 %d 条记录:\n", len(records.Records))
	for i, r := range records.Records {
		fmt.Printf("  %d. %s.%s -> %s\n", i+1, r.RR, r.DomainName, r.Value)
	}

	// 删除记录
	fmt.Println("\n删除记录...")
	_, err = client.DeleteRecord(ctx, &dnsmanager.DeleteRecordRequest{
		DomainName: "example.org",
	})
	if err != nil {
		log.Printf("Failed to delete record: %v", err)
		return
	}
	fmt.Printf("✓ 记录删除成功\n")

	fmt.Println("\n注意事项:")
	fmt.Println("  - Akamai不支持修改记录名称和类型")
	fmt.Println("  - 所有写操作会自动锁定zone")
	fmt.Println("  - 列出记录时默认只获取常见类型")

	fmt.Println()
}

// 多提供商使用
func multiProviderUsage() {
	fmt.Println("========== 示例4: 多提供商使用 ==========")

	fmt.Println("========== 示例3: 多提供商使用 ==========")

	// 创建客户端选项
	options := dnsmanager.DefaultClientOptions()
	options.DefaultProvider = dnsmanager.ProviderAliyun

	// 添加阿里云
	aliyunConfig := dnsmanager.NewAliyunConfig("aliyun_key", "aliyun_secret")
	options.AddProvider(aliyunConfig.ProviderConfig)

	// 添加GoDaddy
	godaddyConfig := dnsmanager.NewGodaddyConfig("godaddy_key", "godaddy_secret")
	options.AddProvider(godaddyConfig.ProviderConfig)

	// 添加Akamai
	akamaiConfig := dnsmanager.NewAkamaiConfig("/path/to/.edgerc")
	options.AddProvider(akamaiConfig.ProviderConfig)

	// 创建客户端
	client, err := dnsmanager.NewClient(options)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}
	defer client.Close()

	ctx := context.Background()

	// 在阿里云上创建记录
	fmt.Println("在阿里云上创建记录...")
	_, err = client.CreateRecordWith(ctx, dnsmanager.ProviderAliyun, &dnsmanager.CreateRecordRequest{
		DomainName: "example.com",
		RR:         "api",
		Type:       dnsmanager.RecordTypeA,
		Value:      "192.168.1.100",
		TTL:        600,
	})
	if err != nil {
		log.Printf("阿里云创建失败: %v", err)
	} else {
		fmt.Println("✓ 阿里云记录创建成功")
	}

	// 在GoDaddy上创建记录
	fmt.Println("在GoDaddy上创建记录...")
	_, err = client.CreateRecordWith(ctx, dnsmanager.ProviderGodaddy, &dnsmanager.CreateRecordRequest{
		DomainName: "example.net",
		RR:         "api",
		Type:       dnsmanager.RecordTypeA,
		Value:      "192.168.2.100",
		TTL:        3600,
	})
	if err != nil {
		log.Printf("GoDaddy创建失败: %v", err)
	} else {
		fmt.Println("✓ GoDaddy记录创建成功")
	}

	// 在Akamai上创建记录
	fmt.Println("在Akamai上创建记录...")
	_, err = client.CreateRecordWith(ctx, dnsmanager.ProviderAkamai, &dnsmanager.CreateRecordRequest{
		DomainName: "example.org",
		RR:         "api",
		Type:       dnsmanager.RecordTypeA,
		Value:      "192.168.3.100",
		TTL:        600,
	})
	if err != nil {
		log.Printf("Akamai创建失败: %v", err)
	} else {
		fmt.Println("✓ Akamai记录创建成功")
	}

	// 列出所有提供商
	fmt.Println("\n已配置的提供商:")
	for _, providerType := range client.ListProviders() {
		fmt.Printf("  - %s\n", providerType)
	}

	// 健康检查所有提供商
	fmt.Println("\n健康检查:")
	results := client.HealthCheckAll(ctx)
	for providerType, err := range results {
		if err != nil {
			fmt.Printf("  ✗ %s: unhealthy - %v\n", providerType, err)
		} else {
			fmt.Printf("  ✓ %s: healthy\n", providerType)
		}
	}

	fmt.Println()
}

// 错误处理示例
func errorHandling() {
	fmt.Println("========== 示例5: 错误处理 ==========")

	config := dnsmanager.NewAliyunConfig("invalid_key", "invalid_secret")
	options := dnsmanager.DefaultClientOptions()
	options.AddProvider(config.ProviderConfig)

	client, _ := dnsmanager.NewClient(options)
	ctx := context.Background()

	// 尝试创建记录（会失败）
	fmt.Println("尝试使用无效凭据创建记录...")
	_, err := client.CreateRecord(ctx, &dnsmanager.CreateRecordRequest{
		DomainName: "example.com",
		RR:         "test",
		Type:       dnsmanager.RecordTypeA,
		Value:      "192.168.1.1",
	})

	if err != nil {
		fmt.Println("✓ 预期的错误发生:")

		// 判断错误类型
		if dnsmanager.IsAuthenticationError(err) {
			fmt.Println("  - 错误类型: 认证失败")
		}

		if dnsmanager.IsRecordNotFoundError(err) {
			fmt.Println("  - 错误类型: 记录不存在")
		}

		if dnsmanager.IsRecordAlreadyExistsError(err) {
			fmt.Println("  - 错误类型: 记录已存在")
		}

		if dnsmanager.IsRateLimitError(err) {
			fmt.Println("  - 错误类型: 速率限制")
		}

		// 获取详细错误信息
		if dnsErr, ok := err.(*dnsmanager.DNSError); ok {
			fmt.Printf("  - 提供商: %s\n", dnsErr.Provider)
			fmt.Printf("  - 错误代码: %s\n", dnsErr.Code)
			fmt.Printf("  - 错误消息: %s\n", dnsErr.Message)
			fmt.Printf("  - 请求ID: %s\n", dnsErr.RequestID)
			fmt.Printf("  - HTTP状态码: %d\n", dnsErr.StatusCode)
		}
	}

	fmt.Println()
}

// ACME证书挑战示例
func acmeChallenge() {
	fmt.Println("========== 示例6: ACME证书挑战 ==========")

	config := dnsmanager.NewAliyunConfig("your_access_key", "your_access_secret")
	options := dnsmanager.DefaultClientOptions()
	options.AddProvider(config.ProviderConfig)

	client, err := dnsmanager.NewClient(options)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}
	defer client.Close()

	ctx := context.Background()
	domain := "example.com"
	challengeToken := "your_acme_challenge_token"

	// 步骤1: 添加ACME挑战记录
	fmt.Println("添加ACME挑战记录...")
	_, err = client.UpsertRecord(ctx, &dnsmanager.CreateRecordRequest{
		DomainName: domain,
		RR:         "_acme-challenge",
		Type:       dnsmanager.RecordTypeTXT,
		Value:      challengeToken,
		TTL:        60, // 短TTL便于快速验证
	})
	if err != nil {
		log.Printf("Failed to add ACME challenge: %v", err)
		return
	}
	fmt.Println("✓ ACME挑战记录已添加")

	// 步骤2: 等待DNS传播
	fmt.Println("等待DNS传播 (60秒)...")
	time.Sleep(60 * time.Second)

	// 步骤3: ACME验证...（这里省略实际验证逻辑）
	fmt.Println("进行ACME验证...")

	// 步骤4: 清理ACME挑战记录
	fmt.Println("清理ACME挑战记录...")
	record, err := client.GetRecordByRRAndType(ctx, dnsmanager.ProviderAliyun,
		domain, "_acme-challenge", dnsmanager.RecordTypeTXT)
	if err != nil {
		log.Printf("Failed to find ACME record: %v", err)
		return
	}

	_, err = client.DeleteRecord(ctx, &dnsmanager.DeleteRecordRequest{
		RecordID:   record.ID,
		DomainName: domain,
	})
	if err != nil {
		log.Printf("Failed to delete ACME record: %v", err)
		return
	}
	fmt.Println("✓ ACME挑战记录已清理")

	fmt.Println()
}
