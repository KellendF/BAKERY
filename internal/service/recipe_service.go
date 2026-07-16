package service

import (
	"errors"

	"bakery-backend/internal/dto"
	"bakery-backend/internal/models"
	"bakery-backend/internal/repository"

	"gorm.io/gorm"
)

// RecipeService 配方模块：原料管理、成品管理、配方维护、成本核算。
type RecipeService struct {
	recipeRepo   *repository.RecipeRepo
	materialRepo *repository.MaterialRepo
}

func NewRecipeService(recipeRepo *repository.RecipeRepo, materialRepo *repository.MaterialRepo) *RecipeService {
	return &RecipeService{recipeRepo: recipeRepo, materialRepo: materialRepo}
}

// ---------- 请求结构 ----------
type MaterialReq struct {
	Code          string  `json:"code" binding:"required"`
	Name          string  `json:"name" binding:"required"`
	Category      string  `json:"category"`
	Unit          string  `json:"unit"`
	Spec          string  `json:"spec"`
	CostPrice     float64 `json:"costPrice"`
	SafetyStock   float64 `json:"safetyStock"`
	ShelfLifeDays int     `json:"shelfLifeDays"`
	Supplier      string  `json:"supplier"`
}
type ProductReq struct {
	Code     string  `json:"code" binding:"required"`
	Name     string  `json:"name" binding:"required"`
	Category string  `json:"category"`
	Price    float64 `json:"price"`
}
type RecipeItemInput struct {
	MaterialID uint    `json:"materialId" binding:"required"`
	Quantity   float64 `json:"quantity" binding:"required,gt=0"`
}
type RecipeReq struct {
	Name      string            `json:"name" binding:"required"`
	ProductID uint              `json:"productId" binding:"required"`
	Yield     float64           `json:"yield" binding:"required,gt=0"`
	Unit      string            `json:"unit"`
	Note      string            `json:"note"`
	Items     []RecipeItemInput `json:"items" binding:"required,min=1"`
}

// ---------- 原料管理 ----------
func (s *RecipeService) CreateMaterial(req MaterialReq) (*models.Material, error) {
	m := &models.Material{
		Code:          req.Code,
		Name:          req.Name,
		Category:      req.Category,
		Unit:          req.Unit,
		Spec:          req.Spec,
		CostPrice:     req.CostPrice,
		SafetyStock:   req.SafetyStock,
		ShelfLifeDays: req.ShelfLifeDays,
		Supplier:      req.Supplier,
	}
	if err := s.materialRepo.CreateMaterial(m); err != nil {
		return nil, err
	}
	return m, nil
}

func (s *RecipeService) UpdateMaterial(id uint, req MaterialReq) (*models.Material, error) {
	m, err := s.materialRepo.FindMaterial(id)
	if err != nil {
		return nil, errors.New("原料不存在")
	}
	m.Code = req.Code
	m.Name = req.Name
	m.Category = req.Category
	m.Unit = req.Unit
	m.Spec = req.Spec
	m.CostPrice = req.CostPrice
	m.SafetyStock = req.SafetyStock
	m.ShelfLifeDays = req.ShelfLifeDays
	m.Supplier = req.Supplier
	if err := s.materialRepo.SaveMaterial(m); err != nil {
		return nil, err
	}
	return m, nil
}

func (s *RecipeService) ListMaterials(page, pageSize int, keyword string) ([]models.Material, int64, error) {
	return s.materialRepo.ListMaterials(page, pageSize, keyword)
}

