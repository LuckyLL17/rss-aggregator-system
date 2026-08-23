package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"rss-aggregator/internal/service"
)

// ConfigHandler 用户配置 HTTP 接口。
type ConfigHandler struct {
	cfg       *service.ConfigService
	email     *service.EmailService
	scheduler ScheduleReloader
}

// ScheduleReloader 在配置保存后替换后台邮件计划。
type ScheduleReloader interface {
	ReloadFromConfig() error
}

// NewConfigHandler 构造 handler。
func NewConfigHandler(cfg *service.ConfigService, email *service.EmailService, scheduler ScheduleReloader) *ConfigHandler {
	return &ConfigHandler{cfg: cfg, email: email, scheduler: scheduler}
}

// GetConfig 返回当前用户配置。
func (h *ConfigHandler) GetConfig(c *gin.Context) {
	cfg, err := h.cfg.Get()
	if err != nil {
		internal(c, err.Error())
		return
	}
	c.JSON(http.StatusOK, cfg)
}

// UpdateEmail 更新推送邮箱配置。
func (h *ConfigHandler) UpdateEmail(c *gin.Context) {
	var body struct {
		Recipients []string `json:"recipients" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		badRequest(c, "请求体非法: "+err.Error())
		return
	}
	cfg, err := h.cfg.UpdateEmailConfig(body.Recipients)
	if err != nil {
		unprocessable(c, err.Error())
		return
	}
	c.JSON(http.StatusOK, cfg)
}

// UpdateSchedule 更新推送频率与模式。
func (h *ConfigHandler) UpdateSchedule(c *gin.Context) {
	var body struct {
		Schedule    string `json:"schedule"`
		DigestMode  string `json:"digest_mode"`
		TimeWindowH int    `json:"time_window_hours"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		badRequest(c, "请求体非法: "+err.Error())
		return
	}
	previous, err := h.cfg.Get()
	if err != nil {
		internal(c, err.Error())
		return
	}
	previousCopy := *previous
	cfg, err := h.cfg.UpdateSchedule(body.Schedule, body.DigestMode, body.TimeWindowH)
	if err != nil {
		unprocessable(c, err.Error())
		return
	}
	if h.scheduler != nil {
		if err := h.scheduler.ReloadFromConfig(); err != nil {
			if rbErr := h.cfg.RestoreSchedule(&previousCopy); rbErr != nil {
				internal(c, "调度更新失败且回滚失败: "+err.Error()+" / "+rbErr.Error())
				return
			}
			if rbErr := h.scheduler.ReloadFromConfig(); rbErr != nil {
				internal(c, "调度回滚后重建任务失败: "+rbErr.Error())
				return
			}
			unprocessable(c, "调度更新失败，已恢复原配置: "+err.Error())
			return
		}
	}
	c.JSON(http.StatusOK, cfg)
}

// ListPushLogs 列出最近推送日志。
func (h *ConfigHandler) ListPushLogs(c *gin.Context) {
	limit := atoi(c.Query("limit"), 50)
	logs, err := h.cfg.ListPushLogs(limit)
	if err != nil {
		internal(c, err.Error())
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": logs})
}

// TriggerPush 手动触发一次推送。
func (h *ConfigHandler) TriggerPush(c *gin.Context) {
	cfg, err := h.cfg.Get()
	if err != nil {
		internal(c, err.Error())
		return
	}
	mode := cfg.DigestMode
	windowHours := cfg.TimeWindowH
	if v := c.Query("window_hours"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			windowHours = n
		}
	}

	result, err := h.email.Push(mode, time.Duration(windowHours)*time.Hour)
	if err != nil {
		internal(c, "推送失败: "+err.Error())
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success":       result.Success,
		"recipients":    result.Recipients,
		"article_count": result.ArticleCount,
		"subject":       result.Subject,
		"error":         result.Error,
	})
}
