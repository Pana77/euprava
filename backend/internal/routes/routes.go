package routes

import (
	"database/sql"

	"github.com/Pana77/euprava/backend/internal/catalog"
	"github.com/Pana77/euprava/backend/internal/handlers"
	"github.com/Pana77/euprava/backend/internal/middleware"
	"github.com/gin-gonic/gin"
)

func New(db handlers.Pinger) *gin.Engine {
	router := gin.New()
	router.Use(middleware.RequestLog(), middleware.Recover())
	router.GET("/health/live", handlers.Live)
	router.GET("/health/ready", handlers.Ready(db))
	if connection, ok := db.(*sql.DB); ok {
		h := catalog.Handler{Repo: catalog.Repository{DB: connection}}
		api := router.Group("/api/v1")
		api.GET("/datasets", h.List)
		api.GET("/datasets/:id", h.Detail)
		api.GET("/datasets/:id/records", h.Records)
		api.GET("/datasets/:id/statistics", h.Statistics)
		api.GET("/datasets/:id/download", h.Download)
		api.GET("/datasets/:id/versions", h.Versions)
		api.GET("/datasets/:id/versions/:versionId/validation", h.VersionReport)
	}
	return router
}
