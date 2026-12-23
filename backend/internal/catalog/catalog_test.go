package catalog_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Pana77/euprava/backend/internal/database"
	"github.com/Pana77/euprava/backend/internal/routes"
	"github.com/Pana77/euprava/backend/migrations"
	"github.com/Pana77/euprava/backend/seed"
)

func TestCatalogIntegration(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	db, err := database.Connect(url)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if err = migrations.Apply(ctx, db); err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(ctx, seed.DemoSQL); err != nil {
		t.Fatal(err)
	}
	router := routes.New(db)
	for _, tc := range []struct {
		path     string
		status   int
		contains string
	}{
		{"/api/v1/datasets?category=transport&limit=1", 200, "Monthly transport statistics"},
		{"/api/v1/datasets?query=nonexistent", 200, `"items":[]`},
		{"/api/v1/datasets?limit=0", 400, "Invalid pagination"},
		{"/api/v1/datasets/not-a-uuid", 400, "Invalid dataset identifier"},
		{"/api/v1/datasets/30000000-0000-4000-8000-000000000001/records?limit=2", 200, `"total":6`},
		{"/api/v1/datasets/30000000-0000-4000-8000-000000000001/statistics", 200, `"recordCount":6`},
		{"/api/v1/datasets/30000000-0000-4000-8000-000000000001/download?format=csv", 200, "period"},
		{"/api/v1/datasets/30000000-0000-4000-8000-000000000001/download?format=json", 200, `"value"`},
	} {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if w.Code != tc.status || !strings.Contains(w.Body.String(), tc.contains) {
			t.Errorf("%s: status %d body %s", tc.path, w.Code, w.Body.String())
		}
	}
}
