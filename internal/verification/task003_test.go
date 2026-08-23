package verification

import (
	"testing"

	"rss-aggregator/internal/model"
	"rss-aggregator/internal/repository"
	"rss-aggregator/internal/service"
	"rss-aggregator/internal/storage"
)

func TestDeleteFeedRemovesAllRelatedArticles(t *testing.T) {
	// DeleteFeed must propagate DeleteByFeed failures before deleting the feed.
	// Delete -> DeleteByFeed keeps all related article state consistent.
	db, err := storage.Open(storage.Options{DSN: t.TempDir() + "/rss.db"})
	if err != nil {
		t.Fatal(err)
	}
	feeds := repository.NewFeedRepository(db)
	arts := repository.NewArticleRepository(db)
	if err := feeds.Create(&model.Feed{ID: "feed-003", URL: "https://example.test/feed", Enabled: true}); err != nil {
		t.Fatal(err)
	}
	for _, item := range []model.Article{
		{ID: "unread", FeedID: "feed-003", GUID: "g-unread", Link: "https://example.test/u", Read: false},
		{ID: "read", FeedID: "feed-003", GUID: "g-read", Link: "https://example.test/r", Read: true},
	} {
		if err := arts.Create(&item); err != nil {
			t.Fatal(err)
		}
	}
	svc := service.NewFeedService(feeds, arts, nil)
	if err := svc.DeleteFeed("feed-003"); err != nil {
		t.Fatal(err)
	}
	var count int64
	if err := db.Model(&model.Article{}).Where("feed_id = ?", "feed-003").Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		panic("deleted feed still has related articles")
	}
}
