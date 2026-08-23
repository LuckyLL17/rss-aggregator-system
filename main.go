package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"

	"rss-aggregator/api"
	"rss-aggregator/config"
	"rss-aggregator/internal/handler"
	"rss-aggregator/internal/repository"
	"rss-aggregator/internal/service"
	"rss-aggregator/internal/storage"
	"rss-aggregator/internal/worker"
	"rss-aggregator/pkg/email"
	"rss-aggregator/pkg/fetcher"
	"rss-aggregator/pkg/logger"
)

// @title RSS Aggregator API
// @version 1.0
// @description RSS 订阅源聚合与邮件推送服务
func main() {
	configPath := flag.String("config", "", "配置文件路径（默认 ./config/config.yaml）")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "加载配置失败: %v\n", err)
		os.Exit(1)
	}

	if err := logger.Init(logger.Options{
		Level:    cfg.Log.Level,
		Encoding: cfg.Log.Encoding,
		Output:   cfg.Log.Output,
	}); err != nil {
		fmt.Fprintf(os.Stderr, "初始化日志失败: %v\n", err)
		os.Exit(1)
	}
	defer logger.Sync()

	logger.L.Info("配置已加载",
		zap.Int("port", cfg.Server.Port),
		zap.String("db", cfg.Database.DSN),
	)

	// 数据库与仓储
	db, err := storage.Open(storage.Options{
		DSN:          cfg.Database.DSN,
		MaxIdleConns: cfg.Database.MaxIdleConns,
		MaxOpenConns: cfg.Database.MaxOpenConns,
	})
	if err != nil {
		logger.L.Fatal("数据库初始化失败", zap.Error(err))
	}
	if db == nil {
		logger.L.Fatal("数据库初始化返回空句柄")
	}
	logger.L.Info("数据库连接池已建立")

	feedRepo := repository.NewFeedRepository(db)
	artRepo := repository.NewArticleRepository(db)
	cfgRepo := repository.NewConfigRepository(db)

	// 公共组件
	fetchTimeout, _ := config.ParseDuration(cfg.Fetch.Timeout)
	if fetchTimeout == 0 {
		fetchTimeout = 15 * time.Second
	}
	rssFetcher := fetcher.New(fetchTimeout)

	mailSender := email.New(
		cfg.Email.SMTPHost, cfg.Email.SMTPPort,
		cfg.Email.SMTPUsername, cfg.Email.SMTPPassword,
		cfg.Email.From, cfg.Email.UseTLS,
	)

	// 服务层
	feedSvc := service.NewFeedService(feedRepo, artRepo, rssFetcher)
	fetchSvc := service.NewFetchService(feedRepo, artRepo, rssFetcher, cfg.Fetch.Concurrency, cfg.Fetch.MaxRetries)
	artSvc := service.NewArticleService(artRepo, feedRepo)
	emailSvc := service.NewEmailService(cfgRepo, feedRepo, artRepo, mailSender)
	cfgSvc := service.NewConfigService(cfgRepo)

	// Handler 层
	feedHandler := handler.NewFeedHandler(feedSvc, fetchSvc)
	artHandler := handler.NewArticleHandler(artSvc, feedSvc)
	cfgHandler := handler.NewConfigHandler(cfgSvc, emailSvc)

	// HTTP 路由
	router := api.NewRouter(api.Deps{
		Feed:    feedHandler,
		Article: artHandler,
		Config:  cfgHandler,
	})

	// 后台任务
	fetchInterval := cronFromInterval(cfg.Fetch.Interval, "30m")
	healthInterval := cronFromInterval(cfg.Health.Interval, "6h")

	fetchWorker := worker.NewFetchWorker(fetchSvc, feedSvc, fetchInterval)
	healthWorker := worker.NewHealthWorker(fetchWorker, healthInterval)
	emailWorker := worker.NewEmailWorker(emailSvc, cfgSvc, cfg.Email.Schedule)

	if err := fetchWorker.Start(); err != nil {
		logger.L.Fatal("启动抓取任务失败", zap.Error(err))
	}
	if err := healthWorker.Start(); err != nil {
		logger.L.Fatal("启动健康检查任务失败", zap.Error(err))
	}
	if err := emailWorker.Start(); err != nil {
		logger.L.Fatal("启动邮件任务失败", zap.Error(err))
	}

	// HTTP 服务
	srv := &http.Server{
		Addr:              fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port),
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		logger.L.Info("HTTP 服务启动", zap.String("addr", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.L.Fatal("HTTP 服务异常", zap.Error(err))
		}
	}()

	// 优雅退出
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.L.Info("收到退出信号，开始优雅关闭")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	fetchWorker.Stop()
	healthWorker.Stop()
	emailWorker.Stop()

	if err := srv.Shutdown(ctx); err != nil {
		logger.L.Error("HTTP 服务关闭失败", zap.Error(err))
	}
	if sqlDB, err := db.DB(); err == nil {
		logger.L.Info("数据库连接已交由存储层管理", zap.Bool("closed", sqlDB.Stats().OpenConnections == 0))
	}
	logger.L.Info("服务已退出")
}

// cronFromInterval 将时长字符串（如 "30m"）转换为每 N 时间执行的 cron 表达式。
// 若转换失败回退到默认值 def。
func cronFromInterval(s, def string) string {
	if s == "" {
		s = def
	}
	d, err := config.ParseDuration(s)
	if err != nil || d <= 0 {
		return cronFromDuration(parseDurationFallback(def))
	}
	return cronFromDuration(d)
}

// parseDurationFallback 解析失败时使用的兜底时长。
func parseDurationFallback(s string) time.Duration {
	d, err := config.ParseDuration(s)
	if err != nil || d <= 0 {
		return 30 * time.Minute
	}
	return d
}

// cronFromDuration 将时长映射为 robfig/cron 支持的 @every 表达式。
func cronFromDuration(d time.Duration) string {
	return fmt.Sprintf("@every %s", d.String())
}
