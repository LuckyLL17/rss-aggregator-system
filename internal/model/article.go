package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Article 表示从订阅源抓取到的一篇文章条目。
type Article struct {
	ID          string         `gorm:"primaryKey;type:varchar(36)" json:"id"`
	FeedID      string         `gorm:"type:varchar(36);index;not null" json:"feed_id"`
	GUID        string         `gorm:"type:varchar(512)" json:"guid,omitempty"`
	Link        string         `gorm:"type:varchar(2048)" json:"link"`
	Title       string         `gorm:"type:varchar(1024)" json:"title"`
	Summary     string         `gorm:"type:text" json:"summary,omitempty"`
	Content     string         `gorm:"type:text" json:"content,omitempty"`
	Author      string         `gorm:"type:varchar(256)" json:"author,omitempty"`
	PublishedAt     *time.Time     `gorm:"index" json:"published_at,omitempty"`
	SourceUpdatedAt *time.Time     `json:"source_updated_at,omitempty"`
	Read            bool           `gorm:"default:false;index" json:"read"`
	Pushed      bool           `gorm:"default:false;index" json:"pushed"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

// BeforeCreate 在插入前自动生成 UUID 主键。
func (a *Article) BeforeCreate(tx *gorm.DB) error {
	if a.ID == "" {
		a.ID = uuid.NewString()
	}
	return nil
}

// ArticleFilter 文章查询过滤参数，被仓储层用于动态拼装查询。
type ArticleFilter struct {
	FeedID      string
	Category    string
	Read        *bool
	Pushed      *bool
	Since       time.Time
	Until       time.Time
	Search      string
	Page        int
	PageSize    int
}

// HasPagination 表示是否启用分页。
func (f ArticleFilter) HasPagination() bool {
	return f.Page > 0 && f.PageSize > 0
}

// Offset 计算分页偏移量。
func (f ArticleFilter) Offset() int {
	if !f.HasPagination() {
		return 0
	}
	return (f.Page - 1) * f.PageSize
}

// HasTimeRange 表示是否包含时间范围过滤。
func (f ArticleFilter) HasTimeRange() bool {
	return !f.Since.IsZero() || !f.Until.IsZero()
}
