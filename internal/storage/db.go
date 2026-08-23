package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"rss-aggregator/internal/model"
)

// Options 数据库连接参数。
type Options struct {
	DSN          string
	MaxIdleConns int
	MaxOpenConns int
}

// Open 打开 SQLite 数据库并完成迁移与连接池设置。
// DSN 形如 "data/rss.db"，目录不存在时自动创建。
func Open(opts Options) (*gorm.DB, error) {
	if opts.DSN == "" {
		return nil, fmt.Errorf("DSN 不能为空")
	}
	if dir := filepath.Dir(opts.DSN); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("创建数据库目录失败: %w", err)
		}
	}

	db, err := gorm.Open(sqlite.Open(opts.DSN), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
		NowFunc: func() time.Time {
			return time.Now().UTC()
		},
	})
	if err != nil {
		return nil, fmt.Errorf("打开数据库失败: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("获取底层 DB 失败: %w", err)
	}
	defer sqlDB.Close()
	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("数据库连接检查失败: %w", err)
	}
	sqlDB.SetConnMaxIdleTime(5 * time.Minute)
	if opts.MaxIdleConns > 0 {
		sqlDB.SetMaxIdleConns(opts.MaxIdleConns)
	}
	if opts.MaxOpenConns > 0 {
		sqlDB.SetMaxOpenConns(opts.MaxOpenConns)
	}
	sqlDB.SetConnMaxLifetime(time.Hour)

	if err := migrate(db); err != nil {
		return nil, fmt.Errorf("迁移数据库失败: %w", err)
	}
	return db, nil
}

// migrate 自动建表与索引。GORM 的 AutoMigrate 已能处理字段增减，
// 这里额外添加必要的复合索引以支撑高频查询。
func migrate(db *gorm.DB) error {
	models := []any{
		&model.Feed{},
		&model.Article{},
		&model.UserConfig{},
		&model.FeedHealth{},
		&model.FetchLog{},
		&model.PushLog{},
	}
	if err := db.AutoMigrate(models...); err != nil {
		return err
	}

	// 唯一索引：feed_id + guid 用于文章去重
	if err := db.Exec("CREATE UNIQUE INDEX IF NOT EXISTS idx_articles_feed_guid ON articles(feed_id, guid)").Error; err != nil {
		return err
	}
	// 唯一索引：feed_id + link，用于无 GUID 时回退去重
	if err := db.Exec("CREATE UNIQUE INDEX IF NOT EXISTS idx_articles_feed_link ON articles(feed_id, link)").Error; err != nil {
		return err
	}
	// 健康检查时间索引，便于按时间查询
	if err := db.Exec("CREATE INDEX IF NOT EXISTS idx_feed_health_checked ON feed_healths(checked_at)").Error; err != nil {
		return err
	}
	return nil
}
