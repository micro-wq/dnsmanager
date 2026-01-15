# DNS Manager 快速开始

## 5分钟快速上手

### 1. 导入包

```go
import (
    "context"
    "ops-git.im30.lan/devops/opsplatform/component-base.git/utils/dnsmanager"
)
```

### 2. 创建客户端 (阿里云示例)

```go
// 创建阿里云配置
config := dnsmanager.NewAliyunConfig("your_access_key_id", "your_access_key_secret")

// 创建客户端选项
options := dnsmanager.DefaultClientOptions()
options.DefaultProvider = dnsmanager.ProviderAliyun
options.AddProvider(config.ProviderConfig)

// 创建客户端
client, err := dnsmanager.NewClient(options)
if err != nil {
    panic(err)
}
defer client.Close()
```

### 3. 创建DNS记录

```go
ctx := context.Background()

result, err := client.CreateRecord(ctx, &dnsmanager.CreateRecordRequest{
    DomainName: "example.com",
    RR:         "www",
    Type:       dnsmanager.RecordTypeA,
    Value:      "192.168.1.1",
    TTL:        600,
})

if err != nil {
    panic(err)
}

fmt.Printf("记录创建成功: %s\n", result.RecordID)
```

### 4. 查询DNS记录

```go
records, err := client.ListRecords(ctx, &dnsmanager.ListRecordsRequest{
    DomainName: "example.com",
    RR:         "www",
    Type:       dnsmanager.RecordTypeA,
})

for _, record := range records.Records {
    fmt.Printf("%s.%s -> %s\n", record.RR, record.DomainName, record.Value)
}
```

### 5. 更新DNS记录

```go
result, err := client.UpdateRecord(ctx, &dnsmanager.UpdateRecordRequest{
    RecordID:   "your_record_id",
    DomainName: "example.com",
    RR:         "www",
    Type:       dnsmanager.RecordTypeA,
    Value:      "192.168.1.2",  // 新的IP地址
    TTL:        300,
})
```

### 6. 删除DNS记录

```go
result, err := client.DeleteRecord(ctx, &dnsmanager.DeleteRecordRequest{
    RecordID:   "your_record_id",
    DomainName: "example.com",
})
```

## 常用场景

### 场景1: 创建或更新记录 (Upsert)

```go
// 如果记录不存在则创建，存在则更新
result, err := client.UpsertRecord(ctx, &dnsmanager.CreateRecordRequest{
    DomainName: "example.com",
    RR:         "www",
    Type:       dnsmanager.RecordTypeA,
    Value:      "192.168.1.1",
    TTL:        600,
})
```

### 场景2: ACME证书验证

```go
// 添加ACME挑战记录
client.UpsertRecord(ctx, &dnsmanager.CreateRecordRequest{
    DomainName: "example.com",
    RR:         "_acme-challenge",
    Type:       dnsmanager.RecordTypeTXT,
    Value:      "your_acme_token",
    TTL:        60,
})

// 等待验证...

// 清理ACME记录
record, _ := client.GetRecordByRRAndType(ctx, 
    dnsmanager.ProviderAliyun,
    "example.com",
    "_acme-challenge",
    dnsmanager.RecordTypeTXT)

client.DeleteRecord(ctx, &dnsmanager.DeleteRecordRequest{
    RecordID:   record.ID,
    DomainName: "example.com",
})
```

### 场景3: 使用多个DNS提供商

```go
options := dnsmanager.DefaultClientOptions()

// 添加阿里云
aliyunConfig := dnsmanager.NewAliyunConfig("aliyun_key", "aliyun_secret")
options.AddProvider(aliyunConfig.ProviderConfig)

// 添加GoDaddy
godaddyConfig := dnsmanager.NewGodaddyConfig("godaddy_key", "godaddy_secret")
options.AddProvider(godaddyConfig.ProviderConfig)

client, _ := dnsmanager.NewClient(options)

// 在阿里云创建
client.CreateRecordWith(ctx, dnsmanager.ProviderAliyun, req)

// 在GoDaddy创建
client.CreateRecordWith(ctx, dnsmanager.ProviderGodaddy, req)
```

## DNS验证

### 快速验证

```go
// 验证DNS记录是否生效
err := dnsmanager.QuickVerify(ctx, "www.example.com", 
    dnsmanager.RecordTypeA, "192.168.1.1")
if err != nil {
    fmt.Printf("DNS尚未生效: %v\n", err)
} else {
    fmt.Println("✓ DNS已生效")
}
```