// ---------- 成品管理 ----------
func (s *RecipeService) CreateProduct(req ProductReq) (*models.Product, error) {
	p := &models.Product{Code: req.Code, Name: req.Name, Category: req.Category, Price: req.Price}
	if err := s.recipeRepo.CreateProduct(p); err != nil {
		return nil, err
	}
	return p, nil
}
func (s *RecipeService) UpdateProduct(id uint, req ProductReq) (*models.Product, error) {
	p, err := s.recipeRepo.FindProduct(id)
	if err != nil {
		return nil, errors.New("成品不存在")
	}
	p.Code = req.Code
	p.Name = req.Name
	p.Category = req.Category
	p.Price = req.Price
	if err := s.recipeRepo.SaveProduct(p); err != nil {
		return nil, err
	}
	return p, nil
}
func (s *RecipeService) ListProducts(page, pageSize int, keyword string) ([]models.Product, int64, error) {
	return s.recipeRepo.ListProducts(page, pageSize, keyword)
}

// ---------- 配方 ----------
func (s *RecipeService) CreateRecipe(req RecipeReq) (*models.Recipe, error) {
	rc := &models.Recipe{ProductID: req.ProductID, Name: req.Name, Yield: req.Yield, Unit: req.Unit, Note: req.Note}
	items := make([]models.RecipeMaterial, 0, len(req.Items))
	for _, it := range req.Items {
		items = append(items, models.RecipeMaterial{MaterialID: it.MaterialID, Quantity: it.Quantity})
	}
	err := s.recipeRepo.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(rc).Error; err != nil {
			return err
		}
		for i := range items {
			items[i].RecipeID = rc.ID
		}
		if len(items) > 0 {
			if err := tx.Create(&items).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return rc, nil
}

func (s *RecipeService) UpdateRecipe(id uint, req RecipeReq) (*models.Recipe, error) {
	rc, err := s.recipeRepo.FindRecipe(id)
	if err != nil {
		return nil, errors.New("配方不存在")
	}
	rc.ProductID = req.ProductID
	rc.Name = req.Name
	rc.Yield = req.Yield
	rc.Unit = req.Unit
	rc.Note = req.Note

	items := make([]models.RecipeMaterial, 0, len(req.Items))
	for _, it := range req.Items {
		items = append(items, models.RecipeMaterial{RecipeID: id, MaterialID: it.MaterialID, Quantity: it.Quantity})
	}
	err = s.recipeRepo.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(rc).Error; err != nil {
			return err
		}
		return s.recipeRepo.ReplaceRecipeMaterials(id, items)
	})
	if err != nil {
		return nil, err
	}
	return rc, nil
}

func (s *RecipeService) ListRecipes(page, pageSize int) ([]models.Recipe, int64, error) {
	return s.recipeRepo.ListRecipes(page, pageSize)
}
func (s *RecipeService) GetRecipeItems(recipeID uint) ([]models.RecipeMaterial, error) {
	return s.recipeRepo.FindRecipeMaterials(recipeID)
}

// GetRecipeCost 成本核算：总成本 = Σ(原料单价 × 用量)，单位成本 = 总成本 / 产量。
func (s *RecipeService) GetRecipeCost(recipeID uint) (*dto.RecipeCostDTO, error) {
	rc, err := s.recipeRepo.FindRecipe(recipeID)
	if err != nil {
		return nil, errors.New("配方不存在")
	}
	items, err := s.recipeRepo.FindRecipeMaterials(recipeID)
	if err != nil {
		return nil, err
	}
	out := &dto.RecipeCostDTO{
		RecipeID:   rc.ID,
		RecipeName: rc.Name,
		Yield:      rc.Yield,
		Unit:       rc.Unit,
		Items:      []dto.RecipeCostItem{},
	}
	var total float64
	for _, it := range items {
		mat, err := s.materialRepo.FindMaterial(it.MaterialID)
		if err != nil {
			return nil, err
		}
		sub := mat.CostPrice * it.Quantity
		total += sub
		out.Items = append(out.Items, dto.RecipeCostItem{
			MaterialID:   it.MaterialID,
			MaterialName: mat.Name,
			Quantity:     it.Quantity,
			Unit:         mat.Unit,
			UnitCost:     mat.CostPrice,
			SubTotal:     sub,
		})
	}
	out.TotalCost = total
	if rc.Yield > 0 {
		out.CostPerUnit = total / rc.Yield
	}
	return out, nil
}
