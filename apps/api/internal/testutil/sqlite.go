package testutil

import (
	"net/http/httptest"
	"path/filepath"
	"testing"

	httpserver "accounting/apps/api/internal/http"
	"accounting/apps/api/internal/repository/sqlite"
)

func NewServer(t *testing.T) *httptest.Server {
	t.Helper()

	db, err := sqlite.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() {
		_ = db.Close()
	})

	if err := sqlite.Migrate(db); err != nil {
		t.Fatalf("migrate sqlite: %v", err)
	}
	if err := sqlite.SeedDefaults(db); err != nil {
		t.Fatalf("seed sqlite: %v", err)
	}

	return httptest.NewServer(httpserver.NewRouter(db))
}
