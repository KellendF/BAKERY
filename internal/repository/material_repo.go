package repository

import (
	"time"

	"bakery-backend/internal/models"

	"gorm.io/gorm"
)

// MaterialRepo 聚合原料、库存余额、出入库批次、盘点四类数据访问。
type MaterialRepo struct {
	DB *gorm.DB
}

func NewMaterialRepo(db *gorm.DB) *MaterialRepo { return &MaterialRepo{DB: db} }

// ---------- 原料 ----------
func (r *MaterialRepo) CreateMaterial(m *models.Material) error { return r.DB.Create(m).Error }
func (r *MaterialRepo) SaveMaterial(m *models.Material) error   { return r.DB.Save(m).Error }
func (r *MaterialRepo) FindMaterial(id uint) (*models.Material, error) {
	var m models.Material
	if err := r.DB.First(&m, id).Error; err != nil {
		return nil, err
	}
	return &m, nil
}
func (r *MaterialRepo) ListMaterials(page, pageSize int, keyword string) ([]models.Material, int64, error) {
	var list []models.Material
	var total int64
	q := r.DB.Model(&models.Material{})
	if keyword != "" {
		q = q.Where("name LIKE ? OR code LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := q.Scopes(Paginate(page, pageSize)).Order("id DESC").Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// ---------- 库存余额 ----------
func (r *MaterialRepo) GetInventory(materialID uint) (*models.Inventory, error) {
	var inv models.Inventory
	err := r.DB.Where("material_id = ?", materialID).First(&inv).Error
	if err == gorm.ErrRecordNotFound {
		return &models.Inventory{MaterialID: materialID, Quantity: 0}, nil
	}
	if err != nil {
		return nil, err
	}
	return &inv, nil
}
func (r *MaterialRepo) SaveInventory(inv *models.Inventory) error { return r.DB.Save(inv).Error }

// ---------- 入库批次（FIFO 用）----------
func (r *MaterialRepo) CreateStockIn(s *models.StockIn) error { return r.DB.Create(s).Error }
func (r *MaterialRepo) SaveStockIn(s *models.StockIn) error   { return r.DB.Save(s).Error }

// StockInBatchesForMaterial 取某原料剩余量>0 的批次，按过期日升序（先到期先用）。
func (r *MaterialRepo) StockInBatchesForMaterial(materialID uint) ([]models.StockIn, error) {
	var list []models.StockIn
	err := r.DB.Where("material_id = ? AND remaining > 0", materialID).
		Order("expiry_date ASC, production_date ASC, id ASC").Find(&list).Error
	return list, err
}

// ExpiringBatches 取剩余量>0 且在 N 天内过期的批次，用于保质期提醒。
// 注意：截止时间用 Go 计算后作为参数传入，避免依赖 MySQL 的 DATE_ADD/NOW()，
// 从而兼容 SQLite（纯 SQL 跨库差异是团队曾踩过的坑）。
func (r *MaterialRepo) ExpiringBatches(withinDays int) ([]models.StockIn, error) {
	var list []models.StockIn
	cutoff := time.Now().AddDate(0, 0, withinDays)
	err := r.DB.Where("remaining > 0 AND expiry_date IS NOT NULL AND expiry_date <= ?", cutoff).
		Order("expiry_date ASC").Find(&list).Error
	return list, err
}

// LowStockMaterials 取当前库存低于安全库存阈值（且阈值>0）的原料。
func (r *MaterialRepo) LowStockMaterials() ([]models.Material, error) {
	var mats []models.Material
	err := r.DB.
		Joins("JOIN inventories i ON i.material_id = materials.id").
		Where("materials.safety_stock > 0 AND i.quantity < materials.safety_stock").
		Find(&mats).Error
	return mats, err
}

// ---------- 出库 / 盘点 ----------
func (r *MaterialRepo) CreateStockOut(s *models.StockOut) error    { return r.DB.Create(s).Error }
func (r *MaterialRepo) CreateStockCheck(s *models.StockCheck) error { return r.DB.Create(s).Error }

// ListStockIns / ListStockOuts 用于查询与审计。
func (r *MaterialRepo) ListStockIns(materialID uint, page, pageSize int) ([]models.StockIn, int64, error) {
	var list []models.StockIn
	var total int64
	q := r.DB.Model(&models.StockIn{})
	if materialID > 0 {
		q = q.Where("material_id = ?", materialID)
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := q.Scopes(Paginate(page, pageSize)).Order("id DESC").Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}
func (r *MaterialRepo) ListStockOuts(materialID uint, page, pageSize int) ([]models.StockOut, int64, error) {
	var list []models.StockOut
	var total int64
	q := r.DB.Model(&models.StockOut{})
	if materialID > 0 {
		q = q.Where("material_id = ?", materialID)
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := q.Scopes(Paginate(page, pageSize)).Order("id DESC").Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}
