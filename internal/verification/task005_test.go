package verification

import (
	"context"
	"sync"
	"testing"
	"time"

	"rss-aggregator/internal/model"
	"rss-aggregator/internal/repository"
	"rss-aggregator/internal/service"
	"rss-aggregator/internal/storage"
	"rss-aggregator/pkg/fetcher"
)

func TestFetchByIDStopsRetryAfterCancellation(t *testing.T) {
	// FetchByID -> fetchOneWithRetry must honor context cancellation.
	db, err := storage.Open(storage.Options{DSN: t.TempDir() + "/rss.db"})
	if err != nil {
		t.Fatal(err)
	}
	feeds := repository.NewFeedRepository(db)
	arts := repository.NewArticleRepository(db)
	if err := feeds.Create(&model.Feed{ID: "feed-005", URL: "http://127.0.0.1:1/unreachable", Enabled: true}); err != nil {
		t.Fatal(err)
	}
	svc := service.NewFetchService(feeds, arts, fetcher.New(100*time.Millisecond), 1, 3)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	started := time.Now()
	result := make(chan *service.FetchSummary, 1)
	errResult := make(chan error, 1)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		sum, fetchErr := svc.FetchByID(ctx, "feed-005")
		result <- sum
		errResult <- fetchErr
	}()
	wg.Wait()
	sum := <-result
	err = <-errResult
	if err != nil {
		t.Fatal(err)
	}
	if time.Since(started) > 500*time.Millisecond || sum.Error == "" {
		panic("cancelled fetch waited for retry backoff")
	}
}
