package catalog

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type Dataset struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Publisher   string    `json:"publisher"`
	Categories  []string  `json:"categories"`
	VersionID   string    `json:"versionId"`
	PublishedAt time.Time `json:"publishedAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
	Demo        bool      `json:"demo"`
}

type Repository struct{ DB *sql.DB }

const datasetSelect = `SELECT d.id, d.title, d.description, p.name,
    COALESCE((SELECT json_agg(c.name ORDER BY c.name) FROM dataset_categories dc JOIN categories c ON c.id=dc.category_id WHERE dc.dataset_id=d.id), '[]'),
    v.id, d.published_at, d.updated_at, COALESCE((v.schema_definition->>'demo')::boolean, false)
    FROM datasets d JOIN publishers p ON p.id=d.publisher_id
    JOIN LATERAL (SELECT id, schema_definition FROM dataset_versions WHERE dataset_id=d.id AND published_at IS NOT NULL ORDER BY version_number DESC LIMIT 1) v ON true
    WHERE d.status='published' AND d.published_at IS NOT NULL `

func scanDataset(row interface{ Scan(...any) error }) (Dataset, error) {
	var d Dataset
	var categories []byte
	err := row.Scan(&d.ID, &d.Title, &d.Description, &d.Publisher, &categories, &d.VersionID, &d.PublishedAt, &d.UpdatedAt, &d.Demo)
	if err != nil {
		return d, err
	}
	err = json.Unmarshal(categories, &d.Categories)
	return d, err
}

func (r Repository) Get(ctx context.Context, id string) (Dataset, error) {
	return scanDataset(r.DB.QueryRowContext(ctx, datasetSelect+" AND d.id=$1::uuid", id))
}

type Filter struct {
	Query, Category, Publisher, Sort                   string
	PublishedFrom, PublishedTo, UpdatedFrom, UpdatedTo *time.Time
	Page, Limit                                        int
}

func (r Repository) List(ctx context.Context, f Filter) ([]Dataset, int, error) {
	where := ` AND ($1='' OR d.title ILIKE '%'||$1||'%' OR d.description ILIKE '%'||$1||'%')
    AND ($2='' OR EXISTS(SELECT 1 FROM dataset_categories dc JOIN categories c ON c.id=dc.category_id WHERE dc.dataset_id=d.id AND c.name=$2))
    AND ($3='' OR p.name ILIKE '%'||$3||'%')
    AND ($4::timestamptz IS NULL OR d.published_at >= $4)
    AND ($5::timestamptz IS NULL OR d.published_at < $5)
    AND ($6::timestamptz IS NULL OR d.updated_at >= $6)
    AND ($7::timestamptz IS NULL OR d.updated_at < $7)`
	args := []any{f.Query, f.Category, f.Publisher, f.PublishedFrom, f.PublishedTo, f.UpdatedFrom, f.UpdatedTo}
	var total int
	if err := r.DB.QueryRowContext(ctx, "SELECT count(*) FROM ("+datasetSelect+where+") results", args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	order := map[string]string{"updated": "d.updated_at DESC", "published": "d.published_at DESC", "title": "d.title ASC"}[f.Sort]
	if order == "" {
		order = "d.updated_at DESC"
	}
	args = append(args, f.Limit, (f.Page-1)*f.Limit)
	rows, err := r.DB.QueryContext(ctx, datasetSelect+where+" ORDER BY "+order+", d.id LIMIT $8 OFFSET $9", args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	items := []Dataset{}
	for rows.Next() {
		d, err := scanDataset(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, d)
	}
	return items, total, rows.Err()
}

func (r Repository) Records(ctx context.Context, version, query string, limit, offset int) ([]json.RawMessage, int, error) {
	where := " FROM dataset_records WHERE version_id=$1 AND ($2='' OR data::text ILIKE '%'||$2||'%')"
	var total int
	if err := r.DB.QueryRowContext(ctx, "SELECT count(*)"+where, version, query).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.DB.QueryContext(ctx, "SELECT data"+where+" ORDER BY row_number LIMIT $3 OFFSET $4", version, query, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	data := []json.RawMessage{}
	for rows.Next() {
		var row []byte
		if err := rows.Scan(&row); err != nil {
			return nil, 0, err
		}
		data = append(data, json.RawMessage(row))
	}
	return data, total, rows.Err()
}

func (r Repository) Statistics(ctx context.Context, version string) (map[string]any, error) {
	var count int
	if err := r.DB.QueryRowContext(ctx, "SELECT count(*) FROM dataset_records WHERE version_id=$1", version).Scan(&count); err != nil {
		return nil, err
	}
	rows, err := r.DB.QueryContext(ctx, `SELECT e.key, min((e.value::text)::numeric), max((e.value::text)::numeric), avg((e.value::text)::numeric)
        FROM dataset_records r CROSS JOIN LATERAL jsonb_each(r.data) e
        WHERE r.version_id=$1 AND jsonb_typeof(e.value)='number' GROUP BY e.key ORDER BY e.key`, version)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	columns := []map[string]any{}
	for rows.Next() {
		var key string
		var min, max, avg float64
		if err := rows.Scan(&key, &min, &max, &avg); err != nil {
			return nil, err
		}
		columns = append(columns, map[string]any{"field": key, "min": min, "max": max, "average": avg})
	}
	return map[string]any{"recordCount": count, "numericColumns": columns}, rows.Err()
}

type Handler struct{ Repo Repository }

func fail(c *gin.Context, status int, message string) { c.JSON(status, gin.H{"error": message}) }
func validID(id string) bool {
	if len(id) != 36 {
		return false
	}
	for i, ch := range id {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			if ch != '-' {
				return false
			}
		} else if !strings.ContainsRune("0123456789abcdefABCDEF", ch) {
			return false
		}
	}
	return true
}
func pagination(c *gin.Context) (int, int, bool) {
	page, err := strconv.Atoi(c.DefaultQuery("page", "1"))
	if err != nil || page < 1 || page > 100000 {
		return 0, 0, false
	}
	limit, err := strconv.Atoi(c.DefaultQuery("limit", "20"))
	if err != nil || limit < 1 || limit > 100 {
		return 0, 0, false
	}
	return page, limit, true
}
func (h Handler) List(c *gin.Context) {
	page, limit, ok := pagination(c)
	if !ok {
		fail(c, 400, "Invalid pagination")
		return
	}
	f := Filter{Query: c.Query("query"), Category: c.Query("category"), Publisher: c.Query("publisher"), Sort: c.DefaultQuery("sort", "updated"), Page: page, Limit: limit}
	if f.Sort != "updated" && f.Sort != "published" && f.Sort != "title" {
		fail(c, 400, "Invalid sort")
		return
	}
	format := c.Query("format")
	if format != "" && format != "csv" && format != "json" {
		fail(c, 400, "Invalid format")
		return
	}
	for name, target := range map[string]**time.Time{"publishedFrom": &f.PublishedFrom, "publishedTo": &f.PublishedTo, "updatedFrom": &f.UpdatedFrom, "updatedTo": &f.UpdatedTo} {
		if value := c.Query(name); value != "" {
			parsed, err := time.Parse("2006-01-02", value)
			if err != nil {
				fail(c, 400, "Invalid date")
				return
			}
			if strings.HasSuffix(name, "To") {
				parsed = parsed.AddDate(0, 0, 1)
			}
			*target = &parsed
		}
	}
	items, total, err := h.Repo.List(c.Request.Context(), f)
	if err != nil {
		fail(c, 500, "Unable to load catalog")
		return
	}
	c.JSON(200, gin.H{"items": items, "total": total, "page": page, "limit": limit})
}
func (h Handler) dataset(c *gin.Context) (Dataset, bool) {
	id := c.Param("id")
	if !validID(id) {
		fail(c, 400, "Invalid dataset identifier")
		return Dataset{}, false
	}
	d, err := h.Repo.Get(c.Request.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		fail(c, 404, "Dataset not found")
		return d, false
	}
	if err != nil {
		fail(c, 500, "Unable to load dataset")
		return d, false
	}
	return d, true
}
func (h Handler) Detail(c *gin.Context) {
	if d, ok := h.dataset(c); ok {
		c.JSON(200, d)
	}
}
func (h Handler) Records(c *gin.Context) {
	d, ok := h.dataset(c)
	if !ok {
		return
	}
	page, limit, ok := pagination(c)
	if !ok {
		fail(c, 400, "Invalid pagination")
		return
	}
	rows, total, err := h.Repo.Records(c.Request.Context(), d.VersionID, c.Query("query"), limit, (page-1)*limit)
	if err != nil {
		fail(c, 500, "Unable to load records")
		return
	}
	c.JSON(200, gin.H{"items": rows, "total": total, "page": page, "limit": limit})
}
func (h Handler) Statistics(c *gin.Context) {
	d, ok := h.dataset(c)
	if !ok {
		return
	}
	stats, err := h.Repo.Statistics(c.Request.Context(), d.VersionID)
	if err != nil {
		fail(c, 500, "Unable to load statistics")
		return
	}
	c.JSON(200, stats)
}
func (h Handler) Download(c *gin.Context) {
	d, ok := h.dataset(c)
	if !ok {
		return
	}
	format := c.DefaultQuery("format", "json")
	if format != "json" && format != "csv" {
		fail(c, 400, "Invalid format")
		return
	}
	rows, total, err := h.Repo.Records(c.Request.Context(), d.VersionID, c.Query("query"), 10001, 0)
	if err != nil {
		fail(c, 500, "Unable to export records")
		return
	}
	if total > 10000 {
		fail(c, 413, "Export exceeds the record limit")
		return
	}
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s.%s\"", d.ID, format))
	if format == "json" {
		c.Data(http.StatusOK, "application/json", mustJSON(rows))
		return
	}
	data, err := encodeCSV(rows)
	if err != nil {
		fail(c, 500, "Unable to encode CSV")
		return
	}
	c.Data(http.StatusOK, "text/csv; charset=utf-8", data)
}
func (h Handler) DownloadInfo(c *gin.Context) {
	d, ok := h.dataset(c)
	if !ok {
		return
	}
	base := "/api/v1/datasets/" + d.ID + "/download"
	c.JSON(http.StatusOK, gin.H{"datasetId": d.ID, "versionId": d.VersionID, "maxRecords": 10000,
		"formats": []gin.H{{"format": "csv", "url": base + "?format=csv"}, {"format": "json", "url": base + "?format=json"}}})
}
func mustJSON(v any) []byte { b, _ := json.Marshal(v); return b }
