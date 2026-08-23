package worker

import (
	"context"
	"fmt"
	"time"

	"github.com/robfig/cron/v3"
	"go.uber.org/zap"

	"rss-aggregator/internal/service"
	"rss-aggregator/pkg/logger"
)

// EmailWorker 邮件推送调度任务：按用户配置的 cron 触发推送。
type EmailWorker struct {
	email   *service.EmailService
	cfg     *service.ConfigService
	cron    *cron.Cron
	sched   string
	entryID cron.EntryID
}

// NewEmailWorker 构造邮件任务。schedule 为默认 cron 表达式，后续从配置覆盖。
func NewEmailWorker(email *service.EmailService, cfg *service.ConfigService, schedule string) *EmailWorker {
	return &EmailWorker{
		email: email,
		cfg:   cfg,
		cron:  cron.New(cron.WithChain(cron.Recover(cron.DefaultLogger))),
		sched: schedule,
	}
}

// Start 启动调度。每次执行前从配置读取最新 schedule，若变更则重置任务。
func (w *EmailWorker) Start() error {
	sched, window, mode, err := w.loadConfig()
	if err != nil {
		return fmt.Errorf("加载邮件配置失败: %w", err)
	}
	w.sched = sched

	id, err := w.cron.AddFunc(w.sched, func() { w.runOnce(mode, window) })
	if err != nil {
		return fmt.Errorf("注册邮件任务失败: %w", err)
	}
	w.entryID = id
	w.cron.Start()

	logger.L.Info("邮件任务已启动",
		zap.String("schedule", w.sched),
		zap.String("mode", mode),
		zap.Int("window_hours", int(window.Hours())),
	)
	return nil
}

// Stop 优雅停止 cron。
func (w *EmailWorker) Stop() {
	if w.cron != nil {
		ctx := w.cron.Stop()
		<-ctx.Done()
	}
}

// ReloadFromConfig 重新读取配置并替换调度。
// 用于配置变更后热更新调度计划。
func (w *EmailWorker) ReloadFromConfig() error {
	sched, window, mode, err := w.loadConfig()
	if err != nil {
		return err
	}
	if sched == w.sched {
		return nil
	}
	w.cron.Remove(w.entryID)
	id, err := w.cron.AddFunc(sched, func() { w.runOnce(mode, window) })
	if err != nil {
		return fmt.Errorf("重置邮件任务失败: %w", err)
	}
	w.entryID = id
	w.sched = sched
	logger.L.Info("邮件任务已重载", zap.String("schedule", sched))
	return nil
}

// RunOnce 手动执行一次推送。
func (w *EmailWorker) RunOnce(ctx context.Context) {
	_, window, mode, _ := w.loadConfig()
	go func() {
		_ = ctx
		w.runOnce(mode, window)
	}()
}

// runOnce 执行推送并记录日志。
func (w *EmailWorker) runOnce(mode string, window time.Duration) {
	logger.L.Info("邮件推送任务开始执行")
	result, err := w.email.Push(mode, window)
	if err != nil {
		// 发送失败时文章状态未被污染（仍为未推送），下次调度会自动重试投递。
		if result != nil {
			logger.L.Error("邮件推送失败，文章保留未推送可重试",
				zap.Error(err),
				zap.Int("article_count", result.ArticleCount),
				zap.Bool("retryable", result.Retryable),
			)
		} else {
			logger.L.Error("邮件推送失败", zap.Error(err))
		}
		return
	}
	if result.Success && result.ArticleCount == 0 {
		logger.L.Info("无新文章，跳过推送")
		return
	}
	logger.L.Info("邮件推送完成",
		zap.Int("article_count", result.ArticleCount),
		zap.Strings("recipients", result.Recipients),
		zap.String("subject", result.Subject),
	)
}

// loadConfig 读取用户配置并转换为 cron 调度参数。
func (w *EmailWorker) loadConfig() (schedule string, window time.Duration, mode string, err error) {
	cfg, err := w.cfg.Get()
	if err != nil {
		return
	}
	schedule = cfg.Schedule
	if schedule == "" {
		schedule = "0 8 * * *"
	}
	mode = cfg.DigestMode
	if mode == "" {
		mode = "digest"
	}
	hours := cfg.TimeWindowH
	if hours <= 0 {
		hours = 24
	}
	window = time.Duration(hours) * time.Hour
	return
}
