# go-membership

> 通用、可复用的 Go 会员管理模块 - 支持会员等级、权限控制、配额管理和离线许可证

[![Go Version](https://img.shields.io/badge/Go-1.21+-blue.svg)](https://golang.org)
[![License](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)
[![Go Report Card](https://goreportcard.com/badge/github.com/Meilunova/go-membership)](https://goreportcard.com/report/github.com/Meilunova/go-membership)
[![pkg.go.dev](https://pkg.go.dev/badge/github.com/Meilunova/go-membership.svg)](https://pkg.go.dev/github.com/Meilunova/go-membership)

## ✨ 特性

- 🎯 **三级会员体系** - Basic / Pro / Enterprise，可自定义扩展
- 🔐 **离线许可证系统** - HMAC-SHA256 签名验证，防伪防重放
- 📊 **配额管理** - 每日使用量限制，实时统计
- 🚦 **功能权限控制** - 细粒度的功能特性开关
- 🔌 **易于集成** - 3行代码即可集成到现有项目
- 🏗️ **框架无关** - 支持 Gin、Fiber、Echo 或标准库
- 💾 **多数据库支持** - MySQL、PostgreSQL、SQLite

## 📦 安装

```bash
go get github.com/meilunova/go-membership
```

## 🚀 快速开始

### 1. 基础用法

```go
package main

import (
    "context"
    "log"

    "github.com/meilunova/go-membership/membership/services"
    "github.com/meilunova/go-membership/membership/types"
    "gorm.io/driver/sqlite"
    "gorm.io/gorm"
)

func main() {
    // 1. 初始化数据库
    db, _ := gorm.Open(sqlite.Open("test.db"), &gorm.Config{})
    db.AutoMigrate(&types.UserMembership{}, &types.UserUsage{})

    // 2. 创建服务
    permissionSvc := services.NewPermissionService(db)

    // 3. 检查用户权限
    canUse, reason, _ := permissionSvc.CanUseFeature(
        context.Background(),
        "user-123",
        "auto_upload",
    )

    if !canUse {
        log.Println("权限不足:", reason)
        return
    }

    // 4. 消耗配额
    permissionSvc.ConsumeQuota(context.Background(), "user-123")
}
```

### 2. Gin 集成

```go
package main

import (
    "github.com/gin-gonic/gin"
    "github.com/meilunova/go-membership/membership/middleware"
    "github.com/meilunova/go-membership/membership/services"
)

func main() {
    r := gin.Default()
    permissionSvc := services.NewPermissionService(db)

    // 使用配额检查中间件
    r.POST("/api/videos/process",
        AuthMiddleware(),                        // 你的认证中间件
        middleware.QuotaCheckMiddleware(permissionSvc),
        videoHandler.ProcessVideo,
    )

    r.Run(":8080")
}
```

## 📖 核心概念

### 会员等级 (Tier)

| 等级 | 功能特性 | 每日限制 | 并发任务 |
|------|---------|---------|---------|
| **Basic** | 自动上传 | 10 | 2 |
| **Pro** | 自动上传 + AI元数据生成 + 自定义模板 | 50 | 5 |
| **Enterprise** | 全功能（含字幕翻译） | 无限制 | 10 |

### 功能特性 (Features)

- `auto_upload` - 自动上传
- `subtitle_translation` - 字幕翻译
- `metadata_generation` - AI 元数据生成
- `custom_templates` - 自定义模板
- `priority_support` - 优先支持

## 🔧 API 文档

### PermissionService

权限检查服务，提供会员权限和配额管理功能。

#### 检查功能权限

```go
canUse, reason, err := permissionSvc.CanUseFeature(ctx, userID, "auto_upload")
```

#### 获取用户等级

```go
tier, err := permissionSvc.GetUserTier(ctx, userID)
// 返回: types.TierBasic, types.TierPro, types.TierEnterprise
```

#### 获取配额信息

```go
quota, err := permissionSvc.GetQuotaInfo(ctx, userID)
// 返回: &types.QuotaInfo{
//     DailyLimit:     50,
//     DailyUsed:      5,
//     DailyRemaining: 45,
//     IsUnlimited:    false,
// }
```

#### 消耗配额

```go
err := permissionSvc.ConsumeQuota(ctx, userID)
```

### LicenseService

离线许可证管理服务。

#### 生成许可证

```go
expiresAt := time.Now().AddDate(1, 0, 0) // 1年后过期
licenseKey, err := licenseSvc.GenerateLicense(
    types.TierPro,
    "yearly",
    &expiresAt,
    "", // 权限码（可选）
)
// 返回: "lic-v1-MBPRYR0000..."
```

#### 验证许可证

```go
info, err := licenseSvc.VerifyLicense(licenseKey)
// 返回: &types.LicenseInfo{
//     Tier:      types.TierPro,
//     Plan:      "yearly",
//     IsValid:   true,
//     ExpiresAt: &expiresAt,
// }
```

#### 激活许可证

```go
err := licenseSvc.ActivateLicense(ctx, userID, licenseKey)
```

## 🎨 中间件

### QuotaCheckMiddleware

配额检查中间件，自动验证用户配额是否充足。

```go
r.Use(middleware.QuotaCheckMiddleware(permissionSvc))
```

### FeatureCheckMiddleware

功能特性检查中间件，验证用户是否可以使用指定功能。

```go
r.Use(middleware.FeatureCheckMiddleware(permissionSvc, "auto_upload"))
```

### TierMiddleware

会员等级检查中间件，要求用户达到指定等级。

```go
r.Use(middleware.TierMiddleware(permissionSvc, "pro"))
```

## 🗄️ 数据库迁移

### MySQL

```sql
CREATE TABLE user_memberships (
    user_id VARCHAR(64) PRIMARY KEY,
    tier VARCHAR(32) NOT NULL DEFAULT 'basic',
    expires_at DATETIME,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_tier (tier),
    INDEX idx_expires_at (expires_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
```

### GORM 自动迁移

```go
db.AutoMigrate(
    &types.UserMembership{},
    &types.LicenseActivation{},
    &types.UserUsage{},
)
```

## 🔐 许可证系统

### 许可证格式

```
lic-v1-MBPRYR0000000000GGGGG-SSSSSSSSSSSS
       │   │   │       │      │
       │   │   │       │      └─ HMAC签名（12位）
       │   │   │       └─ 随机码（3位）
       │   │   └─ 时间码（Base36编码的过期天数）
       │   └─ 套餐代码（MO=月度, YR=年度, LT=永久）
       └─ 等级代码（BA=Basic, PR=Pro, EN=Enterprise）
```

### 安全特性

- ✅ HMAC-SHA256 签名验证
- ✅ 防重放攻击（每许可证仅可激活一次）
- ✅ 自动过期检测
- ✅ 产品代码隔离

## 🎯 自定义配置

### 自定义会员等级

```go
types.GetTierConfig = func(tier types.Tier) types.TierConfig {
    switch tier {
    case "premium": // 自定义等级
        return types.TierConfig{
            Tier: "premium",
            Name: "高级版",
            Features: types.TierFeatures{
                AutoUpload:         true,
                MetadataGeneration: true,
            },
            Limits: types.Limits{
                DailyUploadLimit: 100,
            },
        }
    // ...
    }
}
```

### 自定义表名

```go
types.SetUserMembershipTableName("app_memberships")
types.SetLicenseActivationTableName("app_licenses")
types.SetUserUsageTableName("app_usage")
```

### 配置许可证密钥

```bash
export MEMBERSHIP_LICENSE_SECRET_KEY="your-super-secret-key"
```

## 📁 项目结构

```
go-membership/
├── membership/
│   ├── types/                 # 数据类型定义
│   │   ├── tier.go           # 等级和配置
│   │   ├── user_membership.go # 用户会员
│   │   ├── license.go        # 许可证
│   │   └── usage.go          # 使用量
│   ├── services/              # 业务服务
│   │   ├── permission_service.go # 权限服务
│   │   └── license_service.go    # 许可证服务
│   └── middleware/            # HTTP中间件
│       └── quota_middleware.go
├── examples/                  # 示例代码
│   ├── basic/                # 基础示例
│   └── with-gin/             # Gin集成示例
└── README.md
```

## 🧪 运行示例

### 基础示例

```bash
cd examples/basic
go run main.go
```

输出：
```
=== 示例 1: 创建会员 ===
✓ 创建会员: user-123, 等级: pro, 过期时间: 2025-12-31

=== 示例 2: 检查功能权限 ===
✓ 功能 auto_upload: 可用
✗ 功能 subtitle_translation: 不可用
✓ 功能 metadata_generation: 可用

=== 示例 3: 获取配额信息 ===
会员等级: pro (专业版)
每日限制: 50
今日已用: 0
剩余配额: 50
```

### Gin 示例

```bash
cd examples/with-gin
go run main.go
```

测试 API：

```bash
# 健康检查
curl http://localhost:8080/health

# 获取配额信息
curl -H "X-User-ID: user-123" http://localhost:8080/api/v1/membership/quota

# 检查功能权限
curl -H "X-User-ID: user-123" http://localhost:8080/api/v1/membership/features/auto_upload

# 视频处理（会消耗配额）
curl -X POST -H "X-User-ID: user-123" http://localhost:8080/api/v1/videos/process
```

## 🔧 高级用法

### Redis 缓存集成（可选）

```go
type CachedPermissionService struct {
    base  *services.PermissionService
    redis *redis.Client
}

func (s *CachedPermissionService) GetUserTier(ctx context.Context, userID string) (types.Tier, error) {
    // 尝试从缓存获取
    key := fmt.Sprintf("membership:tier:%s", userID)
    cached, err := s.redis.Get(ctx, key).Result()
    if err == nil {
        return types.Tier(cached), nil
    }

    // 缓存未命中，查询数据库
    tier, err := s.base.GetUserTier(ctx, userID)
    if err != nil {
        return tier, err
    }

    // 写入缓存（5分钟过期）
    s.redis.Set(ctx, key, string(tier), 5*time.Minute)
    return tier, nil
}
```

### 支付回调集成

```go
func HandlePaymentSuccess(ctx context.Context, userID, licenseKey string) error {
    // 支付成功后自动激活许可证
    return licenseSvc.ActivateLicense(ctx, userID, licenseKey)
}
```

## ❓ 常见问题

### Q: 如何添加新的会员等级？

A: 修改 `GetTierConfig` 函数，添加新的 case：

```go
case "premium":
    return TierConfig{
        Tier: "premium",
        Name: "高级版",
        // ...
    }
```

### Q: 如何更改每日限制？

A: 修改对应等级的 `DailyUploadLimit` 值：

```go
Limits: TierLimits{
    DailyUploadLimit: 100, // 修改为100
}
```

### Q: 许可证密钥泄露怎么办？

A: 立即更换 `MEMBERSHIP_LICENSE_SECRET_KEY` 环境变量，旧密钥生成的许可证将失效。

### Q: 如何支持多种数据库？

A: GORM 支持多种数据库，只需更改 driver 即可：

```go
// MySQL
gorm.Open(mysql.Open(dsn), &gorm.Config{})

// PostgreSQL
gorm.Open(postgres.Open(dsn), &gorm.Config{})

// SQLite
gorm.Open(sqlite.Open("file.db"), &gorm.Config{})
```

## 🤝 贡献

欢迎提交 Issue 和 Pull Request！

## 📄 许可证

MIT License

## 🙏 致谢

本项目从 [ytb2bili](https://github.com/Meilunova/ytb2bili) 项目中提取并独立化。

---

**Made with ❤️ by [Meilunova](https://github.com/Meilunova)**
