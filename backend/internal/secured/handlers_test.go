package secured

import (
	"database/sql"
	"errors"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/Pana77/euprava/backend/internal/database"
	"github.com/Pana77/euprava/backend/migrations"
	"github.com/gin-gonic/gin"
)

func TestPublisherCannotAccessAnotherDataset(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	db, err := database.Connect(url)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest("GET", "/", nil)
	ctx := c.Request.Context()
	if err = migrations.Apply(ctx, db); err != nil {
		t.Fatal(err)
	}
	var owner, other, user, dataset string
	for _, target := range []*string{&owner, &other} {
		if err = db.QueryRowContext(ctx, "INSERT INTO publishers(name) VALUES (gen_random_uuid()::text) RETURNING id").Scan(target); err != nil {
			t.Fatal(err)
		}
	}
	if err = db.QueryRowContext(ctx, "INSERT INTO users(issuer,subject) VALUES ('test',gen_random_uuid()::text) RETURNING id").Scan(&user); err != nil {
		t.Fatal(err)
	}
	if _, err = db.ExecContext(ctx, "INSERT INTO publisher_memberships(user_id,publisher_id) VALUES ($1,$2)", user, other); err != nil {
		t.Fatal(err)
	}
	if err = db.QueryRowContext(ctx, "INSERT INTO datasets(publisher_id,title) VALUES ($1,'Test') RETURNING id", owner).Scan(&dataset); err != nil {
		t.Fatal(err)
	}
	h := Handler{DB: db}
	var publisher string
	if err = h.publisherForDataset(c, dataset, user, &publisher); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("foreign dataset access: %v", err)
	}
	if _, err = db.ExecContext(ctx, "INSERT INTO publisher_memberships(user_id,publisher_id) VALUES ($1,$2)", user, owner); err != nil {
		t.Fatal(err)
	}
	if err = h.publisherForDataset(c, dataset, user, &publisher); err != nil || publisher != owner {
		t.Fatalf("owned dataset access: %v", err)
	}
}
