package service

import (
	"errors"
	"strings"
	"time"

	"rss-aggregator/internal/model"
	"rss-aggregator/internal/repository"
)

// ArticleService 文章业务：查询、标记已读、搜索。
type ArticleService struct {
	arts  *repository.ArticleRepository
	feeds *repository.FeedRepository
}

// NewArticleService 构造服务实例。
func NewArticleService(
	arts *repository.ArticleRepository,
	feeds *repository.FeedRepository,
) *ArticleService {
	return &ArticleService{arts: arts, feeds: feeds}
}

// ListQuery 文章查询入参。
type ListQuery struct {
	FeedID   string
	Category string
	Read     *bool
	Search   string
	Since    time.Time
	Until    time.Time
	Page     int
	PageSize int
}

// ListResult 文章列表返回结果。
type ListResult struct {
	Items    []model.Article `json:"items"`
	Total    int64           `json:"total"`
	Page     int             `json:"page"`
	PageSize int             `json:"page_size"`
}

// List 查询文章列表。
func (s *ArticleService) List(q ListQuery) (*ListResult, error) {
	if q.Page <= 0 {
		q.Page = 1
	}
	if q.PageSize <= 0 {
		q.PageSize = 20
	}
	if q.PageSize > 100 {
		q.PageSize = 100
	}

	f := model.ArticleFilter{
		FeedID:   strings.TrimSpace(q.FeedID),
		Category: strings.TrimSpace(q.Category),
		Read:     q.Read,
		Search:   strings.TrimSpace(q.Search),
		Since:    q.Since,
		Until:    q.Until,
		Page:     q.Page,
		PageSize: q.PageSize,
	}

	items, total, err := s.arts.List(f)
	if err != nil {
		return nil, err
	}
	return &ListResult{Items: items, Total: total, Page: q.Page, PageSize: q.PageSize}, nil
}

// GetByID 获取单篇文章详情。
func (s *ArticleService) GetByID(id string) (*model.Article, error) {
	return s.arts.FindByID(id)
}

// MarkRead 标记单篇文章为已读。
func (s *ArticleService) MarkRead(id string) error {
	if _, err := s.arts.FindByID(id); err != nil {
		return err
	}
	return s.arts.MarkRead(id)
}

// MarkAllRead 批量标记已读。feedID 为空表示全部。
func (s *ArticleService) MarkAllRead(feedID string) error {
	feedID = strings.TrimSpace(feedID)
	if feedID == "" {
		return s.arts.MarkAllRead("")
	}
	if feedID != "" {
		if _, err := s.feeds.FindByID(feedID); err != nil {
			return err
		}
	}
	return s.arts.MarkAllRead(feedID)
}

// ValidateListQuery 校验查询参数合法性。
func (q *ListQuery) Validate() error {
	if q.Page < 0 {
		return errors.New("page 不能为负")
	}
	if q.PageSize < 0 {
		return errors.New("page_size 不能为负")
	}
	if !q.Since.IsZero() && !q.Until.IsZero() && q.Since.After(q.Until) {
		return errors.New("since 不能晚于 until")
	}
	return nil
}
