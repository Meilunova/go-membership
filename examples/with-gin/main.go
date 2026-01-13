package main

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/meilunova/go-membership/membership/middleware"
	"github.com/meilunova/go-membership/membership/services"
	"github.com/meilunova/go-membership/membership/types"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func main() {
	// 1. 初始化数据库
	db, err := gorm.Open(sqlite.Open("membership.db"), &gorm.Config{})
	if err != nil {
		panic("Failed to connect to database: " + err.Error())
	}

	// 2. 自动迁移
	if err := db.AutoMigrate(
		&types.UserMembership{},
		&types.LicenseActivation{},
		&types.UserUsage{},
	); err != nil {
		panic("Failed to migrate database: " + err.Error())
	}

	// 3. 初始化服务
	permissionSvc := services.NewPermissionService(db)
	licenseSvc := services.NewLicenseService(db)

	// 4. 创建 Gin 路由
	r := gin.Default()

	// 健康检查（无需认证）
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
		})
	})

	// API 路由组
	api := r.Group("/api/v1")
	{
		// ========================================
		// 会员管理接口
		// ========================================
		membership := api.Group("/membership")
		{
			// 获取会员配额信息
			membership.GET("/quota", func(c *gin.Context) {
				userID := c.GetString("user_id")
				quota, err := permissionSvc.GetQuotaInfo(c.Request.Context(), userID)
				if err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{
						"code":    500,
						"message": "获取配额信息失败",
					})
					return
				}

				c.JSON(http.StatusOK, gin.H{
					"code":    200,
					"message": "success",
					"data":    quota,
				})
			})

			// 检查功能权限
			membership.GET("/features/:feature", func(c *gin.Context) {
				userID := c.GetString("user_id")
				feature := c.Param("feature")

				canUse, reason, err := permissionSvc.CanUseFeature(c.Request.Context(), userID, feature)
				if err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{
						"code":    500,
						"message": "检查功能权限失败",
					})
					return
				}

				c.JSON(http.StatusOK, gin.H{
					"code":    200,
					"message": "success",
					"data": gin.H{
						"feature":  feature,
						"allowed":  canUse,
						"reason":   reason,
					},
				})
			})

			// 激活许可证
			membership.POST("/activate", func(c *gin.Context) {
				userID := c.GetString("user_id")

				var req struct {
					LicenseKey string `json:"license_key" binding:"required"`
				}
				if err := c.ShouldBindJSON(&req); err != nil {
					c.JSON(http.StatusBadRequest, gin.H{
						"code":    400,
						"message": "参数错误",
					})
					return
				}

				if err := licenseSvc.ActivateLicense(c.Request.Context(), userID, req.LicenseKey); err != nil {
					c.JSON(http.StatusBadRequest, gin.H{
						"code":    400,
						"message": err.Error(),
					})
					return
				}

				membership, _ := permissionSvc.GetUserMembership(c.Request.Context(), userID)
				c.JSON(http.StatusOK, gin.H{
					"code":    200,
					"message": "激活成功",
					"data":    membership,
				})
			})
		}

		// ========================================
		// 视频处理接口（需要配额检查）
		// ========================================
		videos := api.Group("/videos")
		videos.Use(mockAuthMiddleware()) // 模拟认证中间件
		videos.Use(middleware.QuotaCheckMiddleware(permissionSvc)) // 配额检查中间件
		{
			videos.POST("/process", func(c *gin.Context) {
				userID := c.GetString("user_id")

				// 消耗配额
				if err := permissionSvc.ConsumeQuota(c.Request.Context(), userID); err != nil {
					c.JSON(http.StatusInternalServerError, gin.H{
						"code":    500,
						"message": "消耗配额失败",
					})
					return
				}

				c.JSON(http.StatusOK, gin.H{
					"code":    200,
					"message": "视频处理成功",
					"data": gin.H{
						"user_id": userID,
					},
				})
			})
		}

		// ========================================
		// 高级功能接口（需要 Pro 等级）
		// ========================================
		advanced := api.Group("/advanced")
		advanced.Use(mockAuthMiddleware())
		advanced.Use(middleware.TierMiddleware(permissionSvc, "pro")) // Pro 等级检查
		{
			advanced.GET("/metadata", func(c *gin.Context) {
				c.JSON(http.StatusOK, gin.H{
					"code":    200,
					"message": "AI 元数据生成功能",
				})
			})
		}

		// ========================================
		// 字幕翻译接口（需要 Enterprise 等级）
		// ========================================
		subtitle := api.Group("/subtitle")
		subtitle.Use(mockAuthMiddleware())
		subtitle.Use(middleware.FeatureCheckMiddleware(permissionSvc, "subtitle_translation"))
		{
			subtitle.POST("/translate", func(c *gin.Context) {
				c.JSON(http.StatusOK, gin.H{
					"code":    200,
					"message": "字幕翻译功能",
				})
			})
		}
	}

	// 启动服务器
	r.Run(":8080")
}

// mockAuthMiddleware 模拟认证中间件
// 实际应用中应该替换为真实的 JWT 认证中间件
func mockAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从 Header 获取用户 ID（仅用于演示）
		userID := c.GetHeader("X-User-ID")
		if userID == "" {
			userID = "default-user" // 默认用户
		}

		// 设置到上下文中
		c.Set("user_id", userID)

		// 如果用户不存在，创建一个基础版会员
		db, _ := c.Get("db")
		if dbInstance, ok := db.(*gorm.DB); ok {
			var membership types.UserMembership
			if err := dbInstance.Where("user_id = ?", userID).First(&membership).Error; err != nil {
				// 创建默认会员
				membership = types.UserMembership{
					UserID:    userID,
					Tier:      types.TierBasic,
					ExpiresAt: time.Now().AddDate(0, 1, 0), // 1个月后过期
				}
				dbInstance.Create(&membership)
			}
		}

		c.Next()
	}
}
