package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/meilunova/go-membership/membership/services"
	"github.com/meilunova/go-membership/membership/types"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func main() {
	// 1. 初始化数据库（使用 SQLite 内存数据库）
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// 2. 自动迁移表结构
	if err := db.AutoMigrate(
		&types.UserMembership{},
		&types.LicenseActivation{},
		&types.UserUsage{},
	); err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	// 3. 初始化服务
	permissionSvc := services.NewPermissionService(db)
	licenseSvc := services.NewLicenseService(db)

	// ========================================
	// 示例 1: 创建会员
	// ========================================
	fmt.Println("=== 示例 1: 创建会员 ===")

	userID := "user-123"

	// 创建一个 Pro 级别会员
	membership := &types.UserMembership{
		UserID:    userID,
		Tier:      types.TierPro,
		ExpiresAt: parseDate("2027-12-31"),
	}
	if err := db.Create(membership).Error; err != nil {
		log.Fatal("Failed to create membership:", err)
	}

	fmt.Printf("✓ 创建会员: %s, 等级: %s, 过期时间: %s\n\n",
		membership.UserID, membership.Tier, membership.ExpiresAt.Format("2006-01-02"))

	// ========================================
	// 示例 2: 检查功能权限
	// ========================================
	fmt.Println("=== 示例 2: 检查功能权限 ===")

	features := []string{"auto_upload", "subtitle_translation", "metadata_generation"}
	for _, feature := range features {
		canUse, reason, err := permissionSvc.CanUseFeature(context.Background(), userID, feature)
		if err != nil {
			log.Printf("✗ 检查功能 %s 失败: %v\n", feature, err)
			continue
		}
		if canUse {
			fmt.Printf("✓ 功能 %s: 可用\n", feature)
		} else {
			fmt.Printf("✗ 功能 %s: 不可用 (%s)\n", feature, reason)
		}
	}
	fmt.Println()

	// ========================================
	// 示例 3: 获取配额信息
	// ========================================
	fmt.Println("=== 示例 3: 获取配额信息 ===")

	quota, err := permissionSvc.GetQuotaInfo(context.Background(), userID)
	if err != nil {
		log.Fatal("Failed to get quota info:", err)
	}

	fmt.Printf("会员等级: %s (%s)\n", quota.Tier, quota.TierName)
	fmt.Printf("每日限制: %d\n", quota.DailyLimit)
	fmt.Printf("今日已用: %d\n", quota.DailyUsed)
	fmt.Printf("剩余配额: %d\n", quota.DailyRemaining)
	fmt.Printf("无限制: %v\n", quota.IsUnlimited)
	fmt.Printf("会员有效: %v\n\n", quota.IsMembershipValid)

	// ========================================
	// 示例 4: 消耗配额
	// ========================================
	fmt.Println("=== 示例 4: 消耗配额 ===")

	for i := 1; i <= 5; i++ {
		if err := permissionSvc.ConsumeQuota(context.Background(), userID); err != nil {
			log.Printf("✗ 消耗配额失败: %v\n", err)
			continue
		}

		quota, _ := permissionSvc.GetQuotaInfo(context.Background(), userID)
		fmt.Printf("✓ 消耗配额成功，今日已用: %d/%d\n", quota.DailyUsed, quota.DailyLimit)
	}
	fmt.Println()

	// ========================================
	// 示例 5: 生成和验证许可证
	// ========================================
	fmt.Println("=== 示例 5: 生成和验证许可证 ===")

	// 生成一个 1 年期的 Pro 许可证
	expiresAt := parseDate("2027-12-31")
	licenseKey, err := licenseSvc.GenerateLicense(types.TierPro, "yearly", &expiresAt, "")
	if err != nil {
		log.Fatal("Failed to generate license:", err)
	}

	fmt.Printf("✓ 生成许可证: %s\n\n", licenseKey)

	// 验证许可证
	licenseInfo, err := licenseSvc.VerifyLicense(licenseKey)
	if err != nil {
		log.Fatal("Failed to verify license:", err)
	}

	fmt.Printf("许可证信息:\n")
	fmt.Printf("  等级: %s\n", licenseInfo.Tier)
	fmt.Printf("  套餐: %s\n", licenseInfo.Plan)
	fmt.Printf("  过期时间: %s\n", licenseInfo.ExpiresAt.Format("2006-01-02"))
	fmt.Printf("  是否有效: %v\n\n", licenseInfo.IsValid)

	// ========================================
	// 示例 6: 激活许可证
	// ========================================
	fmt.Println("=== 示例 6: 激活许可证 ===")

	newUserID := "user-456"
	if err := licenseSvc.ActivateLicense(context.Background(), newUserID, licenseKey); err != nil {
		log.Fatal("Failed to activate license:", err)
	}

	fmt.Printf("✓ 为用户 %s 激活许可证成功\n\n", newUserID)

	// 获取激活后的会员信息
	newMembership, err := permissionSvc.GetUserMembership(context.Background(), newUserID)
	if err != nil {
		log.Fatal("Failed to get membership:", err)
	}

	fmt.Printf("新用户会员信息:\n")
	fmt.Printf("  等级: %s\n", newMembership.Tier)
	fmt.Printf("  过期时间: %s\n", newMembership.ExpiresAt.Format("2006-01-02"))
	fmt.Printf("  是否有效: %v\n", !newMembership.IsExpired())
}

func parseDate(dateStr string) time.Time {
	t, _ := time.Parse("2006-01-02", dateStr)
	return t
}
