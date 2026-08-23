package verification

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"rss-aggregator/api"
	"rss-aggregator/internal/handler"
	"rss-aggregator/internal/model"
	"rss-aggregator/internal/repository"
	"rss-aggregator/internal/service"
	"rss-aggregator/internal/storage"
)

func TestMarkAllReadRejectsMissingScope(t *testing.T) {
	// ShouldBindJSON and Validate must reject an unscoped MarkAllRead request.
	// ShouldBindJSON -> Validate -> MarkAllRead protects the update scope.
	db, err := storage.Open(storage.Options{DSN: t.TempDir() + "/rss.db"})
	if err != nil {
		t.Fatal(err)
	}
	feeds := repository.NewFeedRepository(db)
	arts := repository.NewArticleRepository(db)
	if err := feeds.Create(&model.Feed{ID: "feed-008", URL: "https://example.test/feed", Enabled: true}); err != nil {
		t.Fatal(err)
	}
	if err := arts.Create(&model.Article{ID: "article-008", FeedID: "feed-008", GUID: "guid-008", Link: "https://example.test/a", Read: false}); err != nil {
		t.Fatal(err)
	}
	svc := service.NewArticleService(arts, feeds)
	router := api.NewRouter(api.Deps{Article: handler.NewArticleHandler(svc, service.NewFeedService(feeds, arts, nil))})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPut, "/api/v1/articles/read-all", bytes.NewBufferString(`{}`))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
}
