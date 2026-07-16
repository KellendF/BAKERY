package response

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Body 是所有 HTTP 接口统一返回结构。
// 团队约定：前端只需认 code==0 为成功，非 0 即业务错误；http status 仅表示传输层成败。
type Body struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// Page 是分页数据的标准包装。
type Page struct {
	List     interface{} `json:"list"`
	Total    int64       `json:"total"`
	Page     int         `json:"page"`
	PageSize int         `json:"pageSize"`
}

// 业务错误码（与 HTTP 状态码解耦，便于前端做精细化提示）
const (
	CodeOK          = 0
	CodeBadRequest  = 40000
	CodeUnauthorized = 40100
	CodeForbidden   = 40300
	CodeNotFound    = 40400
	CodeConflict    = 40900
	CodeServerError = 50000
)

func OK(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Body{Code: CodeOK, Message: "ok", Data: data})
}

func PageOK(c *gin.Context, list interface{}, total int64, page, pageSize int) {
	OK(c, Page{List: list, Total: total, Page: page, PageSize: pageSize})
}

// Fail 用于业务错误：传入对应的业务码与可读信息（支持 string 或 error）。
func Fail(c *gin.Context, code int, message interface{}) {
	msg := ""
	switch v := message.(type) {
	case error:
		if v != nil {
			msg = v.Error()
		}
	case string:
		msg = v
	default:
		if message != nil {
			msg = fmt.Sprintf("%v", v)
		}
	}
	httpStatus := http.StatusOK
	switch code {
	case CodeUnauthorized:
		httpStatus = http.StatusUnauthorized
	case CodeForbidden:
		httpStatus = http.StatusForbidden
	case CodeNotFound:
		httpStatus = http.StatusNotFound
	case CodeBadRequest, CodeConflict:
		httpStatus = http.StatusBadRequest
	case CodeServerError:
		httpStatus = http.StatusInternalServerError
	}
	c.JSON(httpStatus, Body{Code: code, Message: msg})
}

// FailErr 把 Go error 映射成统一错误响应，避免在各处重复写 c.JSON。
func FailErr(c *gin.Context, code int, err error) {
	msg := ""
	if err != nil {
		msg = err.Error()
	}
	Fail(c, code, msg)
}
