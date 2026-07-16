package repository

import (
	"bakery-backend/internal/models"

	"gorm.io/gorm"
)

// NotificationRepo 预警通知渠道配置的数据访问。
type NotificationRepo struct {
	DB *gorm.DB
}

func NewNotificationRepo(db *gorm.DB) *NotificationRepo { return &NotificationRepo{DB: db} }

func (r *NotificationRepo) List() ([]models.NotificationConfig, error) {
	var list []models.NotificationConfig
	err := r.DB.Order("id DESC").Find(&list).Error
	return list, err
}

func (r *NotificationRepo) ListEnabled() ([]models.NotificationConfig, error) {
	var list []models.NotificationConfig
	err := r.DB.Where("enabled = ?", true).Order("id DESC").Find(&list).Error
	return list, err
}

func (r *NotificationRepo) Create(c *models.NotificationConfig) error { return r.DB.Create(c).Error }
func (r *NotificationRepo) Save(c *models.NotificationConfig) error   { return r.DB.Save(c).Error }

func (r *NotificationRepo) Find(id uint) (*models.NotificationConfig, error) {
	var c models.NotificationConfig
	if err := r.DB.First(&c, id).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

// Delete 软删除（遵循团队统一软删除约定，可恢复）。
func (r *NotificationRepo) Delete(id uint) error {
	return r.DB.Delete(&models.NotificationConfig{}, id).Error
}
