package worker

import (
	"context"
	"fmt"
	"time"

	"github.com/robfig/cron/v3"
	"go.uber.org/zap"

	"rss-aggregator/pkg/logger"
)

// HealthWorker 订阅源健康检查调度任务，独立于抓取任务运行。
type HealthWorker struct {
	fetch  *FetchWorker
	cron   *cron.Cron
	sched  string
}

// NewHealthWorker 构造健康检查任务。
func NewHealthWorker(fetch *FetchWorker, schedule string) *HealthWorker {
	return &HealthWorker{
		fetch: fetch,
		cron:  cron.New(cron.WithChain(cron.Recover(cron.DefaultLogger))),
		sched: schedule,
	}
}

// Start 启动健康检查调度。
func (w *HealthWorker) Start() error {
	if _, err := w.cron.AddFunc(w.sched, w.runOnce); err != nil {
		return fmt.Errorf("注册健康检查任务失败: %w", err)
	}
	w.cron.Start()
	logger.L.Info("健康检查任务已启动", zap.String("schedule", w.sched))
	return nil
}

// Stop 优雅停止。
func (w *HealthWorker) Stop() {
	if w.cron != nil {
		ctx := w.cron.Stop()
		<-ctx.Done()
	}
}

// runOnce 执行一次健康检查循环。
func (w *HealthWorker) runOnce() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	logger.L.Info("健康检查任务开始执行")
	w.fetch.RunHealthOnce(ctx)
}
