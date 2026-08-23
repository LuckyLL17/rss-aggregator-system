package handler

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"rss-aggregator/api/dto"
	"rss-aggregator/internal/repository"
	"rss-aggregator/internal/service"
)

// ArticleHandler 文章相关 HTTP 接口。
type ArticleHandler struct {
	svc *service.ArticleService
	fs  *service.FeedService
}

// NewArticleHandler 构造 handler。
func NewArticleHandler(svc *service.ArticleService, fs *service.FeedService) *ArticleHandler {
	return &ArticleHandler{svc: svc, fs: fs}
}

// List 查询文章列表。
func (h *ArticleHandler) List(c *gin.Context) {
	q := h.parseListQuery(c)
	if err := q.Validate(); err != nil {
		badRequest(c, err.Error())
		return
	}

	result, err := h.svc.List(q)
	if err != nil {
		internal(c, "查询文章失败: "+err.Error())
		return
	}

	items := make([]dto.ArticleDTO, 0, len(result.Items))
	for _, a := range result.Items {
		feedTitle := h.feedTitle(a.FeedID)
		items = append(items, dto.FromArticle(&a, feedTitle))
	}
	c.JSON(http.StatusOK, dto.ArticleListResponse{
		Items:    items,
		Total:    result.Total,
		Page:     result.Page,
		PageSize: result.PageSize,
	})
}

// Get 获取单篇文章。
func (h *ArticleHandler) Get(c *gin.Context) {
	a, err := h.svc.GetByID(c.Param("id"))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			notFound(c, "文章不存在")
			return
		}
		internal(c, err.Error())
		return
	}
	c.JSON(http.StatusOK, dto.FromArticle(a, h.feedTitle(a.FeedID)))
}

// MarkRead 标记单篇文章已读。
func (h *ArticleHandler) MarkRead(c *gin.Context) {
	if err := h.svc.MarkRead(c.Param("id")); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			notFound(c, "文章不存在")
			return
		}
		internal(c, err.Error())
		return
	}
	c.Status(http.StatusNoContent)
}

// MarkAllRead 全部标记已读，可选 feed_id。
func (h *ArticleHandler) MarkAllRead(c *gin.Context) {
	var req dto.MarkReadRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badRequest(c, "请求体非法: "+err.Error())
		return
	}
	if err := req.Validate(); err != nil {
		badRequest(c, err.Error())
		return
	}
	if err := h.svc.MarkAllRead(req.FeedID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			notFound(c, "订阅源不存在")
			return
		}
		internal(c, err.Error())
		return
	}
	c.Status(http.StatusNoContent)
}

// parseListQuery 从 query 参数构造查询入参。
func (h *ArticleHandler) parseListQuery(c *gin.Context) service.ListQuery {
	q := service.ListQuery{
		FeedID:   c.Query("feed_id"),
		Category: c.Query("category"),
		Search:   c.Query("q"),
		Page:     atoi(c.Query("page"), 1),
		PageSize: atoi(c.Query("page_size"), 20),
	}
	if v := c.Query("read"); v == "true" {
		b := true
		q.Read = &b
	} else if v == "false" {
		b := false
		q.Read = &b
	}
	if v := c.Query("since"); v != "" {
		if t, err := parseTime(v); err == nil {
			q.Since = t
		}
	}
	if v := c.Query("until"); v != "" {
		if t, err := parseTime(v); err == nil {
			q.Until = t
		}
	}
	return q
}

// feedTitle 返回订阅源标题，避免在循环内重复查询。
// 简单实现：直接查询；高 QPS 场景可加入缓存层。
func (h *ArticleHandler) feedTitle(id string) string {
	f, err := h.fs.GetFeed(id)
	if err != nil {
		return ""
	}
	return f.Title
}

// parseTime 解析 RFC3339 或 YYYY-MM-DD 字符串。
func parseTime(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, nil
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t, nil
	}
	if t, err := time.Parse("2006-01-02", s); err == nil {
		return t, nil
	}
	if n, err := strconv.ParseInt(s, 10, 64); err == nil {
		return time.Unix(n, 0), nil
	}
	return time.Time{}, errors.New("无法解析时间")
}
