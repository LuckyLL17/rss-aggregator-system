package verification

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"rss-aggregator/api"
	"rss-aggregator/internal/handler"
	"rss-aggregator/internal/repository"
	"rss-aggregator/internal/service"
	"rss-aggregator/internal/storage"
	"rss-aggregator/pkg/fetcher"
)

func TestConcurrentCreateFeedHasSingleWinner(t *testing.T) {
	// POST /api/v1/feeds -> AddFeed -> Create must preserve duplicate errors.
	db, err := storage.Open(storage.Options{DSN: t.TempDir() + "/rss.db", MaxOpenConns: 20})
	if err != nil {
		t.Fatal(err)
	}
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/rss+xml")
		fmt.Fprint(w, `<?xml version="1.0"?><rss version="2.0"><channel><title>shared</title><link>https://example.test</link></channel></rss>`)
	})
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	source := &httptest.Server{Listener: listener, Config: &http.Server{Handler: h}}
	source.Start()
	defer source.Close()

	feeds := repository.NewFeedRepository(db)
	arts := repository.NewArticleRepository(db)
	svc := service.NewFeedService(feeds, arts, fetcher.New(2*time.Second))
	router := api.NewRouter(api.Deps{Feed: handler.NewFeedHandler(svc, nil)})
	const callers = 12
	start := make(chan struct{})
	codes := make(chan int, callers)
	var wg sync.WaitGroup
	for i := 0; i < callers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			body, _ := json.Marshal(map[string]string{"url": source.URL})
			req := httptest.NewRequest(http.MethodPost, "/api/v1/feeds", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			codes <- w.Code
		}()
	}
	close(start)
	wg.Wait()
	close(codes)
	created, conflicts := 0, 0
	for code := range codes {
		if code == http.StatusCreated {
			created++
		} else if code == http.StatusConflict {
			conflicts++
		} else {
			panic(fmt.Sprintf("unexpected HTTP status: %d", code))
		}
	}
	var rows int64
	if err := db.Table("feeds").Count(&rows).Error; err != nil {
		t.Fatal(err)
	}
	if created != 1 || conflicts != callers-1 || rows != 1 {
		panic(fmt.Sprintf("created=%d conflicts=%d rows=%d", created, conflicts, rows))
	}
}
