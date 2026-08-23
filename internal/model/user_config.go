package model

import (
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// UserConfig 用户推送配置，单条记录代表全局推送策略。
// 后续若扩展多用户，可增加 owner 字段。
type UserConfig struct {
	ID            string         `gorm:"primaryKey;type:varchar(36)" json:"id"`
	Recipients    string         `gorm:"type:text" json:"recipients"`     // 逗号分隔
	Schedule      string         `gorm:"type:varchar(64)" json:"schedule"` // cron 表达式
	DigestMode    string         `gorm:"type:varchar(32)" json:"digest_mode"` // digest | full | titles
	TimeWindowH  int            `json:"time_window_hours"` // 仅推送最近 N 小时的文章
	LastPushedAt  *time.Time     `json:"last_pushed_at,omitempty"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"index" json:"-"`
}

// BeforeCreate 自动生成 UUID 主键。
func (c *UserConfig) BeforeCreate(tx *gorm.DB) error {
	if c.ID == "" {
		c.ID = uuid.NewString()
	}
	if c.DigestMode == "" {
		c.DigestMode = "digest"
	}
	if c.Schedule == "" {
		c.Schedule = "0 8 * * *"
	}
	if c.TimeWindowH == 0 {
		c.TimeWindowH = 24
	}
	return nil
}

// ParseRecipients 将逗号分隔的收件人字符串拆分为切片。
func (c *UserConfig) ParseRecipients() []string {
	if c.Recipients == "" {
		return nil
	}
	var out []string
	for _, r := range strings.Split(c.Recipients, ",") {
		r = strings.TrimSpace(r)
		if r != "" {
			out = append(out, r)
		}
	}
	return out
}

// PushLog 邮件发送日志，记录每次推送的内容与结果。
type PushLog struct {
	ID           string    `gorm:"primaryKey;type:varchar(36)" json:"id"`
	Recipients   string    `gorm:"type:text" json:"recipients"`
	Subject      string    `gorm:"type:varchar(256)" json:"subject"`
	ArticleCount int       `json:"article_count"`
	Success      bool      `json:"success"`
	Error        string    `gorm:"type:text" json:"error,omitempty"`
	PushedAt     time.Time `json:"pushed_at"`
	CreatedAt    time.Time `json:"created_at"`
}

// BeforeCreate 自动生成 UUID 与推送时间戳。
func (p *PushLog) BeforeCreate(tx *gorm.DB) error {
	if p.ID == "" {
		p.ID = uuid.NewString()
	}
	if p.PushedAt.IsZero() {
		p.PushedAt = time.Now()
	}
	return nil
}
