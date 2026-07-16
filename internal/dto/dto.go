package dto

import "time"

// 说明：DTO = Data Transfer Object，是「服务层计算结果」与「前端展示」之间的契约。
// 团队约定：handler 只负责收参/鉴权/调 service；service 只负责业务规则与拼装 DTO；
// 绝不让前端直接消费数据库模型（避免暴露内部字段、便于演进）。

// ---------- 通知配置（系统配置 / 预警推送）----------
type NotificationConfigDTO struct {
	ID                uint      `json:"id"`
	Channel           string    `json:"channel"`           // dingtalk / serverchan
	Name              string    `json:"name"`
	Webhook           string    `json:"webhook"`
	Enabled           bool      `json:"enabled"`
	NotifySafetyStock bool      `json:"notifySafetyStock"`
	NotifyExpiry      bool      `json:"notifyExpiry"`
	AtMobiles         []string  `json:"atMobiles"`         // 推送时 @ 的群成员手机号（仅钉钉有效）
	CreatedAt         time.Time `json:"createdAt"`
	UpdatedAt         time.Time `json:"updatedAt"`
}

// ---------- 系统设置 ----------
// SystemSettingsDTO 当前系统级设置的聚合视图，前端据此渲染「自动预警推送」等开关。
type SystemSettingsDTO struct {
	AutoPushEnabled bool     `json:"autoPushEnabled"` // 是否启用每日定时自动推送
	AutoPushTimes   []string `json:"autoPushTimes"`   // 每日推送时间点，格式 "HH:mm"，可多个
}

// SystemSettingsReq 更新系统设置的入参。
type SystemSettingsReq struct {
	AutoPushEnabled bool     `json:"autoPushEnabled"`
	AutoPushTimes   []string `json:"autoPushTimes"`
}

// NotificationConfigReq 新增/更新通知配置请求。
type NotificationConfigReq struct {
	Channel           string   `json:"channel" binding:"required,oneof=dingtalk serverchan"`
	Name              string   `json:"name" binding:"required"`
	Webhook           string   `json:"webhook" binding:"required"`
	Secret            string   `json:"secret"` // 钉钉加签密钥（可选，更新时留空表示保持不变）
	Enabled           bool     `json:"enabled"`
	NotifySafetyStock bool     `json:"notifySafetyStock"`
	NotifyExpiry      bool     `json:"notifyExpiry"`
	AtMobiles         []string `json:"atMobiles"` // 推送时 @ 的群成员手机号（仅钉钉有效，可空）
}

// NotifyResult 一键推送预警的汇总结果。
type NotifyResult struct {
	Sent        int      `json:"sent"`        // 成功推送的渠道数
	Failed      int      `json:"failed"`      // 失败的渠道数
	SafetyCount int      `json:"safetyCount"` // 安全库存预警项数量
	ExpiryCount int      `json:"expiryCount"` // 保质期提醒项数量
	Details     []string `json:"details"`     // 各渠道推送明细
}

// InventoryAlertItem 安全库存预警项
type InventoryAlertItem struct {
	MaterialID   uint    `json:"materialId"`
	MaterialCode string  `json:"materialCode"`
	MaterialName string  `json:"materialName"`
	Unit         string  `json:"unit"`
	CurrentQty   float64 `json:"currentQty"`
	SafetyStock  float64 `json:"safetyStock"`
	Gap          float64 `json:"gap"` // 距离安全线还差多少
}

// ExpiryItem 保质期提醒项
type ExpiryItem struct {
	BatchNo      string  `json:"batchNo"`
	MaterialID   uint    `json:"materialId"`
	MaterialName string  `json:"materialName"`
	Remaining    float64 `json:"remaining"`
	ExpiryDate   string  `json:"expiryDate"`
	DaysLeft     int     `json:"daysLeft"` // 距今天数（负数=已过期）
}

// RecipeCostItem 配方单条原料成本
type RecipeCostItem struct {
	MaterialID   uint    `json:"materialId"`
	MaterialName string  `json:"materialName"`
	Quantity     float64 `json:"quantity"`
	Unit         string  `json:"unit"`
	UnitCost     float64 `json:"unitCost"`
	SubTotal     float64 `json:"subTotal"`
}

// RecipeCostDTO 配方成本核算结果
type RecipeCostDTO struct {
	RecipeID    uint             `json:"recipeId"`
	RecipeName  string           `json:"recipeName"`
	Yield       float64          `json:"yield"`
	Unit        string           `json:"unit"`
	TotalCost   float64          `json:"totalCost"`
	CostPerUnit float64          `json:"costPerUnit"`
	Items       []RecipeCostItem `json:"items"`
}

// ImportColumn 导入预览中的源列信息
type ImportColumn struct {
	SourceHeader string `json:"sourceHeader"` // 文件里的列名
	Sample       string `json:"sample"`       // 样例值
}

// ImportFieldOption 可映射到的目标字段
type ImportFieldOption struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}

// ImportPreview 导入预览结果（列、样例、可映射目标）
type ImportPreview struct {
	Columns []ImportColumn       `json:"columns"`
	Rows    []map[string]string  `json:"rows"`   // 前 10 行原始数据
	Targets []ImportFieldOption  `json:"targets"` // 可选目标字段
}

// InventoryView 库存一览（原料 + 实时库存 + 预警标记），用于库存页表格。
type InventoryView struct {
	MaterialID   uint    `json:"materialId"`
	MaterialCode string  `json:"materialCode"`
	MaterialName string  `json:"materialName"`
	Category     string  `json:"category"`
	Unit         string  `json:"unit"`
	Quantity     float64 `json:"quantity"`
	SafetyStock  float64 `json:"safetyStock"`
	CostPrice    float64 `json:"costPrice"`
	LowStock     bool    `json:"lowStock"`     // 是否低于安全库存
	ExpiringSoon bool    `json:"expiringSoon"` // 是否有批次临近/已过保质期
}

// ImportResult 导入执行结果
type ImportResult struct {
	Imported int      `json:"imported"` // 成功写入行数
	Skipped  int      `json:"skipped"`  // 跳过（缺字段/格式错）行数
	Errors   []string `json:"errors"`  // 错误明细
}
