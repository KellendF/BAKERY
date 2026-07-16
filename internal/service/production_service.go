package service

import (
	"errors"

	"bakery-backend/internal/models"
	"bakery-backend/internal/repository"
	"bakery-backend/internal/util"
)

// ProductionService 生产计划业务：创建计划、推进状态、列表查询。
type ProductionService struct {
	repo *repository.ProductionRepo
}

func NewProductionService(repo *repository.ProductionRepo) *ProductionService {
	return &ProductionService{repo: repo}
}

type ProductionReq struct {
	ProductID uint    `json:"productId" binding:"required"`
	RecipeID  uint    `json:"recipeId" binding:"required"`
	PlanQty   float64 `json:"planQty" binding:"required,gt=0"`
	PlanDate  string  `json:"planDate" binding:"required"` // 兼容 YYYY-MM-DD 等多种格式
	Operator  string  `json:"operator"`
	Note      string  `json:"note"`
}

// 允许的状态值，集中定义避免散落字符串。
var validStatus = map[string]bool{
	"planned":   true,
	"producing": true,
	"done":      true,
	"cancelled": true,
}

func (s *ProductionService) Create(req ProductionReq) (*models.ProductionPlan, error) {
	planDate, err := util.ParseFlexTime(req.PlanDate)
	if err != nil {
		return nil, err
	}
	p := &models.ProductionPlan{
		ProductID: req.ProductID,
		RecipeID:  req.RecipeID,
		PlanQty:   req.PlanQty,
		PlanDate:  planDate,
		Operator:  req.Operator,
		Note:      req.Note,
		Status:    "planned",
	}
	if err := s.repo.Create(p); err != nil {
		return nil, err
	}
	return p, nil
}

// UpdateStatus 推进/变更计划状态。状态值受 validStatus 约束。
func (s *ProductionService) UpdateStatus(id uint, status string) (*models.ProductionPlan, error) {
	if !validStatus[status] {
		return nil, errors.New("非法的状态值")
	}
	p, err := s.repo.Find(id)
	if err != nil {
		return nil, errors.New("计划不存在")
	}
	p.Status = status
	if err := s.repo.Save(p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *ProductionService) List(page, pageSize int, status string) ([]models.ProductionPlan, int64, error) {
	return s.repo.List(page, pageSize, status)
}
func (s *ProductionService) Find(id uint) (*models.ProductionPlan, error) {
	return s.repo.Find(id)
}
