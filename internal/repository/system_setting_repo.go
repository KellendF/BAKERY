package repository

import (
	"strconv"

	"bakery-backend/internal/models"

	"gorm.io/gorm"
)

// SystemSettingRepo 通用系统设置（K/V）的读写。
// 团队约定：以 key 为主键做 upsert；未命中返回空值，由调用方决定默认值。
type SystemSettingRepo struct {
	DB *gorm.DB
}

func NewSystemSettingRepo(db *gorm.DB) *SystemSettingRepo {
	return &SystemSettingRepo{DB: db}
}

// Get 读取某个 key 的值；不存在时返回空字符串与 nil（由调用方决定默认值）。
func (r *SystemSettingRepo) Get(key string) (string, error) {
	var s models.SystemSetting
	err := r.DB.Where("key = ?", key).First(&s).Error
	if err == gorm.ErrRecordNotFound {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return s.Value, nil
}

// Set 写入（存在则更新，不存在则插入）。
func (r *SystemSettingRepo) Set(key, value string) error {
	var count int64
	if err := r.DB.Model(&models.SystemSetting{}).Where("key = ?", key).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return r.DB.Model(&models.SystemSetting{}).Where("key = ?", key).Update("value", value).Error
	}
	return r.DB.Create(&models.SystemSetting{Key: key, Value: value}).Error
}

// GetBool 读取布尔型设置，默认 false。
func (r *SystemSettingRepo) GetBool(key string) (bool, error) {
	v, err := r.Get(key)
	if err != nil {
		return false, err
	}
	if v == "" {
		return false, nil
	}
	return strconv.ParseBool(v)
}

// SetBool 写入布尔型设置。
func (r *SystemSettingRepo) SetBool(key string, value bool) error {
	return r.Set(key, strconv.FormatBool(value))
}
