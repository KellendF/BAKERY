package handler

import (
	"strconv"

	"bakery-backend/internal/middleware"

	"github.com/gin-gonic/gin"
)

// parsePage 从 query 解析分页参数，缺省 page=1, pageSize=20。
func parsePage(c *gin.Context) (int, int) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))
	return page, pageSize
}

// currentUserID 从 gin.Context 取出鉴权中间件写入的用户 ID。
func currentUserID(c *gin.Context) uint {
	if v, ok := c.Get(middleware.CtxUserID); ok {
		if id, ok := v.(uint); ok {
			return id
		}
	}
	return 0
}
