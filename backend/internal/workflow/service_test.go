package workflow_test

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/Pana77/euprava/backend/internal/database"
	"github.com/Pana77/euprava/backend/internal/quality"
	"github.com/Pana77/euprava/backend/internal/workflow"
	"github.com/Pana77/euprava/backend/migrations"
)

func TestWorkflowIntegration(t *testing.T) {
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
	var publisher, user, dataset string
	if err = db.QueryRowContext(ctx, "INSERT INTO publishers(name) VALUES (gen_random_uuid()::text) RETURNING id").Scan(&publisher); err != nil {
		t.Fatal(err)
	}
	if err = db.QueryRowContext(ctx, "INSERT INTO users(issuer,subject) VALUES ('test',gen_random_uuid()::text) RETURNING id").Scan(&user); err != nil {
		t.Fatal(err)
	}
	if err = db.QueryRowContext(ctx, "INSERT INTO datasets(publisher_id,title,description) VALUES ($1,'Test dataset','Test description') RETURNING id", publisher).Scan(&dataset); err != nil {
		t.Fatal(err)
	}
	s := workflow.Service{DB: db}
	schema := quality.Schema{Fields: map[string]quality.Field{"value": {Type: "number", Required: true}}}
	good := []json.RawMessage{json.RawMessage(`{"value":12}`)}
	bad := []json.RawMessage{json.RawMessage(`{"value":"invalid"}`)}
	invalid, report, err := s.CreateVersion(ctx, dataset, publisher, schema, bad)
	if err != nil || report.Passed {
		t.Fatalf("invalid version: %v %+v", err, report)
	}
	if err = s.Publish(ctx, dataset, publisher, invalid); !errors.Is(err, workflow.ErrInvalid) {
		t.Fatalf("invalid publish: %v", err)
	}
	first, report, err := s.CreateVersion(ctx, dataset, publisher, schema, good)
	if err != nil || !report.Passed {
		t.Fatalf("create: %v %+v", err, report)
	}
	if _, err = db.ExecContext(ctx, "UPDATE dataset_versions SET schema_definition=jsonb_set(schema_definition,'{demo}','true') WHERE id=$1", first); err != nil {
		t.Fatal(err)
	}
	if err = s.Publish(ctx, dataset, publisher, first); err != nil {
		t.Fatal(err)
	}
	if err = s.Subscribe(ctx, user, dataset); err != nil {
		t.Fatal(err)
	}
	if err = s.Subscribe(ctx, user, dataset); err != nil {
		t.Fatal(err)
	}
	second, _, err := s.CreateVersion(ctx, dataset, publisher, schema, good)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Publish(ctx, dataset, publisher, second); err != nil {
		t.Fatal(err)
	}
	var demo bool
	if err = db.QueryRowContext(ctx, "SELECT COALESCE((schema_definition->>'demo')::boolean,false) FROM dataset_versions WHERE id=$1", second).Scan(&demo); err != nil || !demo {
		t.Fatalf("demo label lost: %v", err)
	}
	if _, err = s.DeliverNotifications(ctx); err != nil {
		t.Fatal(err)
	}
	history, err := s.NotificationHistory(ctx, user, 20)
	if err != nil || len(history) != 1 || history[0] != second {
		t.Fatalf("history: %v %v", history, err)
	}
	if _, err = s.DeliverNotifications(ctx); err != nil {
		t.Fatal(err)
	}
	history, err = s.NotificationHistory(ctx, user, 20)
	if err != nil || len(history) != 1 {
		t.Fatalf("duplicate delivery: %v %v", history, err)
	}
	if err = s.Unsubscribe(ctx, user, dataset); err != nil {
		t.Fatal(err)
	}
	if err = s.SetInApp(ctx, user, false); err != nil {
		t.Fatal(err)
	}
}
