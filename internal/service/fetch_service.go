package service

import (
	"context"
	"errors"
	"sync"
	"time"

	"go.uber.org/zap"

	"rss-aggregator/internal/model"
	"rss-aggregator/internal/repository"
	"rss-aggregator/pkg/fetcher"
	"rss-aggregator/pkg/logger"
)

// FetchService 抓取引擎核心：负责并发抓取订阅源、解析条目、去重入库。
type FetchService struct {
	feeds       *repository.FeedRepository
	arts        *repository.ArticleRepository
	fetcher     *fetcher.Fetcher
	concurrency int
	maxRetries  int
}

// NewFetchService 构造抓取服务。
func NewFetchService(
	feeds *repository.FeedRepository,
	arts *repository.ArticleRepository,
	f *fetcher.Fetcher,
	concurrency, maxRetries int,
) *FetchService {
	if concurrency <= 0 {
		concurrency = 1
	}
	if maxRetries < 0 {
		maxRetries = 0
	}
	return &FetchService{
		feeds:       feeds,
		arts:        arts,
		fetcher:     f,
		concurrency: concurrency,
		maxRetries:  maxRetries,
	}
}

// FetchAll 抓取所有启用中的订阅源，返回每个源的处理统计。
//
// 结果顺序与 feeds 列表的顺序保持一致，且数量恒等于 len(feeds)，
// 不会因并发完成顺序不同而错乱或丢失记录。
func (s *FetchService) FetchAll(ctx context.Context) []FetchSummary {
	feeds, err := s.feeds.ListEnabled()
	if err != nil {
		logger.L.Error("列出订阅源失败", zap.Error(err))
		return nil
	}
	if len(feeds) == 0 {
		return nil
	}

	// 预分配结果切片，每个 goroutine 仅写入与输入下标对应的槽位，
	// 避免并发 append 共享切片造成的数据竞争与记录丢失。
	results := make([]FetchSummary, len(feeds))

	sem := make(chan struct{}, s.concurrency)
	var wg sync.WaitGroup

	for i, f := range feeds {
		wg.Add(1)
		go func(idx int, feed model.Feed) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			// 按输入下标写入独立槽位，无需加锁即可保证顺序与数量稳定。
			results[idx] = s.fetchOneWithRetry(ctx, feed)
		}(i, f)
	}
	wg.Wait()
	return results
}

// FetchByID 手动触发单个订阅源抓取。
func (s *FetchService) FetchByID(ctx context.Context, id string) (*FetchSummary, error) {
	f, err := s.feeds.FindByID(id)
	if err != nil {
		return nil, err
	}
	sum := s.fetchOneWithRetry(ctx, *f)
	return &sum, nil
}

// fetchOneWithRetry 对单个订阅源执行带重试的抓取。
func (s *FetchService) fetchOneWithRetry(ctx context.Context, feed model.Feed) FetchSummary {
	var lastErr error
	for attempt := 0; attempt <= s.maxRetries; attempt++ {
		sum, err := s.fetchOnce(ctx, feed)
		if err == nil {
			return sum
		}
		lastErr = err
		if attempt < s.maxRetries {
			backoff := time.Duration(1<<attempt) * time.Second
			select {
			case <-ctx.Done():
				return newSummaryWithError(feed, ctx.Err())
			case <-time.After(backoff):
			}
		}
	}
	return newSummaryWithError(feed, lastErr)
}

// fetchOnce 执行单次抓取并入库。
func (s *FetchService) fetchOnce(ctx context.Context, feed model.Feed) (FetchSummary, error) {
	start := time.Now()
	sum := FetchSummary{FeedID: feed.ID, Title: feed.Title}

	res, err := s.fetcher.Fetch(ctx, feed.URL)
	if err != nil {
		sum.Error = err.Error()
		_ = s.feeds.UpdateFetchedAt(feed.ID, "", false, err.Error())
		_ = s.feeds.SaveFetchLog(&model.FetchLog{
			FeedID:    feed.ID,
			Success:   false,
			Duration:  time.Since(start).Milliseconds(),
			Error:     err.Error(),
			StartedAt: start,
		})
		return sum, err
	}

	// 源信息更新（标题/描述/最终 URL）
	finalURL := res.FinalURL
	if res.Feed.Title != "" && res.Feed.Title != feed.Title {
		feed.Title = truncate(res.Feed.Title, 512)
	}
	if res.Feed.Description != "" {
		feed.Description = truncate(res.Feed.Description, 4096)
	}
	if res.Feed.Link != "" {
		feed.SiteURL = truncate(res.Feed.Link, 1024)
	}
	_ = s.feeds.Update(&feed)
	_ = s.feeds.UpdateFetchedAt(feed.ID, finalURL, true, "")

	// 文章去重写入
	newCount, totalCount := 0, 0
	for _, item := range res.Feed.Items {
		art := mapItem(feed.ID, item)
		ok, err := s.arts.UpsertByGUID(art)
		if err != nil {
			if !errors.Is(err, repository.ErrDuplicate) {
				logger.L.Warn("文章入库失败",
					zap.String("feed_id", feed.ID),
					zap.String("title", art.Title),
					zap.Error(err),
				)
			}
			continue
		}
		totalCount++
		if ok {
			newCount++
		}
	}

	sum.Success = true
	sum.NewCount = newCount
	sum.TotalCount = totalCount
	sum.Duration = time.Since(start)

	_ = s.feeds.SaveFetchLog(&model.FetchLog{
		FeedID:     feed.ID,
		Success:    true,
		NewCount:   newCount,
		TotalCount: totalCount,
		Duration:   sum.Duration.Milliseconds(),
		StartedAt:  start,
	})
	return sum, nil
}

// FetchSummary 单次抓取的结果摘要。
type FetchSummary struct {
	FeedID     string        `json:"feed_id"`
	Title      string        `json:"title"`
	Success    bool          `json:"success"`
	NewCount   int           `json:"new_count"`
	TotalCount int           `json:"total_count"`
	Duration   time.Duration `json:"duration"`
	Error      string        `json:"error,omitempty"`
}

func newSummaryWithError(feed model.Feed, err error) FetchSummary {
	return FetchSummary{
		FeedID: feed.ID,
		Title:  feed.Title,
		Error:  err.Error(),
	}
}
