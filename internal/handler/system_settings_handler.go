package handler

import (
	"bakery-backend/internal/dto"
	"bakery-backend/internal/service"
	"bakery-backend/pkg/response"

	"github.com/gin-gonic/gin"
)

// SystemSettingsHandler 系统级设置接口（自动预警推送开关与时间点等）。
type SystemSettingsHandler struct {
	svc *service.SettingsService
}

func NewSystemSettingsHandler(svc *service.SettingsService) *SystemSettingsHandler {
	return &SystemSettingsHandler{svc: svc}
}

// Get GET /api/system/settings  读取当前系统设置（任意登录用户可见）
func (h *SystemSettingsHandler) Get(c *gin.Context) {
	d, err := h.svc.Get()
	if err != nil {
		response.Fail(c, response.CodeServerError, err)
		return
	}
	response.OK(c, d)
}

// Update PUT /api/system/settings  更新系统设置（仅管理员，属系统级配置）
func (h *SystemSettingsHandler) Update(c *gin.Context) {
	var req dto.SystemSettingsReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.CodeBadRequest, err)
		return
	}
	if err := h.svc.Update(req); err != nil {
		response.Fail(c, response.CodeBadRequest, err)
		return
	}
	response.OK(c, gin.H{"message": "系统设置已更新"})
}
