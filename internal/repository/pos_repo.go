package repository

import (
	"time"

	"bakery-backend/internal/models"

	"gorm.io/gorm"
)

// POSRepo POS 销售流水数据访问。导入模块会把清洗后的行写到这里。
type POSRepo struct {
	DB *gorm.DB
}

func NewPOSRepo(db *gorm.DB) *POSRepo { return &POSRepo{DB: db} }

// BatchCreate 批量写入，导入几千行时性能远好于逐条插入。
func (r *POSRepo) BatchCreate(rows []models.POSData) error {
	if len(rows) == 0 {
		return nil
	}
	return r.DB.Create(&rows).Error
}

// List 支持按关键词（商品名/订单号）、日期区间过滤。
func (r *POSRepo) List(page, pageSize int, keyword string, from, to *time.Time) ([]models.POSData, int64, error) {
	var list []models.POSData
	var total int64
	q := r.DB.Model(&models.POSData{})
	if keyword != "" {
		q = q.Where("product_name LIKE ? OR order_no LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	if from != nil {
		q = q.Where("sale_date >= ?", *from)
	}
	if to != nil {
		q = q.Where("sale_date <= ?", *to)
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := q.Scopes(Paginate(page, pageSize)).Order("sale_date DESC, id DESC").Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}
