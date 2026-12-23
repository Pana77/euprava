package catalog

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type Version struct {
	ID          string `json:"id"`
	Number      int    `json:"number"`
	PublishedAt string `json:"publishedAt"`
}

func (h Handler) Versions(c *gin.Context) {
	d, ok := h.dataset(c)
	if !ok {
		return
	}
	rows, err := h.Repo.DB.QueryContext(c.Request.Context(), `SELECT id,version_number,published_at
        FROM dataset_versions WHERE dataset_id=$1 AND published_at IS NOT NULL ORDER BY version_number DESC`, d.ID)
	if err != nil {
		fail(c, 500, "Unable to load versions")
		return
	}
	defer rows.Close()
	versions := []Version{}
	for rows.Next() {
		var v Version
		var published time.Time
		if err = rows.Scan(&v.ID, &v.Number, &published); err != nil {
			fail(c, 500, "Unable to load versions")
			return
		}
		v.PublishedAt = published.UTC().Format(time.RFC3339)
		versions = append(versions, v)
	}
	if rows.Err() != nil {
		fail(c, 500, "Unable to load versions")
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": versions})
}
func (h Handler) VersionReport(c *gin.Context) {
	d, ok := h.dataset(c)
	if !ok {
		return
	}
	version := c.Param("versionId")
	if !validID(version) {
		fail(c, 400, "Invalid version identifier")
		return
	}
	var passed bool
	var issues []byte
	err := h.Repo.DB.QueryRowContext(c.Request.Context(), `SELECT r.passed,r.issues FROM validation_reports r
        JOIN dataset_versions v ON v.id=r.version_id WHERE v.id=$1 AND v.dataset_id=$2 AND v.published_at IS NOT NULL
        ORDER BY r.created_at DESC LIMIT 1`, version, d.ID).Scan(&passed, &issues)
	if errors.Is(err, sql.ErrNoRows) {
		fail(c, 404, "Validation report not found")
		return
	}
	if err != nil {
		fail(c, 500, "Unable to load validation report")
		return
	}
	c.JSON(200, gin.H{"passed": passed, "issues": json.RawMessage(issues)})
}
