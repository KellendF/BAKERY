package handler

import (
	"strconv"

	"bakery-backend/internal/service"
	"bakery-backend/pkg/response"

	"github.com/gin-gonic/gin"
)

// RecipeHandler 配方模块接口（原料 / 成品 / 配方 / 成本）。
type RecipeHandler struct {
	svc *service.RecipeService
}

func NewRecipeHandler(svc *service.RecipeService) *RecipeHandler {
	return &RecipeHandler{svc: svc}
}

// ---------- 原料 ----------
func (h *RecipeHandler) CreateMaterial(c *gin.Context) {
	var req service.MaterialReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.CodeBadRequest, err)
		return
	}
	res, err := h.svc.CreateMaterial(req)
	if err != nil {
		response.Fail(c, response.CodeServerError, err)
		return
	}
	response.OK(c, res)
}
func (h *RecipeHandler) UpdateMaterial(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var req service.MaterialReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.CodeBadRequest, err)
		return
	}
	res, err := h.svc.UpdateMaterial(uint(id), req)
	if err != nil {
		response.Fail(c, response.CodeBadRequest, err)
		return
	}
	response.OK(c, res)
}
func (h *RecipeHandler) ListMaterials(c *gin.Context) {
	page, pageSize := parsePage(c)
	list, total, err := h.svc.ListMaterials(page, pageSize, c.Query("keyword"))
	if err != nil {
		response.Fail(c, response.CodeServerError, err)
		return
	}
	response.PageOK(c, list, total, page, pageSize)
}

// ---------- 成品 ----------
func (h *RecipeHandler) CreateProduct(c *gin.Context) {
	var req service.ProductReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.CodeBadRequest, err)
		return
	}
	res, err := h.svc.CreateProduct(req)
	if err != nil {
		response.Fail(c, response.CodeServerError, err)
		return
	}
	response.OK(c, res)
}
func (h *RecipeHandler) UpdateProduct(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var req service.ProductReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.CodeBadRequest, err)
		return
	}
	res, err := h.svc.UpdateProduct(uint(id), req)
	if err != nil {
		response.Fail(c, response.CodeBadRequest, err)
		return
	}
	response.OK(c, res)
}
func (h *RecipeHandler) ListProducts(c *gin.Context) {
	page, pageSize := parsePage(c)
	list, total, err := h.svc.ListProducts(page, pageSize, c.Query("keyword"))
	if err != nil {
		response.Fail(c, response.CodeServerError, err)
		return
	}
	response.PageOK(c, list, total, page, pageSize)
}

// ---------- 配方 ----------
func (h *RecipeHandler) CreateRecipe(c *gin.Context) {
	var req service.RecipeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.CodeBadRequest, err)
		return
	}
	res, err := h.svc.CreateRecipe(req)
	if err != nil {
		response.Fail(c, response.CodeServerError, err)
		return
	}
	response.OK(c, res)
}
func (h *RecipeHandler) UpdateRecipe(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var req service.RecipeReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.CodeBadRequest, err)
		return
	}
	res, err := h.svc.UpdateRecipe(uint(id), req)
	if err != nil {
		response.Fail(c, response.CodeBadRequest, err)
		return
	}
	response.OK(c, res)
}
func (h *RecipeHandler) ListRecipes(c *gin.Context) {
	page, pageSize := parsePage(c)
	list, total, err := h.svc.ListRecipes(page, pageSize)
	if err != nil {
		response.Fail(c, response.CodeServerError, err)
		return
	}
	response.PageOK(c, list, total, page, pageSize)
}
func (h *RecipeHandler) RecipeCost(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	res, err := h.svc.GetRecipeCost(uint(id))
	if err != nil {
		response.Fail(c, response.CodeNotFound, err)
		return
	}
	response.OK(c, res)
}
func (h *RecipeHandler) RecipeItems(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	list, err := h.svc.GetRecipeItems(uint(id))
	if err != nil {
		response.Fail(c, response.CodeServerError, err)
		return
	}
	response.OK(c, list)
}