### 等待DNS传播

```go
// 自动等待DNS传播（最多5分钟）
err := dnsmanager.QuickWaitForPropagation(ctx, "www.example.com",
    dnsmanager.RecordTypeA, "192.168.1.1")
if err != nil {
    fmt.Printf("DNS传播超时: %v\n", err)
} else {
    fmt.Println("✓ DNS已生效！")
}
```

### 创建记录后验证

```go
// 创建DNS记录
_, err := client.CreateRecord(ctx, &dnsmanager.CreateRecordRequest{
    DomainName: "example.com",
    RR:         "www",
    Type:       dnsmanager.RecordTypeA,
    Value:      "192.168.1.1",
    TTL:        600,
})

// 验证是否生效（自动等待最多5分钟）
err = client.VerifyRecordCreation(ctx, "example.com", "www",
    dnsmanager.RecordTypeA, "192.168.1.1", 5*time.Minute)
if err != nil {
    log.Fatal("验证失败:", err)
}
fmt.Println("✓ DNS记录创建并验证成功！")
```

### 使用多DNS服务器验证

```go
// 使用8个常用公共DNS服务器验证
results := client.VerifyRecordCreationWithMultipleDNS(ctx, 
    "example.com", "www", dnsmanager.RecordTypeA, "192.168.1.1")

successCount := 0
for server, result := range results {
    if result.Success {
        successCount++
        fmt.Printf("✓ %s: 成功 (耗时: %v)\n", server, result.Duration)
    } else {
        fmt.Printf("✗ %s: %v\n", server, result.Error)
    }
}

fmt.Printf("\n验证通过率: %d/%d\n", successCount, len(results))
```

## 错误处理

```go
result, err := client.CreateRecord(ctx, req)
if err != nil {
    // 判断具体错误类型
    if dnsmanager.IsRecordAlreadyExistsError(err) {
        // 记录已存在，尝试更新
        client.UpdateRecord(ctx, updateReq)
    } else if dnsmanager.IsAuthenticationError(err) {
        // 认证失败
        log.Fatal("认证失败，请检查AccessKey")
    } else if dnsmanager.IsRateLimitError(err) {
        // 速率限制
        time.Sleep(time.Second)
        // 重试...
    }
}
```

## 支持的记录类型

```go
dnsmanager.RecordTypeA      // A记录
dnsmanager.RecordTypeAAAA   // AAAA记录
dnsmanager.RecordTypeCNAME  // CNAME记录
dnsmanager.RecordTypeMX     // MX记录
dnsmanager.RecordTypeTXT    // TXT记录
dnsmanager.RecordTypeNS     // NS记录
dnsmanager.RecordTypeSRV    // SRV记录
dnsmanager.RecordTypeCAA    // CAA记录
dnsmanager.RecordTypePTR    // PTR记录
```

## 支持的DNS提供商

| 提供商 | 配置方法 | 状态 |
|--------|----------|------|
| 阿里云 | `NewAliyunConfig(key, secret)` | ✅ 可用 |
| GoDaddy | `NewGodaddyConfig(key, secret)` | ✅ 可用 |
| Akamai | `NewAkamaiConfig(configPath)` | ✅ 可用 |
| 腾讯云 | `NewTencentConfig(id, key)` | 📋 计划中 |

## 配置选项

### 超时设置

```go
config := dnsmanager.NewAliyunConfig(key, secret)
config.Timeout = 30 * time.Second
config.ConnectTimeout = 10 * time.Second
config.ReadTimeout = 20 * time.Second
```

### 重试设置

```go
config.MaxRetries = 3
config.RetryInterval = 1 * time.Second
config.RetryMaxBackoff = 30 * time.Second
```

### 日志设置

```go
options := dnsmanager.DefaultClientOptions()
options.Logger = dnsmanager.NewDefaultLogger(dnsmanager.LogLevelDebug)
```

## 更多示例

查看 `examples/basic_usage.go` 获取更多完整示例。

## 完整文档

- [完整API文档](./README.md)
- [实现总结](../../DNS_MANAGER_IMPLEMENTATION.md)

## 帮助

如有问题，请查阅：
1. [README.md](./README.md) - 完整文档
2. [examples/](./examples/) - 示例代码
3. 提issue或联系开发团队

---

**最后更新**: 2026-01-13  
**版本**: 1.0.0
