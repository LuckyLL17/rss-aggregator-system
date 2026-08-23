package verification

import (
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"rss-aggregator/api"
	"rss-aggregator/api/dto"
	"rss-aggregator/internal/handler"
	"rss-aggregator/internal/model"
	"rss-aggregator/internal/repository"
	"rss-aggregator/internal/service"
	"rss-aggregator/internal/storage"
	"rss-aggregator/pkg/fetcher"
)

func TestHealthCheckReturnsAndStoresRedirectTarget(t *testing.T) {
	// HealthCheck -> UpdateFetchedAt -> FinalURL must use the redirect target.
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/start" {
			http.Redirect(w, r, "/final", http.StatusTemporaryRedirect)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	source := &httptest.Server{Listener: listener, Config: &http.Server{Handler: h}}
	source.Start()
	defer source.Close()
	db, err := storage.Open(storage.Options{DSN: t.TempDir() + "/rss.db"})
	if err != nil {
		t.Fatal(err)
	}
	feeds := repository.NewFeedRepository(db)
	arts := repository.NewArticleRepository(db)
	if err := feeds.Create(&model.Feed{ID: "feed-002", URL: source.URL + "/start", Enabled: true}); err != nil {
		t.Fatal(err)
	}
	fetch := fetcher.New(2 * time.Second)
	svc := service.NewFeedService(feeds, arts, fetch)
	router := api.NewRouter(api.Deps{Feed: handler.NewFeedHandler(svc, service.NewFetchService(feeds, arts, fetch, 1, 0))})
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/feeds/feed-002/health", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	var response dto.HealthResponse
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	feed, err := feeds.FindByID("feed-002")
	if err != nil {
		t.Fatal(err)
	}
	want := source.URL + "/final"
	if response.FinalURL != want || feed.FinalURL != want {
		panic("redirect target was not synchronized")
	}
}
