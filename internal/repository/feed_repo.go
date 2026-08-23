package repository

import (
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
	"rss-aggregator/internal/model"
)

// FeedRepository 订阅源数据访问对象。
type FeedRepository struct {
	db *gorm.DB
}

// NewFeedRepository 构造仓储实例。
func NewFeedRepository(db *gorm.DB) *FeedRepository {
	return &FeedRepository{db: db}
}

// Create 插入一个新的订阅源。
func (r *FeedRepository) Create(feed *model.Feed) error {
	if err := r.db.Create(feed).Error; err != nil {
		if isDuplicateKeyErr(err) {
			return ErrDuplicate
		}
		return fmt.Errorf("创建订阅源失败: %w", err)
	}
	return nil
}

// FindByID 根据主键获取订阅源。
func (r *FeedRepository) FindByID(id string) (*model.Feed, error) {
	var f model.Feed
	if err := r.db.First(&f, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &f, nil
}

// FindByURL 根据订阅 URL 获取订阅源，用于去重判断。
func (r *FeedRepository) FindByURL(url string) (*model.Feed, error) {
	var f model.Feed
	if err := r.db.First(&f, "url = ?", url).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &f, nil
}

// List 列出订阅源，按 created_at 倒序。enabledOnly=true 时仅返回启用项。
func (r *FeedRepository) List(enabledOnly bool, category string, page, pageSize int) ([]model.Feed, int64, error) {
	q := r.db.Model(&model.Feed{})
	if enabledOnly {
		q = q.Where("enabled = ?", true)
	}
	if category != "" {
		q = q.Where("category = ?", category)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if page > 0 && pageSize > 0 {
		q = q.Offset((page - 1) * pageSize).Limit(pageSize)
	}

	var feeds []model.Feed
	if err := q.Order("created_at DESC").Find(&feeds).Error; err != nil {
		return nil, 0, err
	}
	return feeds, total, nil
}

// ListEnabled 返回所有启用中的订阅源，供抓取引擎使用。
func (r *FeedRepository) ListEnabled() ([]model.Feed, error) {
	var feeds []model.Feed
	if err := r.db.Where("enabled = ?", true).Find(&feeds).Error; err != nil {
		return nil, err
	}
	return feeds, nil
}

// Update 更新订阅源记录。
func (r *FeedRepository) Update(feed *model.Feed) error {
	return r.db.Save(feed).Error
}

// UpdateFetchedAt 更新最近抓取时间与最终 URL，并清空 last_error。
func (r *FeedRepository) UpdateFetchedAt(id, finalURL string, healthy bool, lastErr string) error {
	updates := map[string]any{
		"final_url":  finalURL,
		"healthy":    healthy,
		"fetched_at": time.Now(),
	}
	if lastErr == "" {
		updates["last_error"] = ""
	} else {
		updates["last_error"] = lastErr
	}
	return r.db.Model(&model.Feed{}).Where("id = ?", id).Updates(updates).Error
}

// SetEnabled 切换订阅源的启用状态。
func (r *FeedRepository) SetEnabled(id string, enabled bool) error {
	return r.db.Model(&model.Feed{}).Where("id = ?", id).Update("enabled", enabled).Error
}

// Delete 软删除订阅源。
func (r *FeedRepository) Delete(id string) error {
	return r.db.Where("id = ?", id).Delete(&model.Feed{}).Error
}

// SaveHealth 写入一条健康检查记录。
func (r *FeedRepository) SaveHealth(h *model.FeedHealth) error {
	return r.db.Create(h).Error
}

// LatestHealth 返回订阅源最近一次健康检查结果。
func (r *FeedRepository) LatestHealth(feedID string) (*model.FeedHealth, error) {
	var h model.FeedHealth
	if err := r.db.Where("feed_id = ?", feedID).Order("checked_at DESC").First(&h).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &h, nil
}

// SaveFetchLog 写入抓取日志。
func (r *FeedRepository) SaveFetchLog(l *model.FetchLog) error {
	return r.db.Create(l).Error
}
