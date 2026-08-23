package dto

import (
	"time"

	"rss-aggregator/internal/model"
)

// FeedDTO 对外的订阅源表示，剥离内部字段。
type FeedDTO struct {
	ID          string    `json:"id"`
	URL         string    `json:"url"`
	FinalURL    string    `json:"final_url,omitempty"`
	Title       string    `json:"title"`
	Description string    `json:"description,omitempty"`
	SiteURL     string    `json:"site_url,omitempty"`
	Category    string    `json:"category,omitempty"`
	Tags        []string  `json:"tags,omitempty"`
	Enabled     bool      `json:"enabled"`
	Healthy     bool      `json:"healthy"`
	LastError   string    `json:"last_error,omitempty"`
	ArticleCount int64    `json:"article_count,omitempty"`
	FetchedAt   *time.Time `json:"fetched_at,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// FromFeed 将 model.Feed 转为 DTO。
func FromFeed(f *model.Feed, count int64) FeedDTO {
	return FeedDTO{
		ID:           f.ID,
		URL:          f.URL,
		FinalURL:     f.FinalURL,
		Title:        f.Title,
		Description:  f.Description,
		SiteURL:      f.SiteURL,
		Category:     f.Category,
		Tags:         f.ParseTags(),
		Enabled:      f.Enabled,
		Healthy:      f.Healthy,
		LastError:    f.LastError,
		ArticleCount: count,
		FetchedAt:    f.FetchedAt,
		CreatedAt:    f.CreatedAt,
		UpdatedAt:    f.UpdatedAt,
	}
}

// FromFeeds 批量转换。
func FromFeeds(items []model.Feed, counter func(id string) int64) []FeedDTO {
	out := make([]FeedDTO, 0, len(items))
	for i := range items {
		var c int64
		if counter != nil {
			c = counter(items[i].ID)
		}
		out = append(out, FromFeed(&items[i], c))
	}
	return out
}

// AddFeedRequest 添加订阅源请求体。
type AddFeedRequest struct {
	URL      string   `json:"url" binding:"required"`
	Category string   `json:"category"`
	Tags     []string `json:"tags"`
	Enabled  *bool    `json:"enabled"`
}

// UpdateFeedRequest 更新订阅源请求体。
type UpdateFeedRequest struct {
	Title    *string  `json:"title"`
	Category *string  `json:"category"`
	Tags     []string `json:"tags"`
	Enabled  *bool    `json:"enabled"`
}

// FeedListResponse 列表响应。
type FeedListResponse struct {
	Items []FeedDTO `json:"items"`
	Total int64     `json:"total"`
	Page  int       `json:"page"`
	Size  int       `json:"page_size"`
}

// HealthResponse 健康检查响应。
type HealthResponse struct {
	FeedID   string `json:"feed_id"`
	Healthy  bool   `json:"healthy"`
	FinalURL string `json:"final_url,omitempty"`
	Status   int    `json:"status"`
	Message  string `json:"message,omitempty"`
	Changed  bool   `json:"url_changed"`
}
