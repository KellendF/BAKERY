package service

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"bakery-backend/internal/dto"
	"bakery-backend/internal/models"
	"bakery-backend/internal/repository"
)

// notifyHTTPClient 推送用 HTTP 客户端，统一超时，避免机器人接口卡死请求线程。
var notifyHTTPClient = &http.Client{Timeout: 10 * time.Second}

// NotificationService 预警通知：渠道配置 + 钉钉/方糖推送 + 一键聚合推送当前预警。
type NotificationService struct {
	repo   *repository.NotificationRepo
	invSvc *InventoryService
}

func NewNotificationService(repo *repository.NotificationRepo, invSvc *InventoryService) *NotificationService {
	return &NotificationService{repo: repo, invSvc: invSvc}
}

// ---------- 配置 CRUD ----------
func (s *NotificationService) List() ([]dto.NotificationConfigDTO, error) {
	cfgs, err := s.repo.List()
	if err != nil {
		return nil, err
	}
	out := make([]dto.NotificationConfigDTO, 0, len(cfgs))
	for i := range cfgs {
		out = append(out, toConfigDTO(&cfgs[i]))
	}
	return out, nil
}

func (s *NotificationService) Create(req dto.NotificationConfigReq) (*dto.NotificationConfigDTO, error) {
	c := &models.NotificationConfig{
		Channel:           req.Channel,
		Name:              req.Name,
		Webhook:           req.Webhook,
		Secret:            req.Secret,
		Enabled:           req.Enabled,
		NotifySafetyStock: req.NotifySafetyStock,
		NotifyExpiry:      req.NotifyExpiry,
		AtMobiles:         joinMobiles(req.AtMobiles),
	}
	if err := s.repo.Create(c); err != nil {
		return nil, err
	}
	d := toConfigDTO(c)
	return &d, nil
}

func (s *NotificationService) Update(id uint, req dto.NotificationConfigReq) (*dto.NotificationConfigDTO, error) {
	c, err := s.repo.Find(id)
	if err != nil {
		return nil, err
	}
	c.Channel = req.Channel
	c.Name = req.Name
	c.Webhook = req.Webhook
	c.Enabled = req.Enabled
	c.NotifySafetyStock = req.NotifySafetyStock
	c.NotifyExpiry = req.NotifyExpiry
	c.AtMobiles = joinMobiles(req.AtMobiles)
	// 密钥留空表示保留原有密钥（避免更新时误清空）
	if req.Secret != "" {
		c.Secret = req.Secret
	}
	if err := s.repo.Save(c); err != nil {
		return nil, err
	}
	d := toConfigDTO(c)
	return &d, nil
}

func (s *NotificationService) Delete(id uint) error {
	if _, err := s.repo.Find(id); err != nil {
		return err
	}
	return s.repo.Delete(id)
}

// ---------- 推送核心 ----------
// Send 根据渠道把消息推送到对应配置（钉钉 / 微信方糖）。
func (s *NotificationService) Send(cfg *models.NotificationConfig, title, content string) error {
	switch cfg.Channel {
	case "dingtalk":
		return s.sendDingTalk(cfg, title, content)
	case "serverchan":
		return s.sendServerChan(cfg, title, content)
	default:
		return fmt.Errorf("未知通知渠道: %s", cfg.Channel)
	}
}

// sendDingTalk 推送钉钉群机器人。若配置了加签密钥(Secret)则追加 timestamp+sign 参数，
// 对应钉钉「加签」安全设置；无密钥则按「自定义关键词」或「IP 白名单」方式。
// 若配置了 AtMobiles（被 @ 的群成员手机号），content 中追加 "@手机号" 并在 at.atMobiles 列出，
// 对应钉钉 text 消息的 @ 成员能力。
func (s *NotificationService) sendDingTalk(cfg *models.NotificationConfig, title, content string) error {
	payload := map[string]interface{}{
		"msgtype": "text",
		"text":    map[string]string{"content": title + "\n\n" + content},
	}

	if mobiles := cfg.AtMobileList(); len(mobiles) > 0 {
		var b strings.Builder
		b.WriteString(title)
		b.WriteString("\n\n")
		b.WriteString(content)
		for _, m := range mobiles {
			b.WriteString("\n@" + m)
		}
		payload["text"] = map[string]string{"content": b.String()}
		payload["at"] = map[string]interface{}{
			"atMobiles": mobiles,
			"isAtAll":   false,
		}
	}

	body, _ := json.Marshal(payload)

	u := cfg.Webhook
	if cfg.Secret != "" {
		ts := time.Now().UnixNano() / int64(time.Millisecond)
		sign := dingSign(cfg.Secret, ts)
		sep := "?"
		if strings.Contains(u, "?") {
			sep = "&"
		}
		u = fmt.Sprintf("%s%stimestamp=%d&sign=%s", u, sep, ts, url.QueryEscape(sign))
	}

	resp, err := notifyHTTPClient.Post(u, "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	var r struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return fmt.Errorf("解析钉钉响应失败: %w", err)
	}
	if r.ErrCode != 0 {
		return fmt.Errorf("钉钉推送失败: %s", r.ErrMsg)
	}
	return nil
}

