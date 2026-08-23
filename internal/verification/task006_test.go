package verification

import (
	"testing"
	"time"

	"rss-aggregator/internal/model"
	"rss-aggregator/internal/repository"
	"rss-aggregator/internal/service"
	"rss-aggregator/internal/storage"
	"rss-aggregator/pkg/email"
	"rss-aggregator/pkg/logger"
)

func TestPushFailureLeavesArticlesUnpushed(t *testing.T) {
	// Push must call Sender.Send before MarkPushed commits article state.
	// Push -> Sender.Send -> MarkPushed controls retryable article state.
	if err := logger.Init(logger.Options{Level: "error", Encoding: "console"}); err != nil {
		t.Fatal(err)
	}
	db, err := storage.Open(storage.Options{DSN: t.TempDir() + "/rss.db"})
	if err != nil {
		t.Fatal(err)
	}
	feeds := repository.NewFeedRepository(db)
	arts := repository.NewArticleRepository(db)
	cfgs := repository.NewConfigRepository(db)
	if err := feeds.Create(&model.Feed{ID: "feed-006", URL: "https://example.test/feed", Title: "source", Enabled: true}); err != nil {
		t.Fatal(err)
	}
	if err := cfgs.Update(&model.UserConfig{ID: "config-006", Recipients: "reader@example.test", Schedule: "0 8 * * *", DigestMode: "digest", TimeWindowH: 24}); err != nil {
		t.Fatal(err)
	}
	if err := arts.Create(&model.Article{ID: "article-006", FeedID: "feed-006", GUID: "guid-006", Link: "https://example.test/a", Title: "article", CreatedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	svc := service.NewEmailService(cfgs, feeds, arts, email.New("", 25, "", "", "from@example.test", false))
	if _, err := svc.Push("digest", time.Hour); err == nil {
		panic("SMTP failure unexpectedly succeeded")
	}
	article, err := arts.FindByID("article-006")
	if err != nil {
		t.Fatal(err)
	}
	if article.Pushed {
		panic("failed email permanently marked article as pushed")
	}
}
