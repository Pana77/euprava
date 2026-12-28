package integration

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"
	"sort"
	"time"

	"github.com/Pana77/euprava/backend/internal/auth"
	"github.com/Pana77/euprava/backend/internal/quality"
	"github.com/gin-gonic/gin"
)

const serviceClient = "mup-service"

var uuidPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

type Record struct {
	Month string `json:"month"`
	Count int    `json:"count"`
}

type Submission struct {
	ExternalID string   `json:"externalId"`
	Series     string   `json:"series"`
	Records    []Record `json:"records"`
}

var seriesTitles = map[string]string{
	"monthly_applications": "Monthly application statistics",
	"monthly_documents":    "Monthly document statistics",
}

// Validate accepts only fixed aggregate fields. Counts below five are suppressed.
func Validate(s Submission) bool {
	if !uuidPattern.MatchString(s.ExternalID) || seriesTitles[s.Series] == "" || len(s.Records) == 0 || len(s.Records) > 120 {
		return false
	}
	seen := map[string]bool{}
	for _, record := range s.Records {
		month, err := time.Parse("2006-01", record.Month)
		if err != nil || month.Year() < 2000 || month.Year() > 2100 || record.Count < 5 || record.Count > 1000000000 || seen[record.Month] {
			return false
		}
		seen[record.Month] = true
	}
	return true
}

func RequireService() gin.HandlerFunc {
	return func(c *gin.Context) {
		p := auth.Current(c)
		if p.ClientID != serviceClient || !p.HasRole("mup_submitter") {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Insufficient service permissions"})
			return
		}
		c.Next()
	}
}

type Handler struct{ DB *sql.DB }

func (h Handler) History(c *gin.Context) {
	rows, err := h.DB.QueryContext(c.Request.Context(), `SELECT s.id,s.payload,s.status,s.dataset_id,s.created_at,
		COALESCE((SELECT json_agg(json_build_object('event',e.event,'actor',e.actor,'createdAt',e.created_at)
		ORDER BY e.created_at,e.id) FROM mup_submission_events e WHERE e.submission_id=s.id),'[]'::json)
		FROM mup_submissions s ORDER BY s.created_at DESC,s.id LIMIT 100`)
	if err != nil {
		c.JSON(500, gin.H{"error": "Request failed"})
		return
	}
	defer rows.Close()
	items := []gin.H{}
	for rows.Next() {
		var id, status string
		var payload, events []byte
		var dataset sql.NullString
		var created time.Time
		if err = rows.Scan(&id, &payload, &status, &dataset, &created, &events); err != nil {
			c.JSON(500, gin.H{"error": "Request failed"})
			return
		}
		var datasetID any
		if dataset.Valid {
			datasetID = dataset.String
		}
		items = append(items, gin.H{"submissionId": id, "submission": json.RawMessage(payload), "status": status,
			"datasetId": datasetID, "createdAt": created, "events": json.RawMessage(events)})
	}
	if rows.Err() != nil {
		c.JSON(500, gin.H{"error": "Request failed"})
		return
	}
	c.JSON(200, gin.H{"items": items})
}

func (h Handler) Submit(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 65536)
	decoder := json.NewDecoder(c.Request.Body)
	decoder.DisallowUnknownFields()
	var s Submission
	if decoder.Decode(&s) != nil || decoder.Decode(new(any)) != io.EOF || !Validate(s) {
		c.JSON(400, gin.H{"error": "Invalid aggregate submission"})
		return
	}
	sort.Slice(s.Records, func(i, j int) bool { return s.Records[i].Month < s.Records[j].Month })
	payload, err := json.Marshal(s)
	if err != nil {
		c.JSON(500, gin.H{"error": "Request failed"})
		return
	}
	hash := sha256.Sum256(payload)
	digest := hex.EncodeToString(hash[:])
	tx, err := h.DB.BeginTx(c.Request.Context(), nil)
	if err != nil {
		c.JSON(500, gin.H{"error": "Request failed"})
		return
	}
	defer tx.Rollback()
	var id string
	err = tx.QueryRowContext(c.Request.Context(), `INSERT INTO mup_submissions(client_id,external_id,payload_hash,payload)
		VALUES ($1,$2,$3,$4::jsonb) ON CONFLICT (client_id,external_id) DO NOTHING RETURNING id`,
		serviceClient, s.ExternalID, digest, string(payload)).Scan(&id)
	status := "pending_review"
	code := http.StatusCreated
	if errors.Is(err, sql.ErrNoRows) {
		var existing string
		err = tx.QueryRowContext(c.Request.Context(), `SELECT id,payload_hash,status FROM mup_submissions
			WHERE client_id=$1 AND external_id=$2`, serviceClient, s.ExternalID).Scan(&id, &existing, &status)
		if err == nil && existing != digest {
			c.JSON(409, gin.H{"error": "External identifier already used for different data"})
			return
		}
		code = http.StatusOK
	} else if err == nil {
		_, err = tx.ExecContext(c.Request.Context(), `INSERT INTO mup_submission_events(submission_id,event,actor)
			VALUES ($1,'received',$2)`, id, serviceClient)
	}
	if err != nil || tx.Commit() != nil {
		c.JSON(500, gin.H{"error": "Request failed"})
		return
	}
	c.JSON(code, gin.H{"submissionId": id, "status": status})
}

