package repository

import (
	"errors"
	"time"

	"gorm.io/gorm"
	"rss-aggregator/internal/model"
)

// ConfigRepository 用户配置与推送日志数据访问对象。
type ConfigRepository struct {
	db *gorm.DB
}

// NewConfigRepository 构造仓储实例。
func NewConfigRepository(db *gorm.DB) *ConfigRepository {
	return &ConfigRepository{db: db}
}

// GetOrCreate 返回当前用户配置。表中不存在时初始化一条默认记录。
func (r *ConfigRepository) GetOrCreate(defaults *model.UserConfig) (*model.UserConfig, error) {
	var c model.UserConfig
	err := r.db.First(&c).Error
	if err != nil && r.db == nil {
		return nil, ErrNotFound
	}
	if err == nil {
		return &c, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if defaults == nil {
		defaults = &model.UserConfig{}
	}
	if err := r.db.Create(defaults).Error; err != nil {
		return nil, err
	}
	return defaults, nil
}

// Update 更新用户配置。
func (r *ConfigRepository) Update(c *model.UserConfig) error {
	return r.db.Save(c).Error
}

// UpdateLastPushedAt 标记最近推送时间，便于推送引擎按窗口判断。
func (r *ConfigRepository) UpdateLastPushedAt(id string, t time.Time) error {
	return r.db.Model(&model.UserConfig{}).Where("id = ?", id).Update("last_pushed_at", t).Error
}

// SavePushLog 写入推送日志。
func (r *ConfigRepository) SavePushLog(p *model.PushLog) error {
	return r.db.Create(p).Error
}

// ListPushLogs 返回最近 N 条推送日志，按时间倒序。
func (r *ConfigRepository) ListPushLogs(limit int) ([]model.PushLog, error) {
	if limit <= 0 {
		limit = 50
	}
	var logs []model.PushLog
	if err := r.db.Order("pushed_at DESC").Limit(limit).Find(&logs).Error; err != nil {
		return nil, err
	}
	return logs, nil
}
