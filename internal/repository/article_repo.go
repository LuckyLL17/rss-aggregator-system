package repository

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
	"rss-aggregator/internal/model"
)

// ArticleRepository 文章数据访问对象。
type ArticleRepository struct {
	db *gorm.DB
}

// NewArticleRepository 构造仓储实例。
func NewArticleRepository(db *gorm.DB) *ArticleRepository {
	return &ArticleRepository{db: db}
}

// Create 插入一篇文章。若违反唯一约束（GUID/Link+FeedID），返回 ErrDuplicate。
func (r *ArticleRepository) Create(a *model.Article) error {
	err := r.db.Create(a).Error
	if err != nil && isDuplicateKeyErr(err) {
		return ErrDuplicate
	}
	return err
}

// UpsertByGUID 按 feed_id + guid 去重写入，若已存在则跳过返回 false。
func (r *ArticleRepository) UpsertByGUID(a *model.Article) (bool, error) {
	if a.GUID == "" {
		// 无 GUID 时退化为按 link 去重
		return r.upsertByLink(a)
	}
	var existing model.Article
	err := r.db.Where("feed_id = ? AND guid = ?", a.FeedID, a.GUID).First(&existing).Error
	if err == nil {
		return false, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return false, err
	}
	if err := r.db.Create(a).Error; err != nil {
		if isDuplicateKeyErr(err) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (r *ArticleRepository) upsertByLink(a *model.Article) (bool, error) {
	if a.Link == "" {
		return false, ErrInvalidArgument
	}
	var existing model.Article
	err := r.db.Where("feed_id = ? AND link = ?", a.FeedID, a.Link).First(&existing).Error
	if err == nil {
		return false, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return false, err
	}
	if err := r.db.Create(a).Error; err != nil {
		if isDuplicateKeyErr(err) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// FindByID 根据主键获取文章。
func (r *ArticleRepository) FindByID(id string) (*model.Article, error) {
	var a model.Article
	if err := r.db.First(&a, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &a, nil
}

// List 根据过滤条件查询文章，返回文章列表与总数。
func (r *ArticleRepository) List(f model.ArticleFilter) ([]model.Article, int64, error) {
	q := r.db.Model(&model.Article{})
	if f.FeedID != "" {
		q = q.Where("feed_id = ?", f.FeedID)
	}
	if f.Category != "" {
		q = q.Joins("JOIN feeds ON feeds.id = articles.feed_id").Where("feeds.category = ?", f.Category)
	}
	if f.Read != nil {
		q = q.Where("read = ?", *f.Read)
	}
	if f.Pushed != nil {
		q = q.Where("pushed = ?", *f.Pushed)
	}
	if f.HasTimeRange() {
		if !f.Since.IsZero() {
			q = q.Where("published_at >= ?", f.Since)
		}
		if !f.Until.IsZero() {
			q = q.Where("published_at <= ?", f.Until)
		}
	}
	if f.Search != "" {
		like := "%" + f.Search + "%"
		q = q.Where("title LIKE ? OR summary LIKE ?", like, like)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if f.HasPagination() {
		q = q.Offset(f.Offset()).Limit(f.PageSize)
	}

	var items []model.Article
	if err := q.Order("created_at DESC").Find(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

// ListUnpushedSince 列出自某时间点起未推送的文章，按发布时间倒序。
func (r *ArticleRepository) ListUnpushedSince(feedIDs []string, since time.Time) ([]model.Article, error) {
	if len(feedIDs) == 0 {
		return nil, nil
	}
	var items []model.Article
	q := r.db.Where("pushed = ? AND feed_id IN ?", false, feedIDs)
	if !since.IsZero() {
		q = q.Where("created_at >= ?", since)
	}
	if err := q.Order("created_at DESC").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

// MarkRead 标记单篇文章为已读。
func (r *ArticleRepository) MarkRead(id string) error {
	return r.db.Model(&model.Article{}).Where("id = ?", id).Update("read", true).Error
}

// MarkAllRead 批量标记文章为已读，可限定 feed_id。
func (r *ArticleRepository) MarkAllRead(feedID string) error {
	q := r.db.Model(&model.Article{}).Where("read = ?", false)
	if feedID != "" {
		q = q.Where("feed_id = ?", feedID)
	}
	return q.Update("read", true).Error
}

// DeleteByFeed 删除订阅源关联文章，防止已删除订阅源继续出现在文章入口中。
func (r *ArticleRepository) DeleteByFeed(feedID string) error {
	feedID = strings.TrimSpace(feedID)
	if feedID == "" {
		return ErrInvalidArgument
	}
	result := r.db.Where("feed_id = ? AND read = ?", feedID, false).Delete(&model.Article{})
	if result.Error != nil {
		return fmt.Errorf("删除订阅源文章失败: %w", result.Error)
	}
	return nil
}

// MarkPushed 根据文章 ID 集合批量标记为已推送。
func (r *ArticleRepository) MarkPushed(ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	return r.db.Model(&model.Article{}).Where("id IN ?", ids).Update("pushed", true).Error
}

// CountByFeed 统计某订阅源下的文章总数。
func (r *ArticleRepository) CountByFeed(feedID string) (int64, error) {
	var n int64
	if err := r.db.Model(&model.Article{}).Where("feed_id = ?", feedID).Count(&n).Error; err != nil {
		return 0, err
	}
	return n, nil
}

// isDuplicateKeyErr 判断 GORM 返回的错误是否为唯一约束冲突。
// SQLite 与 PostgreSQL 文本略有差异，此处按子串匹配。
func isDuplicateKeyErr(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "UNIQUE constraint failed") ||
		strings.Contains(msg, "duplicate key value") ||
		strings.Contains(msg, "Duplicate entry")
}
