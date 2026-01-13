package types

import "time"

// UserUsage 用户用量统计
type UserUsage struct {
	UserID    string    `gorm:"primaryKey;type:varchar(32)" json:"user_id"`
	Date      string    `gorm:"primaryKey;type:varchar(10);index" json:"date"` // YYYY-MM-DD
	UsageType string    `gorm:"primaryKey;type:varchar(32)" json:"usage_type"` // upload, api_call, etc.
	Amount    int64     `gorm:"type:bigint" json:"amount"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

// TableName 指定表名
func (UserUsage) TableName() string {
	return getUserUsageTableName()
}

// 可配置的表名函数
var getUserUsageTableName = func() string {
	return "user_usages"
}

// SetUserUsageTableName 设置用户用量统计表名
func SetUserUsageTableName(name string) {
	getUserUsageTableName = func() string {
		return name
	}
}

// QuotaInfo 配额信息
type QuotaInfo struct {
	UserID             string    `json:"user_id"`
	Tier               Tier      `json:"tier"`
	TierName           string    `json:"tier_name"`
	DailyLimit         int       `json:"daily_limit"`
	DailyUsed          int       `json:"daily_used"`
	DailyRemaining     int       `json:"daily_remaining"`
	IsUnlimited        bool      `json:"is_unlimited"`
	MembershipExpireAt time.Time `json:"membership_expire_at"`
	IsMembershipValid  bool      `json:"is_membership_valid"`
}
