package handler

import (
	"bakery-backend/internal/service"
	"bakery-backend/pkg/response"

	"github.com/gin-gonic/gin"
)

// DashboardHandler 首页概览：聚合预警与各项计数。
type DashboardHandler struct {
	inv    *service.InventoryService
	recipe *service.RecipeService
	prod   *service.ProductionService
}

func NewDashboardHandler(inv *service.InventoryService, recipe *service.RecipeService, prod *service.ProductionService) *DashboardHandler {
	return &DashboardHandler{inv: inv, recipe: recipe, prod: prod}
}

// Overview GET /api/dashboard/overview
func (h *DashboardHandler) Overview(c *gin.Context) {
	safety, _ := h.inv.SafetyStockAlert()
	expiry, _ := h.inv.ExpiryReminder(7)

	_, matTotal, _ := h.recipe.ListMaterials(1, 1, "")
	_, recTotal, _ := h.recipe.ListRecipes(1, 1)
	_, prodTotal, _ := h.prod.List(1, 1, "")

	response.OK(c, gin.H{
		"safetyCount": len(safety),
		"expiryCount": len(expiry),
		"safety":      safety,
		"expiry":      expiry,
		"materialTotal": matTotal,
		"recipeTotal":   recTotal,
		"productionTotal": prodTotal,
	})
}
