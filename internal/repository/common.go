package repository

import (
	"gorm.io/gorm"
)

// Paginate 是一个 GORM scope，统一处理分页，避免各处手写 offset/limit。
// 团队约定：page 从 1 开始；pageSize 超过 200 会被夹回，防止一次拉爆内存。
func Paginate(page, pageSize int) func(db *gorm.DB) *gorm.DB {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 200 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize
	return func(db *gorm.DB) *gorm.DB {
		return db.Offset(offset).Limit(pageSize)
	}
}
