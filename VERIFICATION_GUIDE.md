# DNS验证完全指南

## 概述

DNS Manager提供了完整的DNS验证工具，帮助你确认DNS记录是否已正确创建并生效。

## 为什么需要DNS验证？

1. **确保记录创建成功** - API调用成功不等于DNS已生效
2. **等待DNS传播** - DNS记录需要时间传播到全球DNS服务器
3. **避免服务故障** - 在依赖DNS的服务启动前确保DNS已就绪
4. **调试问题** - 快速定位DNS配置问题

## DNS传播时间

| DNS提供商 | TTL | 预期传播时间 | 备注 |
|-----------|-----|------------|------|
| 阿里云 | 600秒 | 1-10分钟 | 国内较快 |
| GoDaddy | 600秒 | 5-30分钟 | 国际传播 |
| Akamai | 600秒 | 1-10分钟 | 企业级 |

## 验证方法

### 1. 快速验证（推荐）

最简单的验证方式，适合大多数场景：

```go
import (
    "context"
    "fmt"
    
    "ops-git.im30.lan/devops/opsplatform/component-base.git/utils/dnsmanager"
)

func main() {
    ctx := context.Background()
    
    // 快速验证（不等待）
    err := dnsmanager.QuickVerify(ctx, "www.example.com", 
        dnsmanager.RecordTypeA, "192.168.1.1")
    if err != nil {
        fmt.Printf("DNS尚未生效: %v\n", err)
        return
    }
    fmt.Println("✓ DNS已生效")
}
```

### 2. 等待DNS传播（推荐）

自动等待DNS传播，适合自动化脚本：

```go
// 自动等待DNS生效（最多5分钟）
err := dnsmanager.QuickWaitForPropagation(ctx, "www.example.com",
    dnsmanager.RecordTypeA, "192.168.1.1")
if err != nil {
    fmt.Printf("DNS传播超时: %v\n", err)
} else {
    fmt.Println("✓ DNS已生效！")
}
```

### 3. 创建后立即验证（推荐）

最方便的一体化操作：

```go
client, _ := dnsmanager.NewClient(options)

// 创建DNS记录
_, err := client.CreateRecord(ctx, &dnsmanager.CreateRecordRequest{
    DomainName: "example.com",
    RR:         "www",
    Type:       dnsmanager.RecordTypeA,
    Value:      "192.168.1.1",
    TTL:        600,
})
if err != nil {
    log.Fatal(err)
}

// 自动验证并等待生效
err = client.VerifyRecordCreation(ctx, "example.com", "www",
    dnsmanager.RecordTypeA, "192.168.1.1", 5*time.Minute)
if err != nil {
    log.Fatal("验证失败:", err)
}
fmt.Println("✓ DNS记录创建并验证成功！")
```

### 4. 多DNS服务器验证（生产环境推荐）

使用多个DNS服务器验证，确保全球生效：

```go
// 使用8个常用公共DNS服务器
results := dnsmanager.VerifyWithMultipleDNS(ctx, "www.example.com",
    dnsmanager.RecordTypeA, "192.168.1.1", dnsmanager.CommonDNSServers)

successCount := 0
totalCount := len(results)

for server, result := range results {
    if result.Success {
        successCount++
        fmt.Printf("✓ %s: 验证成功 (耗时: %v)\n", server, result.Duration)
    } else {
        fmt.Printf("✗ %s: %v (实际解析: %v)\n", server, result.Error, result.Values)
    }
}

fmt.Printf("\n验证通过率: %d/%d (%.1f%%)\n", 
    successCount, totalCount, float64(successCount)/float64(totalCount)*100)

if successCount >= totalCount/2 {
    fmt.Println("✓ DNS记录在多数服务器上已生效")
} else {
    fmt.Println("✗ DNS记录尚未完全传播，请稍后重试")
}
```

### 5. 自定义DNS服务器验证

使用特定的DNS服务器进行验证：

