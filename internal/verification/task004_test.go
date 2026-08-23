package verification

import (
	"context"
	"fmt"
	"sync"
	"testing"

	"rss-aggregator/internal/model"
	"rss-aggregator/internal/repository"
	"rss-aggregator/internal/service"
	"rss-aggregator/internal/storage"
	"rss-aggregator/pkg/fetcher"
)

func TestFetchAllKeepsFeedOrderAndCount(t *testing.T) {
	// FetchNow -> FetchWorker -> FetchAll must preserve FetchSummary order.
	// FetchSummary values are returned in the same order as ListEnabled.
	db, err := storage.Open(storage.Options{DSN: t.TempDir() + "/rss.db"})
	if err != nil {
		t.Fatal(err)
	}
	feeds := repository.NewFeedRepository(db)
	arts := repository.NewArticleRepository(db)
	for i := 0; i < 4; i++ {
		if err := feeds.Create(&model.Feed{ID: fmt.Sprintf("feed-%d", i), URL: fmt.Sprintf("https://invalid-%d.test/feed", i), Title: fmt.Sprintf("title-%d", i), Enabled: true}); err != nil {
			t.Fatal(err)
		}
	}
	svc := service.NewFetchService(feeds, arts, fetcher.New(1_000_000), 4, 0)
	result := make(chan []service.FetchSummary, 1)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		result <- svc.FetchAll(context.Background())
	}()
	wg.Wait()
	sums := <-result
	if len(sums) != 4 {
		panic(fmt.Sprintf("summary count=%d", len(sums)))
	}
	for i, sum := range sums {
		want := fmt.Sprintf("feed-%d", i)
		if sum.FeedID != want {
			panic(fmt.Sprintf("summary[%d]=%s want=%s", i, sum.FeedID, want))
		}
	}
}
