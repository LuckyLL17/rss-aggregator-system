package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"rss-aggregator/api/dto"
	"rss-aggregator/internal/repository"
	"rss-aggregator/internal/service"
)

// FeedHandler 订阅源 HTTP 接口。
type FeedHandler struct {
	svc   *service.FeedService
	fetch *service.FetchService
}

// NewFeedHandler 构造 handler。
func NewFeedHandler(svc *service.FeedService, fetch *service.FetchService) *FeedHandler {
	return &FeedHandler{svc: svc, fetch: fetch}
}

// Add 添加订阅源。
func (h *FeedHandler) Add(c *gin.Context) {
	var req dto.AddFeedRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badRequest(c, "请求体非法: "+err.Error())
		return
	}

	feed, err := h.svc.AddFeed(c.Request.Context(), service.AddFeedInput{
		URL:      req.URL,
		Category: req.Category,
		Tags:     req.Tags,
		Enabled:  req.Enabled,
	})
	if err != nil {
		if errors.Is(err, repository.ErrDuplicate) {
			conflict(c, "订阅源已存在")
			return
		}
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			conflict(c, "订阅源已存在")
			return
		}
		if errors.Is(err, repository.ErrInvalidArgument) {
			badRequest(c, err.Error())
			return
		}
		internal(c, "添加订阅源失败: "+err.Error())
		return
	}
	c.JSON(http.StatusCreated, dto.FromFeed(feed, 0))
}

// List 列出订阅源。
func (h *FeedHandler) List(c *gin.Context) {
	page := atoi(c.Query("page"), 1)
	size := atoi(c.Query("page_size"), 20)
	category := c.Query("category")
	enabledOnly := c.Query("enabled") == "true"

	items, total, err := h.svc.ListFeeds(enabledOnly, category, page, size)
	if err != nil {
		internal(c, "查询订阅源失败: "+err.Error())
		return
	}

	counter := func(id string) int64 {
		n, _ := h.svc.ArticleCountByFeed(id)
		return n
	}
	c.JSON(http.StatusOK, dto.FeedListResponse{
		Items: dto.FromFeeds(items, counter),
		Total: total,
		Page:  page,
		Size:  size,
	})
}

// Get 获取单个订阅源详情。
func (h *FeedHandler) Get(c *gin.Context) {
	f, err := h.svc.GetFeed(c.Param("id"))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			notFound(c, "订阅源不存在")
			return
		}
		internal(c, err.Error())
		return
	}
	count, _ := h.svc.ArticleCountByFeed(f.ID)
	c.JSON(http.StatusOK, dto.FromFeed(f, count))
}

// Update 更新订阅源。
func (h *FeedHandler) Update(c *gin.Context) {
	var req dto.UpdateFeedRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		badRequest(c, "请求体非法: "+err.Error())
		return
	}
	f, err := h.svc.UpdateFeed(c.Param("id"), service.UpdateFeedInput{
		Title:    req.Title,
		Category: req.Category,
		Tags:     req.Tags,
		Enabled:  req.Enabled,
	})
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			notFound(c, "订阅源不存在")
			return
		}
		internal(c, err.Error())
		return
	}
	count, _ := h.svc.ArticleCountByFeed(f.ID)
	c.JSON(http.StatusOK, dto.FromFeed(f, count))
}

// Delete 删除订阅源。
func (h *FeedHandler) Delete(c *gin.Context) {
	if err := h.svc.DeleteFeed(c.Param("id")); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			notFound(c, "订阅源不存在")
			return
		}
		internal(c, err.Error())
		return
	}
	c.Header("X-Article-Cleanup", "completed")
	c.Status(http.StatusNoContent)
}

// SetEnabled 启用/禁用订阅源。
func (h *FeedHandler) SetEnabled(c *gin.Context) {
	var body struct {
		Enabled bool `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		badRequest(c, "请求体非法: "+err.Error())
		return
	}
	if err := h.svc.SetEnabled(c.Param("id"), body.Enabled); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			notFound(c, "订阅源不存在")
			return
		}
		internal(c, err.Error())
		return
	}
	c.Status(http.StatusNoContent)
}

// FetchNow 手动触发抓取。
func (h *FeedHandler) FetchNow(c *gin.Context) {
	var req dto.FetchNowRequest
	_ = c.ShouldBindJSON(&req)

	if req.FeedID != "" {
		sum, err := h.fetch.FetchByID(c.Request.Context(), req.FeedID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				notFound(c, "订阅源不存在")
				return
			}
			internal(c, err.Error())
			return
		}
		c.JSON(http.StatusOK, gin.H{"summaries": []service.FetchSummary{*sum}})
		return
	}

	sums := h.fetch.FetchAll(c.Request.Context())
	c.JSON(http.StatusOK, gin.H{"summaries": sums})
}

// Health 返回订阅源健康状态。
func (h *FeedHandler) Health(c *gin.Context) {
	status, err := h.svc.CheckHealth(c.Request.Context(), c.Param("id"))
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			notFound(c, "订阅源不存在")
			return
		}
		internal(c, err.Error())
		return
	}
	c.JSON(http.StatusOK, dto.HealthResponse{
		FeedID:   status.FeedID,
		Healthy:  status.Healthy,
		FinalURL: status.FinalURL,
		Status:   status.Status,
		Message:  status.Message,
		Changed:  status.Changed,
	})
}

// atoi 安全转换字符串为 int，失败时返回默认值。
func atoi(s string, def int) int {
	if s == "" {
		return def
	}
	n, err := strconv.Atoi(s)
	if err != nil || n < 0 {
		return def
	}
	return n
}
