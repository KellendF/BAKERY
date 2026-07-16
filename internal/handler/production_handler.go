package handler

import (
	"strconv"

	"bakery-backend/internal/service"
	"bakery-backend/pkg/response"

	"github.com/gin-gonic/gin"
)

// ProductionHandler 生产计划接口。
type ProductionHandler struct {
	svc *service.ProductionService
}

func NewProductionHandler(svc *service.ProductionService) *ProductionHandler {
	return &ProductionHandler{svc: svc}
}

// Create POST /api/production
func (h *ProductionHandler) Create(c *gin.Context) {
	var req service.ProductionReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.CodeBadRequest, err)
		return
	}
	if req.Operator == "" {
		req.Operator = strconv.Itoa(int(currentUserID(c)))
	}
	res, err := h.svc.Create(req)
	if err != nil {
		response.Fail(c, response.CodeServerError, err)
		return
	}
	response.OK(c, res)
}

// UpdateStatus PUT /api/production/:id/status
func (h *ProductionHandler) UpdateStatus(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var body struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		response.Fail(c, response.CodeBadRequest, err)
		return
	}
	res, err := h.svc.UpdateStatus(uint(id), body.Status)
	if err != nil {
		response.Fail(c, response.CodeBadRequest, err)
		return
	}
	response.OK(c, res)
}

// List GET /api/production?status=
func (h *ProductionHandler) List(c *gin.Context) {
	page, pageSize := parsePage(c)
	list, total, err := h.svc.List(page, pageSize, c.Query("status"))
	if err != nil {
		response.Fail(c, response.CodeServerError, err)
		return
	}
	response.PageOK(c, list, total, page, pageSize)
}
