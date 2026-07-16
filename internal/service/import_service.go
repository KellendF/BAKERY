package service

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"bakery-backend/internal/dto"
	"bakery-backend/internal/models"
	"bakery-backend/internal/repository"
	"bakery-backend/internal/util"

	"github.com/xuri/excelize/v2"
)

// ImportService POS 数据导入：解析 CSV/Excel、自动字段映射、模板生成、执行入库。
type ImportService struct {
	posRepo *repository.POSRepo
}

func NewImportService(posRepo *repository.POSRepo) *ImportService {
	return &ImportService{posRepo: posRepo}
}

// TargetFields 可映射的目标字段（与数据库列对应）。
var TargetFields = []dto.ImportFieldOption{
	{Key: "order_no", Label: "订单号"},
	{Key: "product_name", Label: "商品名称"},
	{Key: "qty", Label: "数量"},
	{Key: "amount", Label: "金额"},
	{Key: "sale_date", Label: "销售日期"},
}

// fieldAliases 用于自动字段映射的同义词表。团队可按实际 POS 导出列名补充。
var fieldAliases = map[string][]string{
	"order_no":     {"order_no", "订单号", "单号", "orderno", "订单"},
	"product_name": {"product_name", "product", "商品名称", "商品", "品名", "name"},
	"qty":          {"qty", "quantity", "数量", "支数", "个数"},
	"amount":       {"amount", "金额", "总价", "销售额", "money"},
	"sale_date":    {"sale_date", "date", "销售日期", "日期", "时间"},
}

// ReadFile 根据扩展名选择 CSV 或 XLSX 解析，返回表头与数据行。
func (s *ImportService) ReadFile(r io.Reader, filename string) ([]string, [][]string, error) {
	ext := strings.ToLower(filepath.Ext(filename))
	if ext == ".xlsx" || ext == ".xls" {
		return readXLSX(r)
	}
	return readCSV(r)
}

func readCSV(r io.Reader) ([]string, [][]string, error) {
	reader := csv.NewReader(r)
	reader.FieldsPerRecord = -1 // 允许每行列数不一致
	records, err := reader.ReadAll()
	if err != nil {
		return nil, nil, err
	}
	if len(records) == 0 {
		return nil, nil, errors.New("文件为空")
	}
	return records[0], records[1:], nil
}

func readXLSX(r io.Reader) ([]string, [][]string, error) {
	f, err := excelize.OpenReader(r)
	if err != nil {
		return nil, nil, err
	}
	sheet := f.GetSheetName(0)
	rows, err := f.GetRows(sheet)
	if err != nil {
		return nil, nil, err
	}
	if len(rows) == 0 {
		return nil, nil, errors.New("文件为空")
	}
	return rows[0], rows[1:], nil
}

// SuggestMapping 按同义词表自动建议「目标字段 → 源列名」映射，减少人工配置。
func (s *ImportService) SuggestMapping(headers []string) map[string]string {
	m := map[string]string{}
	for target, aliases := range fieldAliases {
		for _, h := range headers {
			hl := strings.ToLower(strings.TrimSpace(h))
			for _, a := range aliases {
				if hl == a || strings.Contains(hl, a) {
					m[target] = h
					goto nextTarget
				}
			}
		}
	nextTarget:
	}
	return m
}

// Preview 生成导入预览（列信息、样例、可选目标字段）。
func (s *ImportService) Preview(headers []string, rows [][]string) *dto.ImportPreview {
	cols := make([]dto.ImportColumn, 0, len(headers))
	for i, h := range headers {
		sample := ""
		if len(rows) > 0 && i < len(rows[0]) {
			sample = rows[0][i]
		}
		cols = append(cols, dto.ImportColumn{SourceHeader: h, Sample: sample})
	}
	limit := 10
	if len(rows) < limit {
		limit = len(rows)
	}
	sampleRows := make([]map[string]string, 0, limit)
	for _, row := range rows[:limit] {
		m := map[string]string{}
		for i, h := range headers {
			if i < len(row) {
				m[h] = row[i]
			} else {
				m[h] = ""
			}
		}
		sampleRows = append(sampleRows, m)
	}
	return &dto.ImportPreview{
		Columns: cols,
		Rows:    sampleRows,
		Targets: TargetFields,
	}
}

// Execute 依据 mapping(目标字段→源列名) 解析每一行并批量入库。
// 缺失必填字段或格式错误的行会被跳过并记录，保证「部分成功」也能落地。
func (s *ImportService) Execute(headers []string, rows [][]string, mapping map[string]string, sourceFile string) (*dto.ImportResult, error) {
	idx := map[string]int{}
	for i, h := range headers {
		idx[h] = i
	}
	res := &dto.ImportResult{}
	posRows := make([]models.POSData, 0, len(rows))
	importedAt := time.Now()

	get := func(row []string, target string) string {
		h, ok := mapping[target]
		if !ok {
			return ""
		}
		i, ok := idx[h]
		if !ok || i >= len(row) {
			return ""
		}
		return strings.TrimSpace(row[i])
	}

	for ri, row := range rows {
		name := get(row, "product_name")
		qtyStr := get(row, "qty")
		if name == "" || qtyStr == "" {
			res.Skipped++
			res.Errors = append(res.Errors, fmt.Sprintf("第%d行：缺少商品名称或数量，已跳过", ri+2))
			continue
		}
		qty, err := strconv.ParseFloat(qtyStr, 64)
		if err != nil {
			res.Skipped++
			res.Errors = append(res.Errors, fmt.Sprintf("第%d行：数量不是数字，已跳过", ri+2))
			continue
		}
		amount := 0.0
		if a := get(row, "amount"); a != "" {
			if v, err := strconv.ParseFloat(a, 64); err == nil {
				amount = v
			}
		}
		var saleDate *time.Time
		if d := get(row, "sale_date"); d != "" {
			if t, err := util.ParseFlexTime(d); err == nil {
				saleDate = &t
			}
		}
		posRows = append(posRows, models.POSData{
			SourceFile:  sourceFile,
			OrderNo:     get(row, "order_no"),
			ProductName: name,
			Qty:         qty,
			Amount:      amount,
			SaleDate:    saleDate,
			ImportedAt:  importedAt,
		})
	}

	if err := s.posRepo.BatchCreate(posRows); err != nil {
		return nil, err
	}
	res.Imported = len(posRows)
	return res, nil
}

// TemplateCSV 返回导入模板（含表头与示例行），供前端下载。
func (s *ImportService) TemplateCSV() []byte {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	_ = w.Write([]string{"order_no", "product_name", "qty", "amount", "sale_date"})
	_ = w.Write([]string{"ORD20240101", "法式长棍", "2", "36.00", "2024-01-01"})
	_ = w.Write([]string{"ORD20240102", "牛角面包", "5", "75.00", "2024-01-01"})
	w.Flush()
	return buf.Bytes()
}

// parseDate 已由 internal/util.ParseFlexTime 统一提供，见 internal/util/datetime.go。
