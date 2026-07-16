package handler

import (
	"strconv"

	"bakery-backend/internal/service"
	"bakery-backend/pkg/response"

	"github.com/gin-gonic/gin"
)

// InventoryHandler 库存模块接口。
type InventoryHandler struct {
	svc *service.InventoryService
}

func NewInventoryHandler(svc *service.InventoryService) *InventoryHandler {
	return &InventoryHandler{svc: svc}
}

// Inbound POST /api/inventory/inbound
func (h *InventoryHandler) Inbound(c *gin.Context) {
	var req service.InboundReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.CodeBadRequest, err)
		return
	}
	if req.Operator == "" {
		req.Operator = strconv.Itoa(int(currentUserID(c)))
	}
	res, err := h.svc.Inbound(req)
	if err != nil {
		response.Fail(c, response.CodeServerError, err)
		return
	}
	response.OK(c, res)
}

// Outbound POST /api/inventory/outbound
func (h *InventoryHandler) Outbound(c *gin.Context) {
	var req service.OutboundReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.CodeBadRequest, err)
		return
	}
	if req.Operator == "" {
		req.Operator = strconv.Itoa(int(currentUserID(c)))
	}
	if req.Purpose == "" {
		req.Purpose = "other"
	}
	res, err := h.svc.Outbound(req)
	if err != nil {
		response.Fail(c, response.CodeBadRequest, err)
		return
	}
	response.OK(c, res)
}

// Check POST /api/inventory/check
func (h *InventoryHandler) Check(c *gin.Context) {
	var req service.CheckReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.CodeBadRequest, err)
		return
	}
	if req.Operator == "" {
		req.Operator = strconv.Itoa(int(currentUserID(c)))
	}
	res, err := h.svc.Check(req)
	if err != nil {
		response.Fail(c, response.CodeServerError, err)
		return
	}
	response.OK(c, res)
}

// List GET /api/inventory
func (h *InventoryHandler) List(c *gin.Context) {
	page, pageSize := parsePage(c)
	keyword := c.Query("keyword")
	list, total, err := h.svc.ListInventory(page, pageSize, keyword)
	if err != nil {
		response.Fail(c, response.CodeServerError, err)
		return
	}
	response.PageOK(c, list, total, page, pageSize)
}

// StockIns GET /api/inventory/stock-ins
func (h *InventoryHandler) StockIns(c *gin.Context) {
	page, pageSize := parsePage(c)
	mid, _ := strconv.Atoi(c.Query("materialId"))
	list, total, err := h.svc.ListStockIns(mid, page, pageSize)
	if err != nil {
		response.Fail(c, response.CodeServerError, err)
		return
	}
	response.PageOK(c, list, total, page, pageSize)
}

// StockOuts GET /api/inventory/stock-outs
func (h *InventoryHandler) StockOuts(c *gin.Context) {
	page, pageSize := parsePage(c)
	mid, _ := strconv.Atoi(c.Query("materialId"))
	list, total, err := h.svc.ListStockOuts(mid, page, pageSize)
	if err != nil {
		response.Fail(c, response.CodeServerError, err)
		return
	}
	response.PageOK(c, list, total, page, pageSize)
}

// SafetyAlert GET /api/inventory/alerts/safety
func (h *InventoryHandler) SafetyAlert(c *gin.Context) {
	list, err := h.svc.SafetyStockAlert()
	if err != nil {
		response.Fail(c, response.CodeServerError, err)
		return
	}
	response.OK(c, list)
}

// ExpiryAlert GET /api/inventory/alerts/expiry?days=7
func (h *InventoryHandler) ExpiryAlert(c *gin.Context) {
	days, _ := strconv.Atoi(c.DefaultQuery("days", "7"))
	list, err := h.svc.ExpiryReminder(days)
	if err != nil {
		response.Fail(c, response.CodeServerError, err)
		return
	}
	response.OK(c, list)
}
