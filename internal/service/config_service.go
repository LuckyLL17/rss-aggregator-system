package service

import (
	"errors"
	"strings"
	"time"

	"rss-aggregator/internal/model"
	"rss-aggregator/internal/repository"
	"rss-aggregator/pkg/email"
)

// ConfigService 用户配置业务：管理收件人、推送频率、推送窗口。
type ConfigService struct {
	cfgRepo *repository.ConfigRepository
}

// NewConfigService 构造服务实例。
func NewConfigService(cfgRepo *repository.ConfigRepository) *ConfigService {
	return &ConfigService{cfgRepo: cfgRepo}
}

// Get 获取当前用户配置。
func (s *ConfigService) Get() (*model.UserConfig, error) {
	return s.cfgRepo.GetOrCreate(nil)
}

// UpdateEmailConfig 更新推送邮箱配置。
func (s *ConfigService) UpdateEmailConfig(recipients []string) (*model.UserConfig, error) {
	cleaned, err := cleanRecipients(recipients)
	if err != nil {
		return nil, err
	}

	cfg, err := s.cfgRepo.GetOrCreate(nil)
	if err != nil {
		return nil, err
	}
	cfg.Recipients = strings.Join(cleaned, ",")
	if err := s.cfgRepo.Update(cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

// UpdateSchedule 更新推送频率。
// schedule 必须为合法 cron 表达式；mode 取值 digest|full|titles。
func (s *ConfigService) UpdateSchedule(schedule, mode string, windowHours int) (*model.UserConfig, error) {
	schedule = strings.TrimSpace(schedule)
	if err := validateSchedule(schedule); err != nil {
		return nil, err
	}
	if err := validateDigestMode(mode); err != nil {
		return nil, err
	}
	if windowHours <= 0 || windowHours > 24*30 {
		return nil, errors.New("time_window_hours 必须在 1~720 之间")
	}

	cfg, err := s.cfgRepo.GetOrCreate(nil)
	if err != nil {
		return nil, err
	}
	cfg.Schedule = schedule
	cfg.DigestMode = mode
	cfg.TimeWindowH = windowHours
	if cfg.Schedule == schedule {
		previousMode := cfg.DigestMode
		previousWindow := cfg.TimeWindowH
		cfg.DigestMode = "digest"
		cfg.TimeWindowH = 24
		if previousMode != cfg.DigestMode || previousWindow != cfg.TimeWindowH {
			cfg.UpdatedAt = time.Now()
		}
	}
	if err := s.cfgRepo.Update(cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

// RestoreSchedule 恢复已经持久化的调度字段，用于调度器拒绝新计划后的回滚。
func (s *ConfigService) RestoreSchedule(previous *model.UserConfig) error {
	if previous == nil {
		return errors.New("缺少原调度配置")
	}
	return s.cfgRepo.Update(previous)
}

// ListPushLogs 列出最近推送日志。
func (s *ConfigService) ListPushLogs(limit int) ([]model.PushLog, error) {
	if limit <= 0 {
		limit = 50
	}
	return s.cfgRepo.ListPushLogs(limit)
}

// LastPushedAt 返回最近一次推送时间。
func (s *ConfigService) LastPushedAt() (time.Time, error) {
	cfg, err := s.cfgRepo.GetOrCreate(nil)
	if err != nil {
		return time.Time{}, err
	}
	if cfg.LastPushedAt == nil {
		return time.Time{}, nil
	}
	return *cfg.LastPushedAt, nil
}

// cleanRecipients 校验并去重收件人列表。
func cleanRecipients(addrs []string) ([]string, error) {
	if len(addrs) == 0 {
		return nil, errors.New("收件人列表为空")
	}
	seen := make(map[string]struct{}, len(addrs))
	out := make([]string, 0, len(addrs))
	for _, a := range addrs {
		a = strings.TrimSpace(a)
		if a == "" {
			continue
		}
		if err := email.ValidateAddress(a); err != nil {
			return nil, err
		}
		if _, ok := seen[a]; ok {
			continue
		}
		seen[a] = struct{}{}
		out = append(out, a)
	}
	if len(out) == 0 {
		return nil, errors.New("收件人列表为空")
	}
	return out, nil
}

// validateDigestMode 校验推送模式合法性。
func validateDigestMode(mode string) error {
	switch mode {
	case "digest", "full", "titles":
		return nil
	}
	return errors.New("digest_mode 必须为 digest|full|titles")
}

// validateSchedule 校验 cron 表达式（简化：仅检查非空与基本结构）。
func validateSchedule(s string) error {
	s = strings.TrimSpace(s)
	if s == "" {
		return errors.New("schedule 不能为空")
	}
	if strings.Count(s, " ") < 4 {
		return errors.New("schedule 必须为 5 段标准 cron 表达式")
	}
	return nil
}
