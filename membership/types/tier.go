package types

// Tier 会员等级
type Tier string

const (
	TierBasic      Tier = "basic"
	TierPro        Tier = "pro"
	TierEnterprise Tier = "enterprise"
)

// TierConfig 会员等级配置
type TierConfig struct {
	Tier     Tier         `json:"tier"`
	Name     string       `json:"name"`
	Features TierFeatures `json:"features"`
	Limits   TierLimits   `json:"limits"`
}

// TierFeatures 功能特性开关
type TierFeatures struct {
	AutoUpload          bool `json:"auto_upload"`          // 自动上传
	SubtitleTranslation bool `json:"subtitle_translation"` // 字幕翻译
	MetadataGeneration  bool `json:"metadata_generation"`  // 元数据生成
	CustomTemplates     bool `json:"custom_templates"`     // 自定义模板
	PrioritySupport     bool `json:"priority_support"`     // 优先支持
}

// TierLimits 限制配置
type TierLimits struct {
	MaxConcurrentTasks int   `json:"max_concurrent_tasks"` // 最大并发任务数
	DailyUploadLimit   int   `json:"daily_upload_limit"`   // 每日上传限制 (0=无限制)
	MaxVideoDuration   int   `json:"max_video_duration"`   // 最大视频时长 (分钟, 0=无限制)
	StorageLimit       int64 `json:"storage_limit"`        // 存储空间限制 (MB, 0=无限制)
}

// GetTierConfig 获取指定等级的配置
// 可通过覆盖此函数来定制会员等级配置
var GetTierConfig = func(tier Tier) TierConfig {
	switch tier {
	case TierBasic:
		return TierConfig{
			Tier: TierBasic,
			Name: "基础版",
			Features: TierFeatures{
				AutoUpload:          true,
				SubtitleTranslation: false,
				MetadataGeneration:  false,
				CustomTemplates:     false,
				PrioritySupport:     false,
			},
			Limits: TierLimits{
				MaxConcurrentTasks: 2,
				DailyUploadLimit:   10,
				MaxVideoDuration:   60,
				StorageLimit:       10240, // 10GB
			},
		}
	case TierPro:
		return TierConfig{
			Tier: TierPro,
			Name: "专业版",
			Features: TierFeatures{
				AutoUpload:          true,
				SubtitleTranslation: false,
				MetadataGeneration:  true,
				CustomTemplates:     true,
				PrioritySupport:     true,
			},
			Limits: TierLimits{
				MaxConcurrentTasks: 5,
				DailyUploadLimit:   50,
				MaxVideoDuration:   180,
				StorageLimit:       51200, // 50GB
			},
		}
	case TierEnterprise:
		return TierConfig{
			Tier: TierEnterprise,
			Name: "企业版",
			Features: TierFeatures{
				AutoUpload:          true,
				SubtitleTranslation: true,
				MetadataGeneration:  true,
				CustomTemplates:     true,
				PrioritySupport:     true,
			},
			Limits: TierLimits{
				MaxConcurrentTasks: 10,
				DailyUploadLimit:   0, // 无限制
				MaxVideoDuration:   0, // 无限制
				StorageLimit:       0, // 无限制
			},
		}
	default: // Basic (default tier)
		return TierConfig{
			Tier: TierBasic,
			Name: "基础版",
			Features: TierFeatures{
				AutoUpload:          true,
				SubtitleTranslation: false,
				MetadataGeneration:  false,
				CustomTemplates:     false,
				PrioritySupport:     false,
			},
			Limits: TierLimits{
				MaxConcurrentTasks: 2,
				DailyUploadLimit:   10,
				MaxVideoDuration:   60,
				StorageLimit:       10240, // 10GB
			},
		}
	}
}
