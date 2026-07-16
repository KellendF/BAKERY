package repository

import (
	"bakery-backend/internal/models"

	"gorm.io/gorm"
)

// UserRepo 用户数据访问。仅做 CRUD 与按条件查询，不含业务规则。
type UserRepo struct {
	DB *gorm.DB
}

func NewUserRepo(db *gorm.DB) *UserRepo { return &UserRepo{DB: db} }

func (r *UserRepo) Create(u *models.User) error        { return r.DB.Create(u).Error }
func (r *UserRepo) Save(u *models.User) error          { return r.DB.Save(u).Error }
func (r *UserRepo) FindByID(id uint) (*models.User, error) {
	var u models.User
	if err := r.DB.First(&u, id).Error; err != nil {
		return nil, err
	}
	return &u, nil
}
func (r *UserRepo) FindByUsername(username string) (*models.User, error) {
	var u models.User
	if err := r.DB.Where("username = ?", username).First(&u).Error; err != nil {
		return nil, err
	}
	return &u, nil
}
func (r *UserRepo) List(page, pageSize int) ([]models.User, int64, error) {
	var list []models.User
	var total int64
	if err := r.DB.Model(&models.User{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := r.DB.Scopes(Paginate(page, pageSize)).Order("id DESC").Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}
