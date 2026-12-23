package workflow

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/Pana77/euprava/backend/internal/quality"
)

var ErrNotFound = errors.New("resource not found")
var ErrInvalid = errors.New("invalid operation")

// Service performs internal operations. Callers must authenticate and authorize
// the principal before invoking these methods.
type Service struct{ DB *sql.DB }

func (s Service) CreateVersion(ctx context.Context, datasetID, publisherID string, schema quality.Schema, records []json.RawMessage) (string, quality.Report, error) {
	var report quality.Report
	if len(records) > 10000 {
		return "", report, ErrInvalid
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return "", report, err
	}
	defer tx.Rollback()
	var title, description string
	err = tx.QueryRowContext(ctx, "SELECT title, description FROM datasets WHERE id=$1 AND publisher_id=$2 AND status <> 'archived' FOR UPDATE", datasetID, publisherID).Scan(&title, &description)
	if errors.Is(err, sql.ErrNoRows) {
		return "", report, ErrNotFound
	}
	if err != nil {
		return "", report, err
	}
	report = quality.Validate(title, description, schema, records)
	schemaJSON, err := json.Marshal(schema)
	if err != nil {
		return "", report, err
	}
	var versionID string
	err = tx.QueryRowContext(ctx, `INSERT INTO dataset_versions(dataset_id,version_number,schema_definition)
        SELECT $1,COALESCE(max(version_number),0)+1,$2::jsonb FROM dataset_versions WHERE dataset_id=$1 RETURNING id`, datasetID, string(schemaJSON)).Scan(&versionID)
	if err != nil {
		return "", report, err
	}
	for i, row := range records {
		// Invalid JSON cannot be stored as JSONB. Keep the report without inserting invalid rows.
		if !json.Valid(row) {
			continue
		}
		if _, err = tx.ExecContext(ctx, "INSERT INTO dataset_records(version_id,row_number,data) VALUES ($1,$2,$3::jsonb)", versionID, i+1, string(row)); err != nil {
			return "", report, err
		}
	}
	issues, err := json.Marshal(report.Issues)
	if err != nil {
		return "", report, err
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO validation_reports(version_id,passed,issues) VALUES ($1,$2,$3::jsonb)", versionID, report.Passed, string(issues)); err != nil {
		return "", report, err
	}
	if err = tx.Commit(); err != nil {
		return "", report, err
	}
	return versionID, report, nil
}

