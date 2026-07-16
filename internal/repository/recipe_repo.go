package repository

import (
	"bakery-backend/internal/models"

	"gorm.io/gorm"
)

// RecipeRepo 聚合成品、配方、配方原料明细的数据访问。
type RecipeRepo struct {
	DB *gorm.DB
}

func NewRecipeRepo(db *gorm.DB) *RecipeRepo { return &RecipeRepo{DB: db} }

// ---------- 成品 ----------
func (r *RecipeRepo) CreateProduct(p *models.Product) error { return r.DB.Create(p).Error }
func (r *RecipeRepo) SaveProduct(p *models.Product) error   { return r.DB.Save(p).Error }
func (r *RecipeRepo) FindProduct(id uint) (*models.Product, error) {
	var p models.Product
	if err := r.DB.First(&p, id).Error; err != nil {
		return nil, err
	}
	return &p, nil
}
func (r *RecipeRepo) ListProducts(page, pageSize int, keyword string) ([]models.Product, int64, error) {
	var list []models.Product
	var total int64
	q := r.DB.Model(&models.Product{})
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

// ---------- 配方 ----------
func (r *RecipeRepo) CreateRecipe(rc *models.Recipe) error { return r.DB.Create(rc).Error }
func (r *RecipeRepo) SaveRecipe(rc *models.Recipe) error   { return r.DB.Save(rc).Error }
func (r *RecipeRepo) FindRecipe(id uint) (*models.Recipe, error) {
	var rc models.Recipe
	if err := r.DB.First(&rc, id).Error; err != nil {
		return nil, err
	}
	return &rc, nil
}
func (r *RecipeRepo) ListRecipes(page, pageSize int) ([]models.Recipe, int64, error) {
	var list []models.Recipe
	var total int64
	if err := r.DB.Model(&models.Recipe{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := r.DB.Scopes(Paginate(page, pageSize)).Order("id DESC").Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

// ---------- 配方原料明细 ----------
func (r *RecipeRepo) CreateRecipeMaterial(rm *models.RecipeMaterial) error {
	return r.DB.Create(rm).Error
}
// ReplaceRecipeMaterials 先删后插，保证配方明细与提交内容一致（事务由 service 控制）。
func (r *RecipeRepo) ReplaceRecipeMaterials(recipeID uint, items []models.RecipeMaterial) error {
	return r.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("recipe_id = ?", recipeID).Delete(&models.RecipeMaterial{}).Error; err != nil {
			return err
		}
		if len(items) > 0 {
			if err := tx.Create(&items).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
func (r *RecipeRepo) FindRecipeMaterials(recipeID uint) ([]models.RecipeMaterial, error) {
	var list []models.RecipeMaterial
	err := r.DB.Where("recipe_id = ?", recipeID).Order("id ASC").Find(&list).Error
	return list, err
}