// Publish creates a public dataset only after an administrator approves the stored aggregate.
func (h Handler) Publish(c *gin.Context) {
	id := c.Param("id")
	if !uuidPattern.MatchString(id) {
		c.JSON(400, gin.H{"error": "Invalid identifier"})
		return
	}
	ctx := c.Request.Context()
	tx, err := h.DB.BeginTx(ctx, nil)
	if err != nil {
		c.JSON(500, gin.H{"error": "Request failed"})
		return
	}
	defer tx.Rollback()
	var payload []byte
	var status string
	err = tx.QueryRowContext(ctx, "SELECT payload,status FROM mup_submissions WHERE id=$1 FOR UPDATE", id).Scan(&payload, &status)
	if errors.Is(err, sql.ErrNoRows) {
		c.JSON(404, gin.H{"error": "Submission not found"})
		return
	}
	if err != nil {
		c.JSON(500, gin.H{"error": "Request failed"})
		return
	}
	if status != "pending_review" {
		c.JSON(409, gin.H{"error": "Submission already published"})
		return
	}
	var s Submission
	if json.Unmarshal(payload, &s) != nil || !Validate(s) {
		c.JSON(409, gin.H{"error": "Submission invalid"})
		return
	}
	datasetID, err := publishDataset(ctx, tx, s)
	if err == nil {
		_, err = tx.ExecContext(ctx, "UPDATE mup_submissions SET status='published',dataset_id=$2 WHERE id=$1", id, datasetID)
	}
	if err == nil {
		_, err = tx.ExecContext(ctx, "INSERT INTO mup_submission_events(submission_id,event,actor) VALUES ($1,'published',$2)", id, auth.Current(c).Subject)
	}
	if err != nil || tx.Commit() != nil {
		c.JSON(500, gin.H{"error": "Request failed"})
		return
	}
	c.JSON(200, gin.H{"datasetId": datasetID, "status": "published"})
}

func publishDataset(ctx context.Context, tx *sql.Tx, s Submission) (string, error) {
	var publisher, dataset, version string
	err := tx.QueryRowContext(ctx, `INSERT INTO publishers(name) VALUES ('MUP aggregate statistics')
		ON CONFLICT (name) DO UPDATE SET name=EXCLUDED.name RETURNING id`).Scan(&publisher)
	if err != nil {
		return "", err
	}
	title := seriesTitles[s.Series]
	description := "Aggregated monthly counts supplied by the MUP service."
	schema := quality.Schema{Fields: map[string]quality.Field{
		"month": {Type: "string", Required: true}, "count": {Type: "number", Required: true},
	}}
	records := make([]json.RawMessage, 0, len(s.Records))
	for _, r := range s.Records {
		b, e := json.Marshal(r)
		if e != nil {
			return "", e
		}
		records = append(records, b)
	}
	report := quality.Validate(title, description, schema, records)
	if !report.Passed {
		return "", errors.New("aggregate validation failed")
	}
	err = tx.QueryRowContext(ctx, `INSERT INTO datasets(publisher_id,title,description,status,published_at)
		VALUES ($1,$2,$3,'published',now()) RETURNING id`, publisher, title, description).Scan(&dataset)
	if err != nil {
		return "", err
	}
	schemaJSON, err := json.Marshal(schema)
	if err != nil {
		return "", err
	}
	err = tx.QueryRowContext(ctx, `INSERT INTO dataset_versions(dataset_id,version_number,schema_definition,published_at)
		VALUES ($1,1,$2::jsonb,now()) RETURNING id`, dataset, string(schemaJSON)).Scan(&version)
	if err != nil {
		return "", err
	}
	for i, r := range records {
		if _, err = tx.ExecContext(ctx, "INSERT INTO dataset_records(version_id,row_number,data) VALUES ($1,$2,$3::jsonb)", version, i+1, string(r)); err != nil {
			return "", err
		}
	}
	issues, err := json.Marshal(report.Issues)
	if err != nil {
		return "", err
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO validation_reports(version_id,passed,issues) VALUES ($1,true,$2::jsonb)", version, string(issues))
	return dataset, err
}
