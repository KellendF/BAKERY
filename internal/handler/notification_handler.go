package handler

import (
	"strconv"

	"bakery-backend/internal/dto"
	"bakery-backend/internal/service"
	"bakery-backend/pkg/response"

	"github.com/gin-gonic/gin"
)

// NotificationHandler 系统配置 / 预警通知接口。
type NotificationHandler struct {
	svc *service.NotificationService
}

func NewNotificationHandler(svc *service.NotificationService) *NotificationHandler {
	return &NotificationHandler{svc: svc}
}

// List GET /api/notifications
func (h *NotificationHandler) List(c *gin.Context) {
	list, err := h.svc.List()
	if err != nil {
		response.Fail(c, response.CodeServerError, err)
		return
	}
	response.OK(c, list)
}

// Create POST /api/notifications
func (h *NotificationHandler) Create(c *gin.Context) {
	var req dto.NotificationConfigReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.CodeBadRequest, err)
		return
	}
	d, err := h.svc.Create(req)
	if err != nil {
		response.Fail(c, response.CodeServerError, err)
		return
	}
	response.OK(c, d)
}

// Update PUT /api/notifications/:id
func (h *NotificationHandler) Update(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	var req dto.NotificationConfigReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.CodeBadRequest, err)
		return
	}
	d, err := h.svc.Update(uint(id), req)
	if err != nil {
		response.Fail(c, response.CodeServerError, err)
		return
	}
	response.OK(c, d)
}

// Delete DELETE /api/notifications/:id
func (h *NotificationHandler) Delete(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := h.svc.Delete(uint(id)); err != nil {
		response.Fail(c, response.CodeServerError, err)
		return
	}
	response.OK(c, gin.H{"deleted": id})
}

// Test POST /api/notifications/test/:id  向该渠道发送测试消息
func (h *NotificationHandler) Test(c *gin.Context) {
	id, _ := strconv.Atoi(c.Param("id"))
	if err := h.svc.SendTest(uint(id)); err != nil {
		response.Fail(c, response.CodeServerError, err)
		return
	}
	response.OK(c, gin.H{"message": "测试消息已发送"})
}

// PushAlerts POST /api/notifications/push-alerts  一键推送当前预警到所有启用渠道
func (h *NotificationHandler) PushAlerts(c *gin.Context) {
	res, err := h.svc.PushAlerts()
	if err != nil {
		response.Fail(c, response.CodeServerError, err)
		return
	}
	response.OK(c, res)
}
