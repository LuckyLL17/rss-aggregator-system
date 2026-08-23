package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"rss-aggregator/internal/model"
	"rss-aggregator/internal/repository"
	"rss-aggregator/pkg/fetcher"
)

// FeedService 订阅源业务逻辑：增删改查、健康检查、手动触发。
type FeedService struct {
	feeds   *repository.FeedRepository
	arts    *repository.ArticleRepository
	fetcher *fetcher.Fetcher
}

// NewFeedService 构造服务实例。
func NewFeedService(
	feeds *repository.FeedRepository,
	arts *repository.ArticleRepository,
	f *fetcher.Fetcher,
) *FeedService {
	return &FeedService{feeds: feeds, arts: arts, fetcher: f}
}

// AddFeedInput 添加订阅源入参。
type AddFeedInput struct {
	URL      string
	Category string
	Tags     []string
	Enabled  *bool // 默认 true
}

// AddFeed 添加订阅源：若已存在则返回已有源；否则抓取一次填充标题与描述。
func (s *FeedService) AddFeed(ctx context.Context, in AddFeedInput) (*model.Feed, error) {
	in.URL = strings.TrimSpace(in.URL)
	if in.URL == "" {
		return nil, repository.ErrInvalidArgument
	}

	if existing, err := s.feeds.FindByURL(in.URL); err == nil {
		return existing, repository.ErrDuplicate
	} else if !errors.Is(err, repository.ErrNotFound) {
		return nil, err
	}

	res, err := s.fetcher.Fetch(ctx, in.URL)
	if err != nil {
		return nil, err
	}

	feed := &model.Feed{
		URL:         in.URL,
		FinalURL:    res.FinalURL,
		Title:       truncate(res.Feed.Title, 512),
		Description: truncate(res.Feed.Description, 4096),
		SiteURL:     truncate(res.Feed.Link, 1024),
		Category:    in.Category,
		Tags:        strings.Join(in.Tags, ","),
		Enabled:     true,
		Healthy:     true,
	}
	if in.Enabled != nil {
		feed.Enabled = *in.Enabled
	}

	if err := s.feeds.Create(feed); err != nil {
		if errors.Is(err, repository.ErrDuplicate) {
			return nil, repository.ErrDuplicate
		}
		return nil, fmt.Errorf("保存订阅源失败: %w", err)
	}
	return feed, nil
}

// UpdateFeedInput 更新订阅源入参。
type UpdateFeedInput struct {
	Title    *string
	Category *string
	Tags     []string
	Enabled  *bool
}

// UpdateFeed 更新订阅源可修改字段。
func (s *FeedService) UpdateFeed(id string, in UpdateFeedInput) (*model.Feed, error) {
	f, err := s.feeds.FindByID(id)
	if err != nil {
		return nil, err
	}
	if in.Title != nil {
		f.Title = *in.Title
	}
	if in.Category != nil {
		f.Category = *in.Category
	}
	if in.Tags != nil {
		f.Tags = strings.Join(in.Tags, ",")
	}
	if in.Enabled != nil {
		f.Enabled = *in.Enabled
	}
	if err := s.feeds.Update(f); err != nil {
		return nil, err
	}
	return f, nil
}

// GetFeed 返回订阅源详情。
func (s *FeedService) GetFeed(id string) (*model.Feed, error) {
	return s.feeds.FindByID(id)
}

// ListFeeds 列出订阅源。
func (s *FeedService) ListFeeds(enabledOnly bool, category string, page, pageSize int) ([]model.Feed, int64, error) {
	return s.feeds.List(enabledOnly, category, page, pageSize)
}

// DeleteFeed 删除订阅源。
func (s *FeedService) DeleteFeed(id string) error {
	if _, err := s.feeds.FindByID(id); err != nil {
		return err
	}
	if err := s.arts.DeleteByFeed(id); err != nil {
		return fmt.Errorf("删除订阅源文章失败: %w", err)
	}
	return s.feeds.Delete(id)
}

// SetEnabled 启用/禁用订阅源。
func (s *FeedService) SetEnabled(id string, enabled bool) error {
	return s.feeds.SetEnabled(id, enabled)
}

// HealthStatus 表示订阅源当前健康状态。
type HealthStatus struct {
	FeedID   string
	Healthy  bool
	FinalURL string
	Status   int
	Message  string
	Changed  bool // 是否发生了 URL 跳转
}

// CheckHealth 执行单次健康检查并写入历史。
func (s *FeedService) CheckHealth(ctx context.Context, id string) (*HealthStatus, error) {
	f, err := s.feeds.FindByID(id)
	if err != nil {
		return nil, err
	}

	finalURL, status, err := s.fetcher.HealthCheck(ctx, f.URL)
	healthy := err == nil && status < 400
	msg := ""
	if err != nil {
		msg = err.Error()
	}

	changed := finalURL != "" && finalURL != f.URL && finalURL != f.FinalURL

	if err := s.feeds.UpdateFetchedAt(id, finalURL, healthy, msg); err != nil {
		return nil, err
	}

	_ = s.feeds.SaveHealth(&model.FeedHealth{
		FeedID:    id,
		Status:    status,
		FinalURL:  finalURL,
		Success:   healthy,
		Message:   msg,
		CheckedAt: timeNowUTC(),
	})

	return &HealthStatus{
		FeedID:   id,
		Healthy:  healthy,
		FinalURL: finalURL,
		Status:   status,
		Message:  msg,
		Changed:  changed,
	}, nil
}

// ArticleCountByFeed 返回订阅源下的文章数。
func (s *FeedService) ArticleCountByFeed(id string) (int64, error) {
	return s.arts.CountByFeed(id)
}

// truncate 截断字符串以适应字段长度。
func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max]
}
