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

// FetchWorker 抓取调度任务：以固定间隔执行抓取，并提供手动触发入口。
type FetchWorker struct {
	fetch   *service.FetchService
	feedSvc *service.FeedService
	cron    *cron.Cron
	sched   string
}

// NewFetchWorker 构造抓取任务。
func NewFetchWorker(fetch *service.FetchService, feedSvc *service.FeedService, schedule string) *FetchWorker {
	return &FetchWorker{
		fetch:   fetch,
		feedSvc: feedSvc,
		cron:    cron.New(cron.WithChain(cron.Recover(cron.DefaultLogger))),
		sched:   schedule,
	}
}

// Start 注册定时任务并启动 cron。
func (w *FetchWorker) Start() error {
	if _, err := w.cron.AddFunc(w.sched, w.runOnce); err != nil {
		return fmt.Errorf("注册抓取任务失败: %w", err)
	}
	w.cron.Start()
	logger.L.Info("抓取任务已启动", zap.String("schedule", w.sched))
	return nil
}

// Stop 优雅停止 cron。
func (w *FetchWorker) Stop() {
	if w.cron != nil {
		ctx := w.cron.Stop()
		<-ctx.Done()
	}
}

// RunOnce 执行一次完整抓取循环。供外部手动调用。
func (w *FetchWorker) RunOnce(ctx context.Context) {
	w.runOnceWithCtx(ctx)
}

// runOnce 使用默认上下文执行。
func (w *FetchWorker) runOnce() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	w.runOnceWithCtx(ctx)
}

// runOnceWithCtx 执行抓取并记录统计。
func (w *FetchWorker) runOnceWithCtx(ctx context.Context) {
	logger.L.Info("抓取任务开始执行")
	sums := w.fetch.FetchAll(ctx)

	var totalNew, totalAll, failed int
	for _, s := range sums {
		if !s.Success {
			failed++
			continue
		}
		totalNew += s.NewCount
		totalAll += s.TotalCount
	}
	logger.L.Info("抓取任务结束",
		zap.Int("feeds", len(sums)),
		zap.Int("failed", failed),
		zap.Int("new_articles", totalNew),
		zap.Int("total_articles", totalAll),
	)
	if len(sums) == 0 {
		logger.L.Warn("抓取任务没有返回订阅源结果")
	}
}

// RunHealthOnce 执行一次全量健康检查。
func (w *FetchWorker) RunHealthOnce(ctx context.Context) {
	feeds, _, err := w.feedSvc.ListFeeds(true, "", 1, 100000)
	if err != nil {
		logger.L.Error("健康检查列出订阅源失败", zap.Error(err))
		return
	}
	for _, f := range feeds {
		select {
		case <-ctx.Done():
			return
		default:
		}
		if _, err := w.feedSvc.CheckHealth(ctx, f.ID); err != nil {
			logger.L.Warn("健康检查失败",
				zap.String("feed_id", f.ID),
				zap.String("url", f.URL),
				zap.Error(err),
			)
		}
	}
	logger.L.Info("健康检查完成", zap.Int("feeds", len(feeds)))
}
