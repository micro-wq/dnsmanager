# DNS Manager - 统一DNS解析管理库

## 概述

DNS Manager 是一个统一的DNS解析管理库,提供了对多个DNS服务提供商的统一接口。支持阿里云、GoDaddy、Akamai、腾讯云等主流DNS服务商。

### 核心特性

- ✅ **统一接口**: 所有DNS提供商实现相同的接口
- ✅ **上下文支持**: 所有操作支持context,便于超时和取消控制
- ✅ **错误处理**: 统一的错误类型和错误处理
- ✅ **重试机制**: 内置指数退避重试
- ✅ **日志记录**: 统一的日志接口
- ✅ **配置管理**: 灵活的配置选项
- ✅ **扩展性**: 易于添加新的DNS提供商
- ✅ **类型安全**: 强类型定义,减少运行时错误

### 支持的DNS提供商

| 提供商 | 状态 | 文档 |
|--------|------|------|
| 阿里云 (Aliyun) | ✅ 已实现 | [阿里云DNS API](https://help.aliyun.com/zh/dns/api-alidns-2015-01-09-adddomainrecord) |
| GoDaddy | ✅ 已实现 | [GoDaddy Domains API](https://developer.godaddy.com/doc/endpoint/domains) |
| Akamai | ✅ 已实现 | [Akamai ConfigDNS API](https://pkg.go.dev/github.com/akamai/AkamaiOPEN-edgegrid-golang) |
| 腾讯云 (Tencent) | 📋 计划中 | [腾讯云DNS API](https://cloud.tencent.com/document/product/1427) |

## 安装

```bash
go get ops-git.im30.lan/devops/opsplatform/component-base.git/utils/dnsmanager
```

## 快速开始

### 基本使用

```go
package main

import (
    "context"
    "fmt"
    "log"
    
    "ops-git.im30.lan/devops/opsplatform/component-base.git/utils/dnsmanager"
)

func main() {
    // 1. 创建配置
    config := dnsmanager.NewAliyunConfig("your_access_key", "your_access_secret")
    
    // 2. 创建客户端选项
    options := dnsmanager.DefaultClientOptions()
    options.DefaultProvider = dnsmanager.ProviderAliyun
    options.AddProvider(config.ProviderConfig)
    
    // 3. 创建DNS客户端
    client, err := dnsmanager.NewClient(options)
    if err != nil {
        log.Fatal(err)
    }
    defer client.Close()
    
    // 4. 创建DNS记录
    result, err := client.CreateRecord(context.Background(), &dnsmanager.CreateRecordRequest{
        DomainName: "example.com",
        RR:         "www",
        Type:       dnsmanager.RecordTypeA,
        Value:      "192.168.1.1",
        TTL:        600,
    })
    
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("Record created: %s\n", result.RecordID)
}
```

### 多提供商使用

```go
package main

import (
    "context"
    "fmt"
    
    "ops-git.im30.lan/devops/opsplatform/component-base.git/utils/dnsmanager"
)

func main() {
    // 创建客户端选项
    options := dnsmanager.DefaultClientOptions()
    
    // 添加阿里云配置
    aliyunConfig := dnsmanager.NewAliyunConfig("aliyun_key", "aliyun_secret")
    options.AddProvider(aliyunConfig.ProviderConfig)
    
    // 添加GoDaddy配置
    godaddyConfig := dnsmanager.NewGodaddyConfig("godaddy_key", "godaddy_secret")
    options.AddProvider(godaddyConfig.ProviderConfig)
    
    // 添加Akamai配置
    akamaiConfig := dnsmanager.NewAkamaiConfig("/path/to/.edgerc")
    options.AddProvider(akamaiConfig.ProviderConfig)
    
    // 创建客户端
    client, _ := dnsmanager.NewClient(options)
    defer client.Close()
    
    ctx := context.Background()
    
    // 使用阿里云创建记录
    client.CreateRecordWith(ctx, dnsmanager.ProviderAliyun, &dnsmanager.CreateRecordRequest{
        DomainName: "example.com",
        RR:         "www",
        Type:       dnsmanager.RecordTypeA,
        Value:      "192.168.1.1",
    })
    
    // 使用GoDaddy创建记录
    client.CreateRecordWith(ctx, dnsmanager.ProviderGodaddy, &dnsmanager.CreateRecordRequest{
        DomainName: "example.net",
        RR:         "www",
        Type:       dnsmanager.RecordTypeA,
        Value:      "192.168.1.2",
    })
    
    // 使用Akamai创建记录
    client.CreateRecordWith(ctx, dnsmanager.ProviderAkamai, &dnsmanager.CreateRecordRequest{
        DomainName: "example.org",
        RR:         "www",
        Type:       dnsmanager.RecordTypeA,
        Value:      "192.168.1.3",
    })
}
```

## 核心概念

### Record (DNS记录)

DNS记录是DNS Manager的核心数据结构,表示一条DNS解析记录。

```go
type Record struct {
    ID         string       // 记录ID
    DomainName string       // 域名
    RR         string       // 主机记录
    Type       RecordType   // 记录类型
    Value      string       // 记录值
    TTL        int          // 生存时间
    Priority   int          // 优先级(MX/SRV)
    Weight     int          // 权重(SRV)
    Port       int          // 端口(SRV)
    Line       string       // 解析线路
    Status     RecordStatus // 记录状态
    Remark     string       // 备注
    CreateTime *time.Time   // 创建时间
    UpdateTime *time.Time   // 更新时间
}
```

### Provider (提供商接口)

所有DNS提供商都实现此接口:

```go
type Provider interface {
    // 记录管理
    CreateRecord(ctx context.Context, req *CreateRecordRequest) (*OperationResult, error)
    GetRecord(ctx context.Context, req *GetRecordRequest) (*Record, error)
    UpdateRecord(ctx context.Context, req *UpdateRecordRequest) (*OperationResult, error)
    DeleteRecord(ctx context.Context, req *DeleteRecordRequest) (*OperationResult, error)
    ListRecords(ctx context.Context, req *ListRecordsRequest) (*RecordSet, error)
    
    // 便捷方法
    GetRecordByRRAndType(ctx context.Context, domainName, rr string, recordType RecordType) (*Record, error)
    UpsertRecord(ctx context.Context, req *CreateRecordRequest) (*OperationResult, error)
    
    // 域名管理
    GetDomain(ctx context.Context, domainName string) (*Domain, error)
    ListDomains(ctx context.Context, req *ListDomainsRequest) (*DomainSet, error)
    
    // 健康检查
    HealthCheck(ctx context.Context) error
}
```

## API文档

### 创建记录

```go
result, err := client.CreateRecord(ctx, &dnsmanager.CreateRecordRequest{
    DomainName: "example.com",  // 域名
    RR:         "www",           // 主机记录
    Type:       dnsmanager.RecordTypeA, // 记录类型
    Value:      "192.168.1.1",   // 记录值
    TTL:        600,             // TTL(秒)
    Priority:   10,              // 优先级(可选,MX记录需要)
    Line:       "default",       // 解析线路(可选,阿里云支持)
    Remark:     "测试记录",       // 备注(可选)
})
```

### 获取记录

```go
record, err := client.GetRecord(ctx, &dnsmanager.GetRecordRequest{
    RecordID:   "record_id",
    DomainName: "example.com",
})
```

### 更新记录

```go
result, err := client.UpdateRecord(ctx, &dnsmanager.UpdateRecordRequest{
    RecordID:   "record_id",
    DomainName: "example.com",
    RR:         "www",
    Type:       dnsmanager.RecordTypeA,
    Value:      "192.168.1.2",
    TTL:        300,
})
```

### 删除记录

```go
result, err := client.DeleteRecord(ctx, &dnsmanager.DeleteRecordRequest{
    RecordID:   "record_id",
    DomainName: "example.com",
})
```

### 列出记录

```go
records, err := client.ListRecords(ctx, &dnsmanager.ListRecordsRequest{
    DomainName: "example.com",
    RR:         "www",              // 可选,过滤主机记录
    Type:       dnsmanager.RecordTypeA, // 可选,过滤记录类型
    PageNumber: 1,
    PageSize:   100,
})

for _, record := range records.Records {
    fmt.Printf("Record: %s -> %s\n", record.RR, record.Value)
}
```

### 创建或更新记录(Upsert)

```go
result, err := client.UpsertRecord(ctx, &dnsmanager.CreateRecordRequest{
    DomainName: "example.com",
    RR:         "www",
    Type:       dnsmanager.RecordTypeA,
    Value:      "192.168.1.1",
    TTL:        600,
})
```

### 根据RR和类型获取记录

```go
record, err := client.GetRecordByRRAndType(
    ctx,
    dnsmanager.ProviderAliyun,
    "example.com",
    "www",
    dnsmanager.RecordTypeA,
)
```

### 批量操作

```go
// 批量创建
results, err := client.BatchCreateRecords(ctx, []*dnsmanager.CreateRecordRequest{
    {DomainName: "example.com", RR: "www", Type: dnsmanager.RecordTypeA, Value: "192.168.1.1"},
    {DomainName: "example.com", RR: "mail", Type: dnsmanager.RecordTypeMX, Value: "mail.example.com", Priority: 10},
})

// 批量删除
results, err := client.BatchDeleteRecords(ctx, []*dnsmanager.DeleteRecordRequest{
    {RecordID: "id1", DomainName: "example.com"},
    {RecordID: "id2", DomainName: "example.com"},
})
```

## 错误处理

DNS Manager提供了统一的错误处理机制:

```go
result, err := client.CreateRecord(ctx, req)
if err != nil {
    // 判断错误类型
    if dnsmanager.IsRecordAlreadyExistsError(err) {
        fmt.Println("记录已存在")
    } else if dnsmanager.IsAuthenticationError(err) {
        fmt.Println("认证失败")
    } else if dnsmanager.IsRateLimitError(err) {
        fmt.Println("超出速率限制")
    } else {
        fmt.Printf("其他错误: %v\n", err)
    }
    
    // 获取详细错误信息
    if dnsErr, ok := err.(*dnsmanager.DNSError); ok {
        fmt.Printf("Provider: %s\n", dnsErr.Provider)
        fmt.Printf("Code: %s\n", dnsErr.Code)
        fmt.Printf("Message: %s\n", dnsErr.Message)
        fmt.Printf("RequestID: %s\n", dnsErr.RequestID)
    }
}
```

### 预定义错误

- `ErrRecordNotFound` - 记录不存在
- `ErrRecordAlreadyExists` - 记录已存在
- `ErrDomainNotFound` - 域名不存在
- `ErrInvalidParameter` - 无效参数
- `ErrUnsupportedOperation` - 不支持的操作
- `ErrAuthenticationFailed` - 认证失败
- `ErrRateLimitExceeded` - 超出速率限制
- `ErrTimeout` - 操作超时
- `ErrNetworkError` - 网络错误

## 配置选项

### 提供商配置

```go
config := dnsmanager.DefaultProviderConfig(dnsmanager.ProviderAliyun)

// 认证配置
config.AccessKeyID = "your_key"
config.AccessKeySecret = "your_secret"

// 超时配置
config.Timeout = 30 * time.Second
config.ConnectTimeout = 10 * time.Second
config.ReadTimeout = 20 * time.Second

// 重试配置
config.MaxRetries = 3
config.RetryInterval = 1 * time.Second
config.RetryMaxBackoff = 30 * time.Second

// HTTP配置
config.UserAgent = "Custom-Agent/1.0"
config.MaxIdleConns = 100
config.IdleConnTime = 90 * time.Second
config.MaxConnsPerHost = 10

// 调试配置
config.Debug = true
config.LogLevel = "debug"
config.EnableTrace = true
```

### 客户端选项

```go
options := dnsmanager.DefaultClientOptions()

// 设置默认提供商
options.DefaultProvider = dnsmanager.ProviderAliyun

// 启用指标
options.EnableMetrics = true

// 启用缓存
options.EnableCache = true
options.CacheTTL = 5 * time.Minute

// 自定义日志器
options.Logger = dnsmanager.NewZeroLogger("dns-manager")
```

## 日志

### 使用默认日志

```go
logger := dnsmanager.NewDefaultLogger(dnsmanager.LogLevelInfo)
```

### 使用自定义日志

```go
// 实现Logger接口
type MyLogger struct{}

func (l *MyLogger) Debug(msg string, fields ...interface{}) {
    // 你的实现
}

func (l *MyLogger) Info(msg string, fields ...interface{}) {
    // 你的实现
}

func (l *MyLogger) Warn(msg string, fields ...interface{}) {
    // 你的实现
}

func (l *MyLogger) Error(msg string, fields ...interface{}) {
    // 你的实现
}

// 使用自定义日志器
options := dnsmanager.DefaultClientOptions()
options.Logger = &MyLogger{}
```

## 健康检查

```go
// 检查所有提供商
results := client.HealthCheckAll(context.Background())
for providerType, err := range results {
    if err != nil {
        fmt.Printf("Provider %s: unhealthy - %v\n", providerType, err)
    } else {
        fmt.Printf("Provider %s: healthy\n", providerType)
    }
}

// 检查指定提供商
err := client.HealthCheck(context.Background(), dnsmanager.ProviderAliyun)
if err != nil {
    fmt.Printf("Aliyun DNS is unhealthy: %v\n", err)
}
```

## 提供商特定配置

### Akamai EdgeGrid配置

Akamai使用EdgeGrid认证,需要配置文件(`.edgerc`):

```ini
[default]
client_secret = your_client_secret
host = akab-xxxxxxxxxxxxx.luna.akamaiapis.net
access_token = akab-xxxxxxxxxxxxx
client_token = akab-xxxxxxxxxxxxx
```

使用示例:

```go
// 使用默认section (default)
config := dnsmanager.NewAkamaiConfig("/path/to/.edgerc")

// 使用自定义section
config := dnsmanager.NewAkamaiConfig("/path/to/.edgerc")
config.Section = "production"
config.ProviderConfig.Extra["section"] = "production"

// 创建客户端
options := dnsmanager.DefaultClientOptions()
options.AddProvider(config.ProviderConfig)
client, _ := dnsmanager.NewClient(options)

// 使用Akamai创建记录
client.CreateRecordWith(ctx, dnsmanager.ProviderAkamai, &dnsmanager.CreateRecordRequest{
    DomainName: "example.com",
    RR:         "www",
    Type:       dnsmanager.RecordTypeA,
    Value:      "192.168.1.1",
    TTL:        600,
})
```

**注意事项:**
- Akamai不支持修改记录的名称和类型,只能修改TTL和值
- 创建记录时会自动锁定zone,确保操作的原子性
- 删除记录也会锁定zone
- 列出记录时,默认获取A、AAAA、CNAME、TXT、MX、NS类型

### GoDaddy OTE测试环境

GoDaddy提供OTE(Operational Test Environment)测试环境:

```go
config := dnsmanager.NewGodaddyConfig("test_key", "test_secret")
config.OTEAPI = true  // 启用OTE测试环境
```

## 各提供商特性对比

| 特性 | 阿里云 | GoDaddy | Akamai | 腾讯云 |
|------|--------|---------|--------|--------|
| 创建记录 | ✅ | ✅ | ✅ | 📋 |
| 获取记录 | ✅ | ✅ | ✅ | 📋 |
| 更新记录 | ✅ | ✅ | ✅ | 📋 |
| 删除记录 | ✅ | ✅ | ✅ | 📋 |
| 列出记录 | ✅ | ✅ | ✅ | 📋 |
| 批量操作 | ⚠️ | ❌ | ⚠️ | 📋 |
| 解析线路 | ✅ | ❌ | ❌ | ✅ |
| 启用/禁用 | ✅ | ❌ | ❌ | ✅ |
| 记录备注 | ✅ | ❌ | ❌ | ✅ |
| Zone锁定 | ❌ | ❌ | ✅ | ❌ |
| 健康检查 | ✅ | ✅ | ✅ | 📋 |

说明: ✅ 支持 | ⚠️ 部分支持 | ❌ 不支持 | 📋 计划中

**Akamai特殊限制:**
- 不支持修改记录名称和类型(只能删除后重建)
- 所有写操作(创建/更新/删除)会自动锁定zone
- 列出记录时默认只获取常见类型(A/AAAA/CNAME/TXT/MX/NS)

## DNS解析验证

### 为什么需要验证？

DNS记录创建后不会立即生效，需要时间传播到全球DNS服务器。验证可以确保：
1. 记录已正确创建
2. DNS已传播生效
3. 避免后续服务异常

### DNS传播时间

| DNS提供商 | TTL设置 | 传播时间 |
|-----------|---------|----------|
| 阿里云 | 600秒 | 1-10分钟 |
| GoDaddy | 600秒 | 5-30分钟 |
| Akamai | 600秒 | 1-10分钟 |

**注意**: 实际传播时间受多种因素影响，包括ISP DNS缓存、CDN缓存等。

### 验证方法

#### 1. 命令行验证（推荐）

```bash
# 使用dig查询A记录（推荐）
dig @8.8.8.8 www.example.com A +short

# 使用nslookup查询
nslookup www.example.com 8.8.8.8

# 使用host查询
host www.example.com 8.8.8.8

# 查询TXT记录（ACME验证）
dig @8.8.8.8 _acme-challenge.example.com TXT +short
```

#### 2. 使用dnsmanager内置验证工具

DNS Manager提供了内置的验证工具，使用非常简单：

```go
import (
    "context"
    "fmt"
    
    "ops-git.im30.lan/devops/opsplatform/component-base.git/utils/dnsmanager"
)

// 方法1: 快速验证（使用Google DNS）
err := dnsmanager.QuickVerify(ctx, "www.example.com", dnsmanager.RecordTypeA, "192.168.1.1")
if err != nil {
    fmt.Printf("验证失败: %v\n", err)
}

// 方法2: 等待DNS传播（自动重试，最多5分钟）
err = dnsmanager.QuickWaitForPropagation(ctx, "www.example.com", dnsmanager.RecordTypeA, "192.168.1.1")
if err != nil {
    fmt.Printf("DNS传播超时: %v\n", err)
}

// 方法3: 使用自定义DNS服务器
verifier := dnsmanager.NewDNSVerifier(
    dnsmanager.WithDNSServer("1.1.1.1"),     // 使用Cloudflare DNS
    dnsmanager.WithTimeout(10*time.Second),  // 设置超时
)
err = verifier.VerifyRecord(ctx, "www.example.com", dnsmanager.RecordTypeA, "192.168.1.1")

// 方法4: 使用多个DNS服务器验证
results := dnsmanager.VerifyWithMultipleDNS(
    ctx,
    "www.example.com",
    dnsmanager.RecordTypeA,
    "192.168.1.1",
    dnsmanager.CommonDNSServers, // 使用常用的8个公共DNS
)

for server, result := range results {
    if result.Success {
        fmt.Printf("✓ %s: 验证成功 (耗时: %v)\n", server, result.Duration)
    } else {
        fmt.Printf("✗ %s: %v\n", server, result.Error)
    }
}

// 方法5: 创建记录后直接验证
client, _ := dnsmanager.NewClient(options)

// 创建记录
_, err = client.CreateRecord(ctx, &dnsmanager.CreateRecordRequest{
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
    fmt.Printf("记录验证失败: %v\n", err)
} else {
    fmt.Println("✓ DNS记录已生效！")
}
```

#### 3. 使用DNS验证器（高级用法）

```go
// 创建自定义验证器
verifier := dnsmanager.NewDNSVerifier(
    dnsmanager.WithDNSServer("8.8.8.8"),
    dnsmanager.WithTimeout(10*time.Second),
)

// 验证不同类型的记录
verifier.VerifyRecord(ctx, "www.example.com", dnsmanager.RecordTypeA, "192.168.1.1")
verifier.VerifyRecord(ctx, "_acme-challenge.example.com", dnsmanager.RecordTypeTXT, "token")
verifier.VerifyRecord(ctx, "example.com", dnsmanager.RecordTypeMX, "mail.example.com")

// 等待DNS传播（自动重试）
err := verifier.WaitForPropagation(ctx, "www.example.com", 
    dnsmanager.RecordTypeA, "192.168.1.1", 5*time.Minute)

// 带重试的验证
err = verifier.VerifyRecordWithRetry(ctx, "www.example.com",
    dnsmanager.RecordTypeA, "192.168.1.1", 10, 30*time.Second)
```

### 推荐的DNS验证流程

```go
// 方案1: 最简单的方式 - 创建后直接验证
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

// 自动等待DNS生效（最多5分钟）
err = client.VerifyRecordCreation(ctx, "example.com", "www",
    dnsmanager.RecordTypeA, "192.168.1.1", 5*time.Minute)
if err != nil {
    log.Fatal("DNS验证失败:", err)
}
fmt.Println("✓ DNS记录已生效！")

// 方案2: 使用多DNS服务器验证（更可靠）
results := client.VerifyRecordCreationWithMultipleDNS(ctx, 
    "example.com", "www", dnsmanager.RecordTypeA, "192.168.1.1")

successCount := 0
for server, result := range results {
    if result.Success {
        successCount++
        fmt.Printf("✓ %s: 验证成功\n", server)
    } else {
        fmt.Printf("✗ %s: %v\n", server, result.Error)
    }
}

if successCount >= len(results)/2 {
    fmt.Println("✓ DNS记录在多数服务器上已生效")
} else {
    fmt.Println("✗ DNS记录尚未完全传播")
}

// 方案3: 快速验证（不等待）
err = dnsmanager.QuickVerify(ctx, "www.example.com", 
    dnsmanager.RecordTypeA, "192.168.1.1")
if err != nil {
    fmt.Println("DNS尚未生效，请稍后验证")
} else {
    fmt.Println("✓ DNS已生效")
}
```

### 内置的验证方法

DNS Manager提供以下验证工具：

| 方法 | 说明 | 使用场景 |
|------|------|----------|
| `QuickVerify()` | 快速验证（不等待） | 检查DNS是否已生效 |
| `QuickWaitForPropagation()` | 等待传播（5分钟） | 自动等待DNS生效 |
| `NewDNSVerifier()` | 创建自定义验证器 | 高级验证需求 |
| `VerifyWithMultipleDNS()` | 多DNS服务器验证 | 确保全球生效 |
| `Client.VerifyRecordCreation()` | 创建后验证 | 一体化操作 |
| `Client.VerifyRecordCreationWithMultipleDNS()` | 创建后多DNS验证 | 生产环境推荐 |

### 完整示例代码

参见 `examples/verify_dns.go` 获取完整的验证示例代码。

### 常见问题

**Q: 为什么创建记录后立即验证失败？**
A: DNS传播需要时间，通常需要1-30分钟。建议等待至少1分钟后再验证。

**Q: 如何加快DNS传播速度？**
A: 
1. 设置较短的TTL值（如60或300秒）
2. 使用较新的DNS记录类型
3. 某些DNS提供商支持"实时推送"功能

**Q: 不同地区DNS生效时间不同怎么办？**
A: 使用多个DNS服务器验证：
- Google DNS: 8.8.8.8
- Cloudflare: 1.1.1.1
- OpenDNS: 208.67.222.222
- 本地ISP DNS

**Q: ACME挑战验证总是超时？**
A:
1. 确保TTL设置为60秒
2. 等待至少2-3分钟
3. 使用公共DNS服务器验证
4. 检查域名解析服务器是否正确配置

## 实际使用示例

### ACME证书挑战

```go
// 用于Let's Encrypt的DNS-01挑战
func addAcmeChallenge(client *dnsmanager.Client, domain, token string) error {
    return client.UpsertRecord(context.Background(), &dnsmanager.CreateRecordRequest{
        DomainName: domain,
        RR:         "_acme-challenge",
        Type:       dnsmanager.RecordTypeTXT,
        Value:      token,
        TTL:        60, // 短TTL便于快速验证
    })
}

func removeAcmeChallenge(client *dnsmanager.Client, domain string) error {
    record, err := client.GetRecordByRRAndType(
        context.Background(),
        dnsmanager.ProviderAliyun,
        domain,
        "_acme-challenge",
        dnsmanager.RecordTypeTXT,
    )
    if err != nil {
        return err
    }
    
    _, err = client.DeleteRecord(context.Background(), &dnsmanager.DeleteRecordRequest{
        RecordID:   record.ID,
        DomainName: domain,
    })
    return err
}
```

### 灰度发布

```go
// 逐步切换DNS指向新服务器
func gradualSwitch(client *dnsmanager.Client) error {
    stages := []struct {
        value string
        ttl   int
    }{
        {"old-server.example.com", 600},  // 初始状态
        {"old-server.example.com", 60},   // 降低TTL
        {"new-server.example.com", 60},   // 切换到新服务器
        {"new-server.example.com", 600},  // 恢复正常TTL
    }
    
    for i, stage := range stages {
        fmt.Printf("Stage %d: switching to %s with TTL %d\n", i+1, stage.value, stage.ttl)
        
        _, err := client.UpsertRecord(context.Background(), &dnsmanager.CreateRecordRequest{
            DomainName: "example.com",
            RR:         "www",
            Type:       dnsmanager.RecordTypeCNAME,
            Value:      stage.value,
            TTL:        stage.ttl,
        })
        
        if err != nil {
            return err
        }
        
        if i < len(stages)-1 {
            time.Sleep(time.Minute * 5) // 等待TTL生效
        }
    }
    
    return nil
}
```

## 扩展新提供商

要添加新的DNS提供商,需要实现`Provider`接口:

```go
package myprovider

import (
    "context"
    "ops-git.im30.lan/devops/opsplatform/component-base.git/utils/dnsmanager"
)

type Provider struct {
    *dnsmanager.BaseProvider
    // 你的字段
}

func NewProvider(config *dnsmanager.ProviderConfig) (dnsmanager.Provider, error) {
    // 你的实现
    return &Provider{
        BaseProvider: &dnsmanager.BaseProvider{},
    }, nil
}

func (p *Provider) GetProviderType() dnsmanager.ProviderType {
    return "myprovider"
}

func (p *Provider) CreateRecord(ctx context.Context, req *dnsmanager.CreateRecordRequest) (*dnsmanager.OperationResult, error) {
    // 你的实现
    return nil, nil
}

// 实现其他接口方法...

// 注册提供商
func init() {
    dnsmanager.RegisterProviderFactory("myprovider", NewProvider)
}
```

## 最佳实践

### 1. 使用Context进行超时控制

```go
ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()

result, err := client.CreateRecord(ctx, req)
```

### 2. 错误处理

```go
result, err := client.CreateRecord(ctx, req)
if err != nil {
    if dnsmanager.IsRecordAlreadyExistsError(err) {
        // 记录已存在,尝试更新
        return client.UpdateRecord(ctx, updateReq)
    }
    return err
}
```

### 3. 使用Upsert简化逻辑

```go
// 不需要判断记录是否存在
result, err := client.UpsertRecord(ctx, req)
```

### 4. 批量操作提高效率

```go
// 一次性创建多条记录
results, err := client.BatchCreateRecords(ctx, requests)
```

### 5. 健康检查

```go
// 定期检查DNS服务健康状态
ticker := time.NewTicker(5 * time.Minute)
go func() {
    for range ticker.C {
        if err := client.HealthCheck(ctx, dnsmanager.ProviderAliyun); err != nil {
            log.Printf("DNS health check failed: %v", err)
        }
    }
}()
```

## 故障排查

### 常见问题

**Q: 创建记录时报"记录已存在"错误**

A: 使用`UpsertRecord`方法,它会自动处理记录存在的情况。

**Q: 操作超时**

A: 增加超时配置或使用context控制超时:
```go
config.Timeout = 60 * time.Second
// 或
ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
```

**Q: 认证失败**

A: 检查AccessKeyID和AccessKeySecret是否正确,以及是否有足够的权限。

**Q: 速率限制**

A: 适当增加重试配置,或降低请求频率:
```go
config.MaxRetries = 5
config.RetryInterval = 2 * time.Second
```

## License

本项目为内部使用项目。

## 贡献

欢迎贡献代码、报告问题或提出建议。

## 更新日志

### v1.0.0 (2026-01-13)
- 初始版本
- 支持阿里云DNS
- 支持GoDaddy DNS
- 提供统一的接口和错误处理
- 支持基本的CRUD操作
