package service

import (
	"context"
	"errors"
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
		return nil, err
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
// 探活结果、持久化的 final_url 与 HTTP 响应中的 final_url 三者基于同一来源，
// 确保源发生跳转时管理页面可据此判断迁移。
func (s *FeedService) CheckHealth(ctx context.Context, id string) (*HealthStatus, error) {
	f, err := s.feeds.FindByID(id)
	if err != nil {
		return nil, err
	}

	// probedFinalURL 为跟随跳转后的真实最终地址，无跳转时等于原 URL。
	probedFinalURL, status, probeErr := s.fetcher.HealthCheck(ctx, f.URL)
	healthy := probeErr == nil && status > 0 && status < 400
	msg := ""
	if probeErr != nil {
		msg = probeErr.Error()
	}

	// 单一事实来源：探活返回的最终地址优先；探活异常且回退到已记录的 final_url，
	// 再回退到原 URL，确保持久化与响应始终有可展示的地址。
	finalURL := probedFinalURL
	if finalURL == "" {
		finalURL = f.FinalURL
	}
	if finalURL == "" {
		finalURL = f.URL
	}
	// changed 严格基于真实探活地址：仅在探活成功取得跳转后的地址且与原 URL 不同时为真，
	// 避免探活失败时因回退地址与原 URL 不同而误报迁移。
	changed := probedFinalURL != "" && probedFinalURL != f.URL

	// 持久化统一写入 finalURL，使后续 GET /feeds/:id 与 health 接口看到同一地址。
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