// sendServerChan 推送微信方糖 Server酱（sctapi.ftqq.com）。
// 文档：POST {sendkey}.send，表单字段 title / desp。
func (s *NotificationService) sendServerChan(cfg *models.NotificationConfig, title, content string) error {
	form := url.Values{}
	form.Set("title", title)
	form.Set("desp", content)

	resp, err := notifyHTTPClient.PostForm(cfg.Webhook, form)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	var r struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return fmt.Errorf("解析方糖响应失败: %w", err)
	}
	if r.Code != 0 {
		return fmt.Errorf("方糖推送失败: %s", r.Message)
	}
	return nil
}

// dingSign 钉钉加签：HmacSHA256(base64)，参与签名的串为 "timestamp\nsecret"。
func dingSign(secret string, timestamp int64) string {
	stringToSign := fmt.Sprintf("%d\n%s", timestamp, secret)
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(stringToSign))
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}

// ---------- 聚合推送 ----------
// PushAlerts 聚合当前安全库存预警与保质期提醒，推送到所有「启用且勾选了对应类型」的渠道。
// 这是「一键推送预警」与定时巡检的核心入口；crontab 调此接口即可实现周期推送。
func (s *NotificationService) PushAlerts() (*dto.NotifyResult, error) {
	safety, err := s.invSvc.SafetyStockAlert()
	if err != nil {
		return nil, err
	}
	expiry, err := s.invSvc.ExpiryReminder(7)
	if err != nil {
		return nil, err
	}

	res := &dto.NotifyResult{SafetyCount: len(safety), ExpiryCount: len(expiry)}
	if len(safety) == 0 && len(expiry) == 0 {
		res.Details = append(res.Details, "当前无安全库存预警与保质期提醒")
		return res, nil
	}

	cfgs, err := s.repo.ListEnabled()
	if err != nil {
		return nil, err
	}
	if len(cfgs) == 0 {
		res.Details = append(res.Details, "未配置任何启用中的通知渠道")
		return res, nil
	}

	title := "【小石面包店】库存预警"
	hasSafety := len(safety) > 0
	hasExpiry := len(expiry) > 0

	for i := range cfgs {
		cfg := cfgs[i]
		// 该渠道未勾选任何相关预警类型 → 跳过
		if !cfg.NotifySafetyStock && !cfg.NotifyExpiry {
			continue
		}
		var b strings.Builder
		if cfg.NotifySafetyStock && hasSafety {
			b.WriteString(fmt.Sprintf("🔴 安全库存预警（%d 项）\n", len(safety)))
			for _, it := range safety {
				b.WriteString(fmt.Sprintf("· %s：当前 %.2f %s / 安全线 %.2f（缺口 %.2f）\n",
					it.MaterialName, it.CurrentQty, it.Unit, it.SafetyStock, it.Gap))
			}
		}
		if cfg.NotifyExpiry && hasExpiry {
			if b.Len() > 0 {
				b.WriteString("\n")
			}
			b.WriteString(fmt.Sprintf("🟠 保质期提醒（%d 项）\n", len(expiry)))
			for _, it := range expiry {
				tag := "剩 " + strconv.Itoa(it.DaysLeft) + " 天"
				if it.DaysLeft < 0 {
					tag = "已过期 " + strconv.Itoa(-it.DaysLeft) + " 天"
				}
				b.WriteString(fmt.Sprintf("· 批次%s %s：剩余 %.2f，过期 %s（%s）\n",
					it.BatchNo, it.MaterialName, it.Remaining, it.ExpiryDate, tag))
			}
		}
		if b.Len() == 0 {
			continue // 该渠道勾选的类型当前没有数据
		}
		if err := s.Send(&cfg, title, b.String()); err != nil {
			res.Failed++
			res.Details = append(res.Details, fmt.Sprintf("[%s] %s 推送失败：%s", channelLabel(cfg.Channel), cfg.Name, err.Error()))
		} else {
			res.Sent++
			res.Details = append(res.Details, fmt.Sprintf("[%s] %s 推送成功", channelLabel(cfg.Channel), cfg.Name))
		}
	}
	return res, nil
}

// SendTest 向指定渠道发送一条测试消息，便于上线前验证配置。
func (s *NotificationService) SendTest(id uint) error {
	cfg, err := s.repo.Find(id)
	if err != nil {
		return err
	}
	title := "【小石面包店】通知测试"
	content := "这是一条来自「面包店管理系统」的测试消息。\n若您收到，说明 " + channelLabel(cfg.Channel) + " 渠道配置正确 ✓"
	return s.Send(cfg, title, content)
}

func channelLabel(ch string) string {
	switch ch {
	case "dingtalk":
		return "钉钉"
	case "serverchan":
		return "微信方糖"
	default:
		return ch
	}
}

func toConfigDTO(c *models.NotificationConfig) dto.NotificationConfigDTO {
	return dto.NotificationConfigDTO{
		ID:                c.ID,
		Channel:           c.Channel,
		Name:              c.Name,
		Webhook:           c.Webhook,
		Enabled:           c.Enabled,
		NotifySafetyStock: c.NotifySafetyStock,
		NotifyExpiry:      c.NotifyExpiry,
		AtMobiles:         c.AtMobileList(),
		CreatedAt:         c.CreatedAt,
		UpdatedAt:         c.UpdatedAt,
	}
}

// joinMobiles 将手机号切片合并为逗号分隔字符串（去空、去空格），便于存库。
func joinMobiles(m []string) string {
	out := make([]string, 0, len(m))
	for _, x := range m {
		x = strings.TrimSpace(x)
		if x != "" {
			out = append(out, x)
		}
	}
	return strings.Join(out, ",")
}
