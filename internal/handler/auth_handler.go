package handler

import (
	"bakery-backend/internal/service"
	"bakery-backend/pkg/response"

	"github.com/gin-gonic/gin"
)

// AuthHandler 认证相关接口。
type AuthHandler struct {
	svc *service.AuthService
}

func NewAuthHandler(svc *service.AuthService) *AuthHandler {
	return &AuthHandler{svc: svc}
}

type loginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// Login POST /api/auth/login
func (h *AuthHandler) Login(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.CodeBadRequest, err)
		return
	}
	res, err := h.svc.Login(req.Username, req.Password)
	if err != nil {
		response.Fail(c, response.CodeUnauthorized, err)
		return
	}
	response.OK(c, res)
}

type registerReq struct {
	Username string `json:"username" binding:"required"`
	Name     string `json:"name" binding:"required"`
	Password string `json:"password" binding:"required,min=6"`
	Role     string `json:"role"`
}

// Register POST /api/auth/register （需 admin 角色，由路由中间件保证）
func (h *AuthHandler) Register(c *gin.Context) {
	var req registerReq
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, response.CodeBadRequest, err)
		return
	}
	u, err := h.svc.Register(req.Username, req.Name, req.Password, req.Role)
	if err != nil {
		response.Fail(c, response.CodeConflict, err)
		return
	}
	response.OK(c, u)
}
