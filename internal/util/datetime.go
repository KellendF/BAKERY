package util

import (
	"fmt"
	"strings"
	"time"
)

// ParseFlexTime 解析前端传入的多种日期格式，兼容 antd DatePicker 默认输出的
// `2006-01-02`，以及带时分秒、RFC3339、斜杠/点分隔等常见写法。
// 这样做与底层数据库无关（MySQL/SQLite 都能正常落库与比较），也避免 gin 默认只认
// RFC3339 导致 `2026-07-16` 这类日期被拒绝。
//
// 空串返回零值时间（不报错），由调用方决定是否必填。
func ParseFlexTime(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, nil
	}
	layouts := []string{
		"2006-01-02",
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
		time.RFC3339,
		"2006-01-02T15:04:05Z07:00",
		"2006/01/02",
		"2006.01.02",
		"01/02/2006",
	}
	for _, l := range layouts {
		if t, err := time.Parse(l, s); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("无法识别的日期格式: %q", s)
}

// PtrTime 把 time.Time 转成 *time.Time；零值返回 nil（便于写入可空日期列）。
func PtrTime(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}
