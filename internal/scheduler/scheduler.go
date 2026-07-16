package scheduler

import (
	"context"
	"log"
	"sync"
	"time"

	"bakery-backend/internal/service"
)

// Scheduler 进程内定时任务调度器：按系统配置中设置的每日时间点，自动触发预警推送。
//
// 设计要点（针对本项目的单机/打包部署形态）：
//   - 不依赖操作系统 crontab（Windows 上不通用，且门店程序需自包含）；
//   - 每次 tick 重新读取配置（热更新），改了时间无需重启；
//   - 以「日期+HH:mm」为去重键，防止同一分钟被重复触发；
//   - push 执行期间用 running 标记避免重叠；失败仅记日志，不影响下一轮。
type Scheduler struct {
	settings *service.SettingsService
	push     func() error // 通常是 notiSvc.PushAlerts 的包装

	ticker    *time.Ticker
	lastFired map[string]bool // key: "2006-01-02 15:04"
	mu        sync.Mutex
	running   bool
}

// New 构造调度器。push 为到点时执行的回调（建议包装成只返回 error）。
func New(settings *service.SettingsService, push func() error) *Scheduler {
	return &Scheduler{
		settings:  settings,
		push:      push,
		lastFired: make(map[string]bool),
	}
}

// Start 启动调度循环，直到 ctx 取消。建议在程序入口（main）以独立 goroutine 调用。
func (s *Scheduler) Start(ctx context.Context) {
	s.ticker = time.NewTicker(15 * time.Second)
	defer s.ticker.Stop()
	log.Println("[scheduler] auto alert push scheduler started")
	for {
		select {
		case <-ctx.Done():
			log.Println("[scheduler] stopped")
			return
		case now := <-s.ticker.C:
			s.tick(now)
		}
	}
}

// tick 在每一次心跳检查是否命中配置的推送时间点。
func (s *Scheduler) tick(now time.Time) {
	// 清理超过 24h 的历史去重键，避免内存无限增长
	s.prune(now)

	enabled, times, err := s.settings.Snapshot()
	if err != nil {
		log.Printf("[scheduler] read settings error: %v", err)
		return
	}
	if !enabled || len(times) == 0 {
		return
	}

	key := now.Format("2006-01-02 15:04") // 精确到分钟
	for _, t := range times {
		if now.Hour() == t.Hour && now.Minute() == t.Minute {
			if s.hasFired(key) {
				continue
			}
			s.markFired(key)
			s.fire(now, t)
			break // 同一分钟只触发一次（不论配置了多少个时间点命中）
		}
	}
}

// fire 在独立 goroutine 中执行推送，并用 running 标记防止重叠。
func (s *Scheduler) fire(now time.Time, t service.DayTime) {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		log.Printf("[scheduler] skip push at %02d:%02d (previous still running)", t.Hour, t.Minute)
		return
	}
	s.running = true
	s.mu.Unlock()

	go func() {
		defer func() {
			s.mu.Lock()
			s.running = false
			s.mu.Unlock()
		}()
		log.Printf("[scheduler] auto push alerts at %02d:%02d", t.Hour, t.Minute)
		if err := s.push(); err != nil {
			log.Printf("[scheduler] push error: %v", err)
		}
	}()
}

func (s *Scheduler) hasFired(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lastFired[key]
}

func (s *Scheduler) markFired(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lastFired[key] = true
}

func (s *Scheduler) prune(now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cut := now.Add(-24 * time.Hour)
	for k := range s.lastFired {
		if t, err := time.Parse("2006-01-02 15:04", k); err == nil && t.Before(cut) {
			delete(s.lastFired, k)
		}
	}
}