```go
// 创建验证器，使用Cloudflare DNS
verifier := dnsmanager.NewDNSVerifier(
    dnsmanager.WithDNSServer("1.1.1.1"),
    dnsmanager.WithTimeout(10*time.Second),
)

// 验证A记录
err := verifier.VerifyRecord(ctx, "www.example.com", 
    dnsmanager.RecordTypeA, "192.168.1.1")

// 验证TXT记录（ACME挑战）
err = verifier.VerifyRecord(ctx, "_acme-challenge.example.com",
    dnsmanager.RecordTypeTXT, "challenge-token")

// 验证MX记录
err = verifier.VerifyRecord(ctx, "example.com",
    dnsmanager.RecordTypeMX, "mail.example.com")

// 等待传播
err = verifier.WaitForPropagation(ctx, "www.example.com",
    dnsmanager.RecordTypeA, "192.168.1.1", 5*time.Minute)
```

## 支持的记录类型

| 记录类型 | 方法 | 示例 |
|---------|------|------|
| A | `VerifyRecord(ctx, domain, RecordTypeA, "192.168.1.1")` | IPv4地址 |
| AAAA | `VerifyRecord(ctx, domain, RecordTypeAAAA, "2001:db8::1")` | IPv6地址 |
| CNAME | `VerifyRecord(ctx, domain, RecordTypeCNAME, "target.com")` | 别名 |
| TXT | `VerifyRecord(ctx, domain, RecordTypeTXT, "token")` | 文本记录 |
| MX | `VerifyRecord(ctx, domain, RecordTypeMX, "mail.example.com")` | 邮件服务器 |
| NS | `VerifyRecord(ctx, domain, RecordTypeNS, "ns1.example.com")` | 名称服务器 |

## 常用公共DNS服务器

DNS Manager内置了以下公共DNS服务器：

```go
dnsmanager.CommonDNSServers = []string{
    "8.8.8.8",         // Google DNS
    "8.8.4.4",         // Google DNS备用
    "1.1.1.1",         // Cloudflare DNS
    "1.0.0.1",         // Cloudflare DNS备用
    "208.67.222.222",  // OpenDNS
    "208.67.220.220",  // OpenDNS备用
    "114.114.114.114", // 114 DNS（中国）
    "223.5.5.5",       // 阿里DNS（中国）
}
```

## 实际应用场景

### 场景1: ACME证书自动续期

```go
// 1. 创建ACME挑战记录
_, err := client.CreateRecord(ctx, &dnsmanager.CreateRecordRequest{
    DomainName: "example.com",
    RR:         "_acme-challenge",
    Type:       dnsmanager.RecordTypeTXT,
    Value:      challengeToken,
    TTL:        60,
})

// 2. 等待DNS传播
err = client.VerifyRecordCreation(ctx, "example.com", "_acme-challenge",
    dnsmanager.RecordTypeTXT, challengeToken, 5*time.Minute)

// 3. 进行ACME验证
// ...

// 4. 清理记录
// ...
```

### 场景2: 灰度发布

```go
// 1. 创建新的A记录
client.CreateRecord(ctx, &dnsmanager.CreateRecordRequest{
    DomainName: "example.com",
    RR:         "api-v2",
    Type:       dnsmanager.RecordTypeA,
    Value:      "192.168.2.1",
    TTL:        300,
})

// 2. 使用多DNS服务器验证
results := client.VerifyRecordCreationWithMultipleDNS(ctx,
    "example.com", "api-v2", dnsmanager.RecordTypeA, "192.168.2.1")

// 3. 检查全球传播情况
if checkGlobalPropagation(results) {
    // 4. 更新主记录，切换流量
    client.UpdateRecord(ctx, &dnsmanager.UpdateRecordRequest{
        DomainName: "example.com",
        RR:         "api",
        Type:       dnsmanager.RecordTypeA,
        Value:      "192.168.2.1",
    })
}
```

### 场景3: 服务启动前检查

