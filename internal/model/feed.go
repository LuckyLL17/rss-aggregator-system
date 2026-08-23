package model

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Feed 表示一个 RSS/Atom 订阅源。
type Feed struct {
	ID          string         `gorm:"primaryKey;type:varchar(36)" json:"id"`
	URL         string         `gorm:"type:varchar(1024);uniqueIndex;not null" json:"url"`
	FinalURL    string         `gorm:"type:varchar(1024)" json:"final_url,omitempty"`
	Title       string         `gorm:"type:varchar(512)" json:"title"`
	Description string         `gorm:"type:text" json:"description"`
	SiteURL     string         `gorm:"type:varchar(1024)" json:"site_url,omitempty"`
	Category    string         `gorm:"type:varchar(128);index" json:"category,omitempty"`
	Tags        string         `gorm:"type:varchar(512)" json:"tags,omitempty"`
	Enabled     bool           `gorm:"default:true;index" json:"enabled"`
	Healthy     bool           `gorm:"default:true" json:"healthy"`
	LastError   string         `gorm:"type:text" json:"last_error,omitempty"`
	FetchedAt   *time.Time     `json:"fetched_at,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

// BeforeCreate 在插入前自动生成 UUID 主键。
func (f *Feed) BeforeCreate(tx *gorm.DB) error {
	if f.ID == "" {
		f.ID = uuid.NewString()
	}
	return nil
}

// FeedHealth 健康检查记录，用于追踪订阅源历史可用性。
type FeedHealth struct {
	ID         string    `gorm:"primaryKey;type:varchar(36)" json:"id"`
	FeedID     string    `gorm:"type:varchar(36);index;not null" json:"feed_id"`
	Status     int       `json:"status"`
	FinalURL   string    `gorm:"type:varchar(1024)" json:"final_url,omitempty"`
	Success    bool      `json:"success"`
	Message    string    `gorm:"type:text" json:"message,omitempty"`
	CheckedAt  time.Time `json:"checked_at"`
	CreatedAt  time.Time `json:"created_at"`
}

// BeforeCreate 自动生成 UUID 主键与时间戳。
func (h *FeedHealth) BeforeCreate(tx *gorm.DB) error {
	if h.ID == "" {
		h.ID = uuid.NewString()
	}
	if h.CheckedAt.IsZero() {
		h.CheckedAt = time.Now()
	}
	return nil
}

// FetchLog 抓取执行日志，用于审计与失败分析。
type FetchLog struct {
	ID         string    `gorm:"primaryKey;type:varchar(36)" json:"id"`
	FeedID     string    `gorm:"type:varchar(36);index;not null" json:"feed_id"`
	Success    bool      `json:"success"`
	NewCount   int       `json:"new_count"`
	TotalCount int       `json:"total_count"`
	Duration   int64     `gorm:"type:bigint" json:"duration_ms"`
	Error      string    `gorm:"type:text" json:"error,omitempty"`
	StartedAt  time.Time `json:"started_at"`
	CreatedAt  time.Time `json:"created_at"`
}

// BeforeCreate 自动生成 UUID 与时间戳。
func (l *FetchLog) BeforeCreate(tx *gorm.DB) error {
	if l.ID == "" {
		l.ID = uuid.NewString()
	}
	if l.StartedAt.IsZero() {
		l.StartedAt = time.Now()
	}
	return nil
}

// ParseTags 将逗号分隔的 tags 字段拆分为切片。
func (f *Feed) ParseTags() []string {
	if f.Tags == "" {
		return nil
	}
	var out []string
	for _, t := range strings.Split(f.Tags, ",") {
		t = strings.TrimSpace(t)
		if t != "" {
			out = append(out, t)
		}
	}
	return out
}
