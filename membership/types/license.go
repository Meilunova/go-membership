package types

import "time"

// LicenseActivation 许可证激活记录
type LicenseActivation struct {
	ID          int64      `gorm:"primaryKey;autoIncrement" json:"id"`
	LicenseKey  string     `gorm:"type:varchar(64);uniqueIndex;not null" json:"license_key"`
	UserID      string     `gorm:"type:varchar(64);index;not null" json:"user_id"`
	Tier        Tier       `gorm:"type:varchar(32);not null" json:"tier"`
	Plan        string     `gorm:"type:varchar(32);not null" json:"plan"`
	ExpiresAt   *time.Time `gorm:"type:datetime" json:"expires_at,omitempty"`
	ActivatedAt time.Time  `gorm:"type:datetime;not null" json:"activated_at"`
	CreatedAt   time.Time  `gorm:"type:datetime;not null;autoCreateTime" json:"created_at"`
}

// TableName 指定表名
func (LicenseActivation) TableName() string {
	return getLicenseActivationTableName()
}

// IsExpired 检查许可证是否过期
func (l *LicenseActivation) IsExpired() bool {
	if l == nil || l.ExpiresAt == nil || l.ExpiresAt.IsZero() {
		return false
	}
	return time.Now().After(*l.ExpiresAt)
}

// IsValid 检查许可证是否有效（未过期）
func (l *LicenseActivation) IsValid() bool {
	return !l.IsExpired()
}

// 可配置的表名函数
var getLicenseActivationTableName = func() string {
	return "license_activations"
}

// SetLicenseActivationTableName 设置许可证激活记录表名
func SetLicenseActivationTableName(name string) {
	getLicenseActivationTableName = func() string {
		return name
	}
}
