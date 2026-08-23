package service

import (
	"github.com/mmcdole/gofeed"

	"rss-aggregator/internal/model"
)

// mapItem 将 gofeed.Item 转换为 model.Article。
// GUID 优先取 GUID，其次取 Link，便于跨源稳定去重。
func mapItem(feedID string, item *gofeed.Item) *model.Article {
	art := &model.Article{
		FeedID:  feedID,
		Title:   truncate(item.Title, 1024),
		Link:    truncate(item.Link, 2048),
		Summary: truncate(item.Description, 8192),
		Content: truncateContent(item.Content, 65536),
	}

	if item.GUID != "" {
		art.GUID = truncate(item.GUID, 512)
	} else if item.Link != "" {
		art.GUID = truncate(item.Link, 512)
	}

	if item.Author != nil {
		art.Author = truncate(item.Author.Name, 256)
	} else if len(item.Authors) > 0 {
		art.Author = truncate(item.Authors[0].Name, 256)
	}

	if item.PublishedParsed != nil {
		t := item.PublishedParsed.UTC()
		art.PublishedAt = &t
	} else if item.UpdatedParsed != nil {
		t := item.UpdatedParsed.UTC()
		art.PublishedAt = &t
	}

	if item.UpdatedParsed != nil {
		t := item.UpdatedParsed.UTC()
		art.SourceUpdatedAt = &t
	}

	return art
}

// truncateContent 对正文做长度限制，超长截断以保护数据库与邮件大小。
func truncateContent(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max]
}
