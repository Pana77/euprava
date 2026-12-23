package secured

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"regexp"

	"github.com/Pana77/euprava/backend/internal/auth"
	"github.com/Pana77/euprava/backend/internal/quality"
	"github.com/Pana77/euprava/backend/internal/workflow"
	"github.com/gin-gonic/gin"
)

type Handler struct {
	DB       *sql.DB
	Workflow workflow.Service
}

var uuidPattern = regexp.MustCompile("^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$")

func respond(c *gin.Context, err error) {
	switch {
	case errors.Is(err, workflow.ErrNotFound), errors.Is(err, sql.ErrNoRows):
		c.JSON(http.StatusNotFound, gin.H{"error": "Resource not found"})
	case errors.Is(err, workflow.ErrInvalid):
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid operation"})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Request failed"})
	}
}
func valid(c *gin.Context, names ...string) bool {
	for _, name := range names {
		if !uuidPattern.MatchString(c.Param(name)) {
			c.JSON(400, gin.H{"error": "Invalid identifier"})
			return false
		}
	}
	return true
}
func (h Handler) user(c *gin.Context) (string, bool) {
	p := auth.Current(c)
	var id string
	err := h.DB.QueryRowContext(c.Request.Context(), `INSERT INTO users(issuer,subject) VALUES ($1,$2)
        ON CONFLICT(issuer,subject) DO UPDATE SET subject=EXCLUDED.subject RETURNING id`, p.Issuer, p.Subject).Scan(&id)
	if err != nil {
		respond(c, err)
		return "", false
	}
	return id, true
}
func (h Handler) Me(c *gin.Context) {
	p := auth.Current(c)
	c.JSON(200, gin.H{"subject": p.Subject, "roles": p.Roles})
}
func (h Handler) Subscribe(c *gin.Context) {
	if !valid(c, "id") {
		return
	}
	user, ok := h.user(c)
	if !ok {
		return
	}
	var err error
	if c.Request.Method == http.MethodDelete {
		err = h.Workflow.Unsubscribe(c.Request.Context(), user, c.Param("id"))
	} else {
		err = h.Workflow.Subscribe(c.Request.Context(), user, c.Param("id"))
	}
	if err != nil {
		respond(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
func (h Handler) Subscriptions(c *gin.Context) {
	user, ok := h.user(c)
	if !ok {
		return
	}
	rows, err := h.DB.QueryContext(c.Request.Context(), "SELECT dataset_id FROM subscriptions WHERE user_id=$1 ORDER BY created_at DESC", user)
	if err != nil {
		respond(c, err)
		return
	}
	defer rows.Close()
	ids := []string{}
	for rows.Next() {
		var id string
		if err = rows.Scan(&id); err != nil {
			respond(c, err)
			return
		}
		ids = append(ids, id)
	}
	if err = rows.Err(); err != nil {
		respond(c, err)
		return
	}
	c.JSON(200, gin.H{"items": ids})
}
func (h Handler) Notifications(c *gin.Context) {
	user, ok := h.user(c)
	if !ok {
		return
	}
	ids, err := h.Workflow.NotificationHistory(c.Request.Context(), user, 100)
	if err != nil {
		respond(c, err)
		return
	}
	c.JSON(200, gin.H{"versionIds": ids})
}
func decode(c *gin.Context, target any) bool {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 2<<20)
	decoder := json.NewDecoder(c.Request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request body"})
		return false
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		c.JSON(400, gin.H{"error": "Invalid request body"})
		return false
	}
	return true
}
func (h Handler) Preferences(c *gin.Context) {
	var body struct {
		InAppEnabled *bool `json:"inAppEnabled"`
	}
	if !decode(c, &body) {
		return
	}
	if body.InAppEnabled == nil {
		c.JSON(400, gin.H{"error": "inAppEnabled is required"})
		return
	}
	user, ok := h.user(c)
	if !ok {
		return
	}
	if err := h.Workflow.SetInApp(c.Request.Context(), user, *body.InAppEnabled); err != nil {
		respond(c, err)
		return
	}
	c.Status(204)
}
func (h Handler) CreateVersion(c *gin.Context) {
	if !valid(c, "id") {
		return
	}
	user, ok := h.user(c)
	if !ok {
		return
	}
	var publisher string
	err := h.publisherForDataset(c, c.Param("id"), user, &publisher)
	if err != nil {
		respond(c, err)
		return
	}
	var body struct {
		Schema  quality.Schema    `json:"schema"`
		Records []json.RawMessage `json:"records"`
	}
	if !decode(c, &body) {
		return
	}
	id, report, err := h.Workflow.CreateVersion(c.Request.Context(), c.Param("id"), publisher, body.Schema, body.Records)
	if err != nil {
		respond(c, err)
		return
	}
	c.JSON(201, gin.H{"versionId": id, "validation": report})
}

func (h Handler) publisherForDataset(c *gin.Context, datasetID, userID string, publisher *string) error {
	return h.DB.QueryRowContext(c.Request.Context(), `SELECT d.publisher_id FROM datasets d
        JOIN publisher_memberships m ON m.publisher_id=d.publisher_id WHERE d.id=$1 AND m.user_id=$2`, datasetID, userID).Scan(publisher)
}
func (h Handler) Publish(c *gin.Context) {
	if !valid(c, "id", "versionId") {
		return
	}
	var publisher string
	err := h.DB.QueryRowContext(c.Request.Context(), "SELECT publisher_id FROM datasets WHERE id=$1", c.Param("id")).Scan(&publisher)
	if err != nil {
		respond(c, err)
		return
	}
	if err = h.Workflow.Publish(c.Request.Context(), c.Param("id"), publisher, c.Param("versionId")); err != nil {
		respond(c, err)
		return
	}
	c.Status(204)
}
func (h Handler) AdminDatasets(c *gin.Context) {
	rows, err := h.DB.QueryContext(c.Request.Context(), "SELECT id,title,status FROM datasets ORDER BY updated_at DESC,id LIMIT 100")
	if err != nil {
		respond(c, err)
		return
	}
	defer rows.Close()
	items := []gin.H{}
	for rows.Next() {
		var id, title, status string
		if err = rows.Scan(&id, &title, &status); err != nil {
			respond(c, err)
			return
		}
		items = append(items, gin.H{"id": id, "title": title, "status": status})
	}
	if err = rows.Err(); err != nil {
		respond(c, err)
		return
	}
	c.JSON(200, gin.H{"items": items})
}
