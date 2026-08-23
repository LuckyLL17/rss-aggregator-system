package verification

import (
	"testing"

	"rss-aggregator/internal/repository"
	"rss-aggregator/internal/storage"
)

func TestOpenedDatabaseRemainsUsableAfterInitialization(t *testing.T) {
	// storage.Open must not run sqlDB.Close before callers use GetOrCreate.
	// storage.Open -> sqlDB.Close -> GetOrCreate is the resource lifecycle.
	db, err := storage.Open(storage.Options{DSN: t.TempDir() + "/rss.db"})
	if err != nil {
		t.Fatal(err)
	}
	var got int64
	if err := db.Table("user_configs").Count(&got).Error; err != nil {
		panic("database handle became unusable after initialization")
	}
	if _, err := repository.NewConfigRepository(db).GetOrCreate(nil); err != nil {
		t.Fatal(err)
	}
}
