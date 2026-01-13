package types

import (
	"context"
	"time"
)

// PermissionChecker 权限检查接口
type PermissionChecker interface {
	// CanUseFeature 检查用户是否可以使用特定功能
	CanUseFeature(ctx context.Context, userID string, feature string) (bool, string, error)

	// GetUserTier 获取用户等级
	GetUserTier(ctx context.Context, userID string) (Tier, error)

	// GetMaxConcurrentTasks 获取最大并发任务数
	GetMaxConcurrentTasks(ctx context.Context, userID string) (int, error)

	// GetQuotaInfo 获取配额信息
	GetQuotaInfo(ctx context.Context, userID string) (*QuotaInfo, error)
}

// QuotaManager 配额管理接口
type QuotaManager interface {
	// GetQuotaInfo 获取配额信息
	GetQuotaInfo(ctx context.Context, userID string) (*QuotaInfo, error)

	// ConsumeQuota 消耗配额
	ConsumeQuota(ctx context.Context, userID string) error

	// CheckQuota 检查配额是否足够
	CheckQuota(ctx context.Context, userID string) (bool, string, error)

	// GetDailyUsage 获取今日使用量
	GetDailyUsage(ctx context.Context, userID string, usageType string) (int64, error)

	// IncrDailyUsage 增加今日使用量
	IncrDailyUsage(ctx context.Context, userID string, usageType string, delta int64) error
}

// LicenseManager 许可证管理接口
type LicenseManager interface {
	// GenerateLicense 生成许可证
	GenerateLicense(tier Tier, plan string, expiresAt *time.Time, permCode string) (string, error)

	// VerifyLicense 验证许可证
	VerifyLicense(key string) (*LicenseInfo, error)

	// ActivateLicense 激活许可证
	ActivateLicense(ctx context.Context, userID, licenseKey string) error

	// GetUserLicenses 获取用户的所有许可证
	GetUserLicenses(ctx context.Context, userID string) ([]LicenseActivation, error)
}

// LicenseInfo 许可证信息
type LicenseInfo struct {
	LicenseKey string     `json:"license_key"`
	Tier       Tier       `json:"tier"`
	Plan       string     `json:"plan"`
	PermCode   string     `json:"perm_code"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"`
	IsExpired  bool       `json:"is_expired"`
	IsValid    bool       `json:"is_valid"`
}
