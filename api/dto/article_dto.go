package dto

import (
	"time"

	"rss-aggregator/internal/model"
)

// ArticleDTO 对外文章表示。
type ArticleDTO struct {
	ID            string     `json:"id"`
	FeedID        string     `json:"feed_id"`
	FeedTitle     string     `json:"feed_title,omitempty"`
	Title         string     `json:"title"`
	Link          string     `json:"link"`
	Summary       string     `json:"summary,omitempty"`
	Author        string     `json:"author,omitempty"`
	PublishedAt   *time.Time `json:"published_at,omitempty"`
	Read          bool       `json:"read"`
	Pushed        bool       `json:"pushed"`
	CreatedAt     time.Time  `json:"created_at"`
}

// FromArticle 将 model.Article 转为 DTO。
func FromArticle(a *model.Article, feedTitle string) ArticleDTO {
	return ArticleDTO{
		ID:          a.ID,
		FeedID:      a.FeedID,
		FeedTitle:   feedTitle,
		Title:       a.Title,
		Link:        a.Link,
		Summary:     a.Summary,
		Author:      a.Author,
		PublishedAt: a.PublishedAt,
		Read:        a.Read,
		Pushed:      a.Pushed,
		CreatedAt:   a.CreatedAt,
	}
}

// ArticleListResponse 文章列表响应。
type ArticleListResponse struct {
	Items    []ArticleDTO `json:"items"`
	Total    int64        `json:"total"`
	Page     int          `json:"page"`
	PageSize int          `json:"page_size"`
}

// MarkReadRequest 标记已读请求。
type MarkReadRequest struct {
	FeedID string `json:"feed_id"` // 为空表示全部
}

// FetchNowRequest 手动触发抓取请求。
type FetchNowRequest struct {
	FeedID string `json:"feed_id"` // 为空表示抓取全部
}
