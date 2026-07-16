package service

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"bakery-backend/internal/dto"
	"bakery-backend/internal/repository"
)

// 系统设置使用的 key 常量，集中管理避免拼写漂移。
const (
	settingAutoPushEnabled = "auto_push_enabled"
	settingAutoPushTimes   = "auto_push_times" // JSON 数组，如 ["09:00","18:00"]
)

// SettingsService 系统级设置：读写自动预警推送等全局开关。
type SettingsService struct {
	repo *repository.SystemSettingRepo
}

func NewSettingsService(repo *repository.SystemSettingRepo) *SettingsService {
	return &SettingsService{repo: repo}
}

// Get 读取当前系统设置，缺省时返回「未启用 + 空时间点」。
func (s *SettingsService) Get() (*dto.SystemSettingsDTO, error) {
	enabled, err := s.repo.GetBool(settingAutoPushEnabled)
	if err != nil {
		return nil, err
	}
	raw, err := s.repo.Get(settingAutoPushTimes)
	if err != nil {
		return nil, err
	}
	times := []string{}
	if raw != "" {
		if err := json.Unmarshal([]byte(raw), &times); err != nil {
			// 容错：旧数据或手改损坏时不阻断读取，仅回退为空
			times = []string{}
		}
	}
	return &dto.SystemSettingsDTO{AutoPushEnabled: enabled, AutoPushTimes: times}, nil
}

// Update 写入系统设置：启用开关 + 每日推送时间点（做基础格式校验）。
func (s *SettingsService) Update(req dto.SystemSettingsReq) error {
	cleaned := []string{}
	for _, t := range req.AutoPushTimes {
		t = strings.TrimSpace(t)
		if t == "" {
			continue
		}
		// 基础校验：必须为 HH:mm 且为合法时间
		if _, err := time.Parse("15:04", t); err != nil {
			return fmt.Errorf("非法的时间点: %s（应为 HH:mm，如 09:00）", t)
		}
		cleaned = append(cleaned, t)
	}
	b, err := json.Marshal(cleaned)
	if err != nil {
		return err
	}
	if err := s.repo.SetBool(settingAutoPushEnabled, req.AutoPushEnabled); err != nil {
		return err
	}
	return s.repo.Set(settingAutoPushTimes, string(b))
}

// Snapshot 返回调度器需要的数据：是否启用 + 已解析的时间点。
// 与 Get 的区别：这里把字符串时间点解析成 time.Time 的当日时分，供调度器逐刻比对。
func (s *SettingsService) Snapshot() (enabled bool, times []DayTime, err error) {
	enabled, err = s.repo.GetBool(settingAutoPushEnabled)
	if err != nil {
		return
	}
	raw, err := s.repo.Get(settingAutoPushTimes)
	if err != nil {
		return
	}
	if raw == "" {
		return
	}
	var strs []string
	if err = json.Unmarshal([]byte(raw), &strs); err != nil {
		return
	}
	for _, t := range strs {
		if dt, e := time.Parse("15:04", strings.TrimSpace(t)); e == nil {
			times = append(times, DayTime{Hour: dt.Hour(), Minute: dt.Minute()})
		}
	}
	return
}

// DayTime 当日时分（去除了日期部分），用于调度器比对。
type DayTime struct {
	Hour   int
	Minute int
}
