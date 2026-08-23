package verification

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"rss-aggregator/api"
	"rss-aggregator/internal/handler"
	"rss-aggregator/internal/repository"
	"rss-aggregator/internal/service"
	"rss-aggregator/internal/storage"
)

type scheduleReloadProbe struct{ calls int }

func (p *scheduleReloadProbe) ReloadFromConfig() error { p.calls++; return nil }

func TestScheduleModeChangeReloadsWorker(t *testing.T) {
	// UpdateSchedule must invoke ReloadFromConfig when DigestMode changes.
	// UpdateSchedule -> ReloadFromConfig must observe DigestMode changes.
	db, err := storage.Open(storage.Options{DSN: t.TempDir() + "/rss.db"})
	if err != nil {
		t.Fatal(err)
	}
	cfgSvc := service.NewConfigService(repository.NewConfigRepository(db))
	probe := &scheduleReloadProbe{}
	router := api.NewRouter(api.Deps{Config: handler.NewConfigHandler(cfgSvc, nil, probe)})
	body, _ := json.Marshal(map[string]any{"schedule": "0 8 * * *", "digest_mode": "full", "time_window_hours": 6})
	req := httptest.NewRequest(http.MethodPut, "/api/v1/config/schedule", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if probe.calls != 1 {
		panic("mode/window update did not reload scheduler")
	}
}
