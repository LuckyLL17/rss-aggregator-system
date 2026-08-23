package verification

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"rss-aggregator/api"
	"rss-aggregator/internal/handler"
	"rss-aggregator/internal/repository"
	"rss-aggregator/internal/service"
	"rss-aggregator/internal/storage"
)

type failingScheduler struct{}

func (failingScheduler) ReloadFromConfig() error { return errors.New("scheduler unavailable") }

func TestScheduleReloadFailureRollsBackConfig(t *testing.T) {
	// UpdateSchedule and ReloadFromConfig must restore state through RestoreSchedule.
	// UpdateSchedule -> ReloadFromConfig -> RestoreSchedule must be atomic.
	db, err := storage.Open(storage.Options{DSN: t.TempDir() + "/rss.db"})
	if err != nil {
		t.Fatal(err)
	}
	cfgSvc := service.NewConfigService(repository.NewConfigRepository(db))
	if _, err := cfgSvc.UpdateSchedule("0 8 * * *", "digest", 24); err != nil {
		t.Fatal(err)
	}
	router := api.NewRouter(api.Deps{Config: handler.NewConfigHandler(cfgSvc, nil, failingScheduler{})})
	body, _ := json.Marshal(map[string]any{"schedule": "0 9 * * *", "digest_mode": "full", "time_window_hours": 6})
	req := httptest.NewRequest(http.MethodPut, "/api/v1/config/schedule", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code == http.StatusOK {
		panic("schedule update reported success after reload failure")
	}
	cfg, err := cfgSvc.Get()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Schedule != "0 8 * * *" || cfg.DigestMode != "digest" || cfg.TimeWindowH != 24 {
		panic("failed reload did not restore previous schedule")
	}
}
