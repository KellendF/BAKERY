package handler

import (
	"encoding/json"
	"net/http"

	"bakery-backend/internal/service"
	"bakery-backend/pkg/response"

	"github.com/gin-gonic/gin"
)

// ImportHandler POS 数据导入接口。
type ImportHandler struct {
	svc *service.ImportService
}

func NewImportHandler(svc *service.ImportService) *ImportHandler {
	return &ImportHandler{svc: svc}
}

// Template GET /api/import/template
// 返回 CSV 导入模板，前端可直接触发下载。
func (h *ImportHandler) Template(c *gin.Context) {
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", "attachment; filename=pos_import_template.csv")
	c.Data(http.StatusOK, "text/csv; charset=utf-8", h.svc.TemplateCSV())
}

// Preview POST /api/import/preview
// 上传文件，返回列信息、样例数据、建议字段映射，供用户确认。
func (h *ImportHandler) Preview(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		response.Fail(c, response.CodeBadRequest, "请上传文件（CSV/Excel）")
		return
	}
	f, err := file.Open()
	if err != nil {
		response.Fail(c, response.CodeServerError, err)
		return
	}
	defer f.Close()

	headers, rows, err := h.svc.ReadFile(f, file.Filename)
	if err != nil {
		response.Fail(c, response.CodeBadRequest, err)
		return
	}
	preview := h.svc.Preview(headers, rows)
	previewMap := map[string]interface{}{
		"columns":  preview.Columns,
		"rows":     preview.Rows,
		"targets":  preview.Targets,
		"suggested": h.svc.SuggestMapping(headers),
		"totalRows": len(rows),
	}
	response.OK(c, previewMap)
}

// Execute POST /api/import/execute
// 上传文件 + mapping(JSON)，按映射解析并入库。
func (h *ImportHandler) Execute(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		response.Fail(c, response.CodeBadRequest, "请上传文件（CSV/Excel）")
		return
	}
	mappingJSON := c.PostForm("mapping")
	if mappingJSON == "" {
		response.Fail(c, response.CodeBadRequest, "缺少 mapping 参数")
		return
	}
	var mapping map[string]string
	if err := json.Unmarshal([]byte(mappingJSON), &mapping); err != nil {
		response.Fail(c, response.CodeBadRequest, "mapping 格式错误")
		return
	}

	f, err := file.Open()
	if err != nil {
		response.Fail(c, response.CodeServerError, err)
		return
	}
	defer f.Close()

	headers, rows, err := h.svc.ReadFile(f, file.Filename)
	if err != nil {
		response.Fail(c, response.CodeBadRequest, err)
		return
	}
	res, err := h.svc.Execute(headers, rows, mapping, file.Filename)
	if err != nil {
		response.Fail(c, response.CodeServerError, err)
		return
	}
	response.OK(c, res)
}
