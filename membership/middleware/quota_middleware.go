package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/meilunova/go-membership/membership/services"
)

// QuotaCheckMiddleware 配额检查中间件
// 用法：r.Use(middleware.QuotaCheckMiddleware(permissionService))
func QuotaCheckMiddleware(svc *services.PermissionService) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从认证中间件获取用户ID（假设已设置）
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    401,
				"message": "未登录",
			})
			c.Abort()
			return
		}

		userIDStr, ok := userID.(string)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    401,
				"message": "无效的用户ID",
			})
			c.Abort()
			return
		}

		// 检查配额
		canProcess, reason, err := svc.CheckQuota(c.Request.Context(), userIDStr)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"code":    500,
				"message": "检查配额失败",
			})
			c.Abort()
			return
		}

		if !canProcess {
			c.JSON(http.StatusForbidden, gin.H{
				"code":    403,
				"message": reason,
				"data": gin.H{
					"need_upgrade": true,
				},
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// FeatureCheckMiddleware 功能特性检查中间件
// 用法：r.Use(middleware.FeatureCheckMiddleware(permissionService, "auto_upload"))
func FeatureCheckMiddleware(svc *services.PermissionService, feature string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从认证中间件获取用户ID
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    401,
				"message": "未登录",
			})
			c.Abort()
			return
		}

		userIDStr, ok := userID.(string)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    401,
				"message": "无效的用户ID",
			})
			c.Abort()
			return
		}

		// 检查功能权限
		canUse, reason, err := svc.CanUseFeature(c.Request.Context(), userIDStr, feature)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"code":    500,
				"message": "检查功能权限失败",
			})
			c.Abort()
			return
		}

		if !canUse {
			c.JSON(http.StatusForbidden, gin.H{
				"code":    403,
				"message": reason,
				"data": gin.H{
					"feature":      feature,
					"need_upgrade": true,
				},
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// TierMiddleware 会员等级检查中间件
// minimumTier: 最低要求的等级 ("basic", "pro", "enterprise")
// 用法：r.Use(middleware.TierMiddleware(permissionService, "pro"))
func TierMiddleware(svc *services.PermissionService, minimumTier string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从认证中间件获取用户ID
		userID, exists := c.Get("user_id")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    401,
				"message": "未登录",
			})
			c.Abort()
			return
		}

		userIDStr, ok := userID.(string)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    401,
				"message": "无效的用户ID",
			})
			c.Abort()
			return
		}

		// 获取用户等级
		userTier, err := svc.GetUserTier(c.Request.Context(), userIDStr)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"code":    500,
				"message": "获取会员等级失败",
			})
			c.Abort()
			return
		}

		// 检查等级是否满足要求
		tierRank := map[string]int{
			"basic":      1,
			"pro":        2,
			"enterprise": 3,
		}

		userTierRank := tierRank[string(userTier)]
		requiredRank := tierRank[minimumTier]

		if userTierRank < requiredRank {
			c.JSON(http.StatusForbidden, gin.H{
				"code":    403,
				"message": "此功能需要 " + minimumTier + " 等级或更高",
				"data": gin.H{
					"current_tier":    userTier,
					"required_tier":   minimumTier,
					"need_upgrade":    true,
				},
			})
			c.Abort()
			return
		}

		// 将用户等级存储到上下文中
		c.Set("user_tier", userTier)
		c.Next()
	}
}
