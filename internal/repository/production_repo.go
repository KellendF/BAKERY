package repository

import (
	"bakery-backend/internal/models"

	"gorm.io/gorm"
)

// ProductionRepo 生产计划数据访问。
type ProductionRepo struct {
	DB *gorm.DB
}

func NewProductionRepo(db *gorm.DB) *ProductionRepo { return &ProductionRepo{DB: db} }

func (r *ProductionRepo) Create(p *models.ProductionPlan) error { return r.DB.Create(p).Error }
func (r *ProductionRepo) Save(p *models.ProductionPlan) error   { return r.DB.Save(p).Error }
func (r *ProductionRepo) Find(id uint) (*models.ProductionPlan, error) {
	var p models.ProductionPlan
	if err := r.DB.First(&p, id).Error; err != nil {
		return nil, err
	}
	return &p, nil
}
func (r *ProductionRepo) List(page, pageSize int, status string) ([]models.ProductionPlan, int64, error) {
	var list []models.ProductionPlan
	var total int64
	q := r.DB.Model(&models.ProductionPlan{})
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := q.Scopes(Paginate(page, pageSize)).Order("plan_date DESC, id DESC").Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}