```go
func startService() error {
    // 1. 检查DNS是否已配置
    err := dnsmanager.QuickVerify(ctx, "api.example.com",
        dnsmanager.RecordTypeA, "192.168.1.100")
    if err != nil {
        return fmt.Errorf("DNS未配置: %w", err)
    }

    // 2. 启动服务
    server.Start()
    return nil
}
```

## 最佳实践

### 1. 设置合理的等待时间

```go
// 推荐等待时间：5-10分钟
err := verifier.WaitForPropagation(ctx, domain, recordType, value, 5*time.Minute)
```

### 2. 使用短TTL加速验证

```go
// 对于需要快速验证的记录，使用短TTL
client.CreateRecord(ctx, &dnsmanager.CreateRecordRequest{
    // ...
    TTL: 60, // 1分钟，便于快速验证
})
```

### 3. 多DNS服务器验证

```go
// 生产环境建议使用多DNS服务器验证
results := dnsmanager.VerifyWithMultipleDNS(ctx, domain, recordType, value,
    dnsmanager.CommonDNSServers)

// 要求至少50%的DNS服务器验证通过
successRate := calculateSuccessRate(results)
if successRate < 0.5 {
    return fmt.Errorf("DNS传播不足: %.1f%%", successRate*100)
}
```

### 4. 设置超时和重试

```go
verifier := dnsmanager.NewDNSVerifier(
    dnsmanager.WithTimeout(10*time.Second),
)

// 带重试的验证
err := verifier.VerifyRecordWithRetry(ctx, domain, recordType, value,
    10,                  // 最多重试10次
    30*time.Second,      // 每次间隔30秒
)
```

## 命令行验证

除了使用代码验证，你也可以使用命令行工具：

```bash
# 使用dig验证A记录
dig @8.8.8.8 www.example.com A +short

# 使用nslookup验证
nslookup www.example.com 8.8.8.8

# 验证TXT记录（ACME挑战）
dig @8.8.8.8 _acme-challenge.example.com TXT +short

# 查看完整的DNS响应
dig @8.8.8.8 www.example.com A +trace
```

## 常见问题

### Q: DNS验证总是超时怎么办？

A: 
1. 检查DNS记录是否正确创建
2. 增加等待时间（某些DNS提供商传播较慢）
3. 使用多个DNS服务器验证
4. 检查网络连接和防火墙设置

### Q: 不同DNS服务器返回结果不一致？

A: 这是正常现象，表示DNS正在传播中。等待一段时间后重试。

### Q: 如何加快DNS传播速度？

A:
1. 设置较短的TTL（60或300秒）
2. 使用支持实时推送的DNS提供商
3. 某些DNS提供商提供"立即生效"功能

### Q: 验证ACME挑战时总是失败？

A:
1. 确保TTL设置为60秒
2. 等待至少2-3分钟
3. 使用公共DNS服务器验证（Let's Encrypt使用的也是公共DNS）
4. 检查TXT记录值是否正确

## API参考

### 函数

- `QuickVerify()` - 快速验证DNS记录
- `QuickWaitForPropagation()` - 等待DNS传播（5分钟）
- `VerifyWithMultipleDNS()` - 使用多DNS服务器验证
- `NewDNSVerifier()` - 创建自定义验证器

### DNSVerifier方法

- `VerifyRecord()` - 验证DNS记录
- `WaitForPropagation()` - 等待DNS传播
- `VerifyRecordWithRetry()` - 带重试的验证

### Client方法

- `VerifyRecordCreation()` - 验证记录创建
- `VerifyRecordCreationWithMultipleDNS()` - 多DNS服务器验证创建

## 总结

DNS验证是确保DNS配置正确的重要步骤。DNS Manager提供了多种验证方法，从简单的快速验证到复杂的多DNS服务器验证，满足不同场景的需求。

推荐使用：
- **开发环境**: `QuickVerify()` 或 `QuickWaitForPropagation()`
- **测试环境**: `VerifyRecordCreation()`
- **生产环境**: `VerifyRecordCreationWithMultipleDNS()`
