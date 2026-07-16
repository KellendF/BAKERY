package models

import (
	"strings"
	"time"

	"gorm.io/gorm"
)

// BaseModel 所有表的公共字段。
// 团队约定：统一使用自增 ID + 软删除（DeletedAt），
// 这样误删数据可恢复，且查询默认过滤已删除行。
type BaseModel struct {
	ID        uint           `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time      `json:"createdAt"`
	UpdatedAt time.Time      `json:"updatedAt"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

// User 系统用户（用于登录与操作留痕）。
type User struct {
	BaseModel
	Username string `gorm:"size:64;uniqueIndex" json:"username"`
	Password string `gorm:"size:128" json:"-"` // bcrypt 哈希，绝不返回给前端
	Name     string `gorm:"size:64" json:"name"`
	Role     string `gorm:"size:32;default:staff" json:"role"` // admin / staff
	Status   int    `gorm:"default:1" json:"status"`           // 1 启用 0 禁用
}

// Material 原料（面粉、糖、奶油等）。成本核算与库存预警都依赖它。
type Material struct {
	BaseModel
	Code          string  `gorm:"size:64;uniqueIndex" json:"code"`
	Name          string  `gorm:"size:128;index" json:"name"`
	Category      string  `gorm:"size:64" json:"category"`
	Unit          string  `gorm:"size:16" json:"unit"`                    // kg / g / 个 / 袋
	Spec          string  `gorm:"size:128" json:"spec"`                  // 规格说明
	CostPrice     float64 `gorm:"type:real" json:"costPrice"`    // 单位成本（元/单位）
	SafetyStock   float64 `gorm:"type:real;default:0" json:"safetyStock"` // 安全库存阈值
	ShelfLifeDays int     `gorm:"default:0" json:"shelfLifeDays"`         // 保质期天数，0=不限制
	Supplier      string  `gorm:"size:128" json:"supplier"`
}

// Product 成品（面包、蛋糕等）。
type Product struct {
	BaseModel
	Code     string  `gorm:"size:64;uniqueIndex" json:"code"`
	Name     string  `gorm:"size:128;index" json:"name"`
	Category string  `gorm:"size:64" json:"category"`
	Price    float64 `gorm:"type:real" json:"price"` // 售价
}

// Inventory 原料的实时库存余额（按原料汇总一张表）。
type Inventory struct {
	BaseModel
	MaterialID uint    `gorm:"uniqueIndex" json:"materialId"`
	Quantity   float64 `gorm:"type:real;default:0" json:"quantity"`
}

// StockIn 入库批次。用 Remaining 做 FIFO 扣减，从而精确追踪保质期。
type StockIn struct {
	BaseModel
	MaterialID    uint       `gorm:"index" json:"materialId"`
	BatchNo       string     `gorm:"size:64;index" json:"batchNo"`
	Quantity      float64    `gorm:"type:real" json:"quantity"`  // 入库总量
	Remaining     float64    `gorm:"type:real" json:"remaining"` // 剩余量
	UnitCost      float64    `gorm:"type:real" json:"unitCost"`  // 单位成本
	ProductionDate *time.Time `json:"productionDate"`                     // 生产日期
	ExpiryDate    *time.Time `gorm:"index" json:"expiryDate"`             // 过期日期
	Operator      string     `gorm:"size:64" json:"operator"`
	Note          string     `gorm:"size:255" json:"note"`
}

// StockOut 出库记录（生产领用 / 报损 / 其他）。
type StockOut struct {
	BaseModel
	MaterialID   uint     `gorm:"index" json:"materialId"`
	Quantity     float64  `gorm:"type:real" json:"quantity"`
	Purpose      string   `gorm:"size:32" json:"purpose"` // produce / loss / other
	ProductionID *uint    `json:"productionId"`
	Operator     string   `gorm:"size:64" json:"operator"`
	Note         string   `gorm:"size:255" json:"note"`
}

// StockCheck 盘点记录。diff = 实际 - 系统，用于校正库存。
type StockCheck struct {
	BaseModel
	MaterialID uint      `gorm:"index" json:"materialId"`
	SystemQty  float64   `gorm:"type:real" json:"systemQty"`
	ActualQty  float64   `gorm:"type:real" json:"actualQty"`
	Diff       float64   `gorm:"type:real" json:"diff"`
	Operator   string    `gorm:"size:64" json:"operator"`
	Note       string    `gorm:"size:255" json:"note"`
	CheckedAt  time.Time `json:"checkedAt"`
}

// Recipe 产品配方（一张配方对应一个成品，含产出量）。
type Recipe struct {
	BaseModel
	ProductID uint    `gorm:"index" json:"productId"`
	Name      string  `gorm:"size:128" json:"name"`
	Yield     float64 `gorm:"type:real" json:"yield"` // 产出数量
	Unit      string  `gorm:"size:16" json:"unit"`             // 产出单位
	Note      string  `gorm:"size:255" json:"note"`
}

// RecipeMaterial 配方原料明细（一张配方包含多种原料及用量）。
type RecipeMaterial struct {
	BaseModel
	RecipeID   uint    `gorm:"index" json:"recipeId"`
	MaterialID uint    `gorm:"index" json:"materialId"`
	Quantity   float64 `gorm:"type:real" json:"quantity"` // 单份配方用量
}

// ProductionPlan 生产计划。
type ProductionPlan struct {
	BaseModel
	ProductID uint      `gorm:"index" json:"productId"`
	RecipeID  uint      `gorm:"index" json:"recipeId"`
	PlanQty   float64   `gorm:"type:real" json:"planQty"`
	PlanDate  time.Time `json:"planDate"`
	Status    string    `gorm:"size:16;default:planned" json:"status"` // planned/producing/done/cancelled
	Operator  string    `gorm:"size:64" json:"operator"`
	Note      string    `gorm:"size:255" json:"note"`
}

// POSData 从 POS 系统导入的销售流水。
type POSData struct {
	BaseModel
	SourceFile  string     `gorm:"size:128" json:"sourceFile"`
	OrderNo     string     `gorm:"size:64;index" json:"orderNo"`
	ProductName string     `gorm:"size:128;index" json:"productName"`
	Qty         float64    `gorm:"type:real" json:"qty"`
	Amount      float64    `gorm:"type:real" json:"amount"`
	SaleDate    *time.Time `gorm:"index" json:"saleDate"`
	ImportedAt  time.Time  `json:"importedAt"`
}

// NotificationConfig 预警通知渠道配置（系统配置模块）。
// 支持钉钉群机器人（dingtalk）与微信方糖 Server酱（serverchan）两种渠道，
// 可分别开关「安全库存预警」与「保质期提醒」两类推送。
type NotificationConfig struct {
	BaseModel
	Channel           string `gorm:"size:16;index" json:"channel"`          // dingtalk / serverchan
	Name              string `gorm:"size:128" json:"name"`                  // 配置名称（便于区分多个群）
	Webhook           string `gorm:"size:512" json:"webhook"`               // 钉钉机器人 webhook 或方糖 send URL
	Secret            string `gorm:"size:256" json:"-"`                     // 钉钉加签密钥，绝不返回前端
	Enabled           bool   `gorm:"default:true" json:"enabled"`          // 是否启用该渠道
	NotifySafetyStock bool   `gorm:"default:true" json:"notifySafetyStock"` // 推送安全库存预警
	NotifyExpiry      bool   `gorm:"default:true" json:"notifyExpiry"`      // 推送保质期提醒
	AtMobiles         string `gorm:"type:text" json:"-"`                     // 推送时 @ 的群成员手机号，逗号分隔（仅钉钉 text 消息有效）
}

// SystemSetting 通用系统设置（K/V 存储）。
// 用于存放系统级配置（如自动预警推送的开关与时间点），key 为主键，value 存字符串。
// 团队约定：新增系统开关优先复用此表，避免为每项孤立配置都建一张表。
type SystemSetting struct {
	Key   string `gorm:"primaryKey" json:"key"`
	Value string `gorm:"type:text" json:"value"`
}

// AtMobileList 解析逗号分隔的被 @ 手机号列表（钉钉 text 消息的 at.atMobiles）。
// 仅用于钉钉渠道；返回 nil 表示未配置。空串或纯空白项会被过滤。
func (c *NotificationConfig) AtMobileList() []string {
	if strings.TrimSpace(c.AtMobiles) == "" {
		return nil
	}
	parts := strings.Split(c.AtMobiles, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
