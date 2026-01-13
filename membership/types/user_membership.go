package types

import "time"

// UserMembership 用户会员信息
type UserMembership struct {
	UserID    string    `gorm:"type:varchar(64);primaryKey" json:"user_id"`
	Tier      Tier      `gorm:"type:varchar(32);not null;default:basic;index" json:"tier"`
	ExpiresAt time.Time `gorm:"type:datetime;index" json:"expires_at"`
	CreatedAt time.Time `gorm:"type:datetime;not null;autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"type:datetime;not null;autoUpdateTime" json:"updated_at"`
}

// TableName 指定表名（可通过环境变量覆盖）
func (UserMembership) TableName() string {
	return getUserMembershipTableName()
}

// GetEffectiveTier 获取有效等级（检查是否过期）
func (m *UserMembership) GetEffectiveTier() Tier {
	if m == nil {
		return TierBasic
	}
	// 如果 ExpiresAt 是零值，表示永久有效
	if m.ExpiresAt.IsZero() {
		return m.Tier
	}
	if time.Now().After(m.ExpiresAt) {
		return TierBasic
	}
	return m.Tier
}

// GetConfig 获取会员配置
func (m *UserMembership) GetConfig() TierConfig {
	tier := m.GetEffectiveTier()
	return GetTierConfig(tier)
}

// IsExpired 检查会员是否过期
func (m *UserMembership) IsExpired() bool {
	if m == nil || m.ExpiresAt.IsZero() {
		return false
	}
	return time.Now().After(m.ExpiresAt)
}

// 可配置的表名函数（可通过 SetTableName 函数修改）
var getUserMembershipTableName = func() string {
	return "user_memberships"
}

// SetUserMembershipTableName 设置用户会员表名
func SetUserMembershipTableName(name string) {
	getUserMembershipTableName = func() string {
		return name
	}
}