func (s Service) Publish(ctx context.Context, datasetID, publisherID, versionID string) error {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var id string
	err = tx.QueryRowContext(ctx, "SELECT id FROM datasets WHERE id=$1 AND publisher_id=$2 AND status <> 'archived' FOR UPDATE", datasetID, publisherID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	var number int
	var published bool
	err = tx.QueryRowContext(ctx, `SELECT v.version_number, v.published_at IS NOT NULL FROM dataset_versions v
        WHERE v.id=$1 AND v.dataset_id=$2 AND EXISTS(SELECT 1 FROM validation_reports r WHERE r.version_id=v.id AND r.passed=true)`, versionID, datasetID).Scan(&number, &published)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrInvalid
	}
	if err != nil {
		return err
	}
	if published {
		return ErrInvalid
	}
	var latest int
	if err = tx.QueryRowContext(ctx, "SELECT COALESCE(max(version_number),0) FROM dataset_versions WHERE dataset_id=$1 AND published_at IS NOT NULL", datasetID).Scan(&latest); err != nil {
		return err
	}
	if number <= latest {
		return ErrInvalid
	}
	// A new version cannot remove the demonstration label of a dataset.
	if _, err = tx.ExecContext(ctx, `UPDATE dataset_versions SET schema_definition =
        jsonb_set(schema_definition, '{demo}', 'true'::jsonb, true)
        WHERE id=$1 AND EXISTS (
          SELECT 1 FROM dataset_versions previous WHERE previous.dataset_id=$2
          AND previous.published_at IS NOT NULL AND previous.schema_definition->'demo' = 'true'::jsonb
        )`, versionID, datasetID); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "UPDATE dataset_versions SET published_at=now() WHERE id=$1", versionID); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "UPDATE datasets SET status='published', published_at=COALESCE(published_at,now()), updated_at=now() WHERE id=$1", datasetID); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO notification_jobs(user_id,version_id)
        SELECT user_id,$2 FROM subscriptions WHERE dataset_id=$1 ON CONFLICT DO NOTHING`, datasetID, versionID); err != nil {
		return err
	}
	return tx.Commit()
}

func (s Service) Subscribe(ctx context.Context, userID, datasetID string) error {
	result, err := s.DB.ExecContext(ctx, `INSERT INTO subscriptions(user_id,dataset_id)
        SELECT $1,id FROM datasets WHERE id=$2 AND status='published' ON CONFLICT DO NOTHING`, userID, datasetID)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		var exists bool
		if err = s.DB.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM subscriptions WHERE user_id=$1 AND dataset_id=$2)", userID, datasetID).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return ErrNotFound
		}
	}
	return nil
}
func (s Service) Unsubscribe(ctx context.Context, userID, datasetID string) error {
	_, err := s.DB.ExecContext(ctx, "DELETE FROM subscriptions WHERE user_id=$1 AND dataset_id=$2", userID, datasetID)
	return err
}
func (s Service) SetInApp(ctx context.Context, userID string, enabled bool) error {
	_, err := s.DB.ExecContext(ctx, `INSERT INTO notification_preferences(user_id,in_app_enabled) VALUES ($1,$2)
        ON CONFLICT(user_id) DO UPDATE SET in_app_enabled=EXCLUDED.in_app_enabled`, userID, enabled)
	return err
}

func (s Service) NotificationHistory(ctx context.Context, userID string, limit int) ([]string, error) {
	if limit < 1 || limit > 100 {
		return nil, ErrInvalid
	}
	rows, err := s.DB.QueryContext(ctx, "SELECT version_id FROM notifications WHERE user_id=$1 ORDER BY created_at DESC LIMIT $2", userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	versions := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		versions = append(versions, id)
	}
	return versions, rows.Err()
}

// DeliverNotifications processes a bounded batch. Row locks and unique keys
// prevent duplicate delivery when multiple workers run.
func (s Service) DeliverNotifications(ctx context.Context) (int, error) {
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx, `SELECT id,user_id,version_id FROM notification_jobs WHERE processed_at IS NULL
        ORDER BY created_at LIMIT 100 FOR UPDATE SKIP LOCKED`)
	if err != nil {
		return 0, err
	}
	type job struct{ id, userID, versionID string }
	jobs := []job{}
	for rows.Next() {
		var j job
		if err = rows.Scan(&j.id, &j.userID, &j.versionID); err != nil {
			rows.Close()
			return 0, err
		}
		jobs = append(jobs, j)
	}
	if err = rows.Err(); err != nil {
		rows.Close()
		return 0, err
	}
	rows.Close()
	for _, j := range jobs {
		if _, err = tx.ExecContext(ctx, `INSERT INTO notifications(user_id,version_id)
            SELECT $1,$2 WHERE COALESCE((SELECT in_app_enabled FROM notification_preferences WHERE user_id=$1),true)
            AND EXISTS(SELECT 1 FROM subscriptions s JOIN dataset_versions v ON v.dataset_id=s.dataset_id WHERE s.user_id=$1 AND v.id=$2)
            ON CONFLICT DO NOTHING`, j.userID, j.versionID); err != nil {
			return 0, err
		}
		if _, err = tx.ExecContext(ctx, "UPDATE notification_jobs SET processed_at=now() WHERE id=$1", j.id); err != nil {
			return 0, err
		}
	}
	if err = tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit notification batch: %w", err)
	}
	return len(jobs), nil
}
