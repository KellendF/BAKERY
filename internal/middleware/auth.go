package middleware

import (
	"strings"

	"bakery-backend/pkg/jwt"
	"bakery-backend/pkg/response"

	"github.com/gin-gonic/gin"
)

// CtxUserID / CtxRole 是存放在 gin.Context 中的键，供后续 handler 取用。
const (
	CtxUserID = "uid"
	CtxRole   = "role"
)

// NewAuth 返回一个 JWT 鉴权中间件。
// 用法：router.Use(middleware.NewAuth(secret))
func NewAuth(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		if auth == "" || !strings.HasPrefix(auth, "Bearer ") {
			response.Fail(c, response.CodeUnauthorized, "missing or invalid Authorization header")
			c.Abort()
			return
		}
		tokenStr := strings.TrimPrefix(auth, "Bearer ")
		claims, err := jwt.Parse(secret, tokenStr)
		if err != nil {
			response.Fail(c, response.CodeUnauthorized, "invalid or expired token")
			c.Abort()
			return
		}
		c.Set(CtxUserID, claims.UserID)
		c.Set(CtxRole, claims.Role)
		c.Next()
	}
}

// RequireRole 在已鉴权基础上，进一步限制角色。
// 用法：router.Group("/admin", middleware.RequireRole("admin"))
func RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		role, _ := c.Get(CtxRole)
		r, _ := role.(string)
		for _, allowed := range roles {
			if r == allowed {
				c.Next()
				return
			}
		}
		response.Fail(c, response.CodeForbidden, "insufficient permissions")
		c.Abort()
	}
}
