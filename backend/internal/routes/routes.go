package routes

import (
	"database/sql"

	"github.com/Pana77/euprava/backend/internal/auth"
	"github.com/Pana77/euprava/backend/internal/catalog"
	"github.com/Pana77/euprava/backend/internal/handlers"
	"github.com/Pana77/euprava/backend/internal/integration"
	"github.com/Pana77/euprava/backend/internal/middleware"
	"github.com/Pana77/euprava/backend/internal/secured"
	"github.com/Pana77/euprava/backend/internal/workflow"
	"github.com/gin-gonic/gin"
)

func New(db handlers.Pinger, verifiers ...*auth.Verifier) *gin.Engine {
	router := gin.New()
	router.Use(middleware.RequestLog(), middleware.Recover())
	router.GET("/health/live", handlers.Live)
	router.GET("/health/ready", handlers.Ready(db))
	connection, ok := db.(*sql.DB)
	if !ok {
		return router
	}
	h := catalog.Handler{Repo: catalog.Repository{DB: connection}}
	api := router.Group("/api/v1")
	api.GET("/datasets", h.List)
	api.GET("/datasets/:id", h.Detail)
	api.GET("/datasets/:id/records", h.Records)
	api.GET("/datasets/:id/statistics", h.Statistics)
	api.GET("/datasets/:id/download", h.Download)
	api.GET("/datasets/:id/download-info", h.DownloadInfo)
	api.GET("/datasets/:id/versions", h.Versions)
	api.GET("/datasets/:id/versions/:versionId/validation", h.VersionReport)

	var verifier *auth.Verifier
	if len(verifiers) > 0 {
		verifier = verifiers[0]
	}
	securedHandler := secured.Handler{DB: connection, Workflow: workflow.Service{DB: connection}}
	protected := api.Group("")
	protected.Use(auth.Authenticate(verifier))
	mup := integration.Handler{DB: connection}
	service := protected.Group("/integrations/mup")
	service.Use(integration.RequireService())
	service.POST("/submissions", mup.Submit)
	protected.GET("/me", securedHandler.Me)
	citizen := protected.Group("")
	citizen.Use(auth.RequireRole("citizen"))
	citizen.GET("/me/subscriptions", securedHandler.Subscriptions)
	citizen.GET("/me/notifications", securedHandler.Notifications)
	citizen.PATCH("/me/notification-preferences", securedHandler.Preferences)
	citizen.POST("/datasets/:id/subscriptions", securedHandler.Subscribe)
	citizen.DELETE("/datasets/:id/subscriptions", securedHandler.Subscribe)
	publisher := protected.Group("")
	publisher.Use(auth.RequireRole("data_publisher"))
	publisher.POST("/datasets/:id/versions", securedHandler.CreateVersion)
	admin := protected.Group("/admin")
	admin.Use(auth.RequireRole("administrator"))
	admin.GET("/integrations/mup/submissions", mup.History)
	admin.POST("/integrations/mup/submissions/:id/publish", mup.Publish)
	admin.GET("/datasets", securedHandler.AdminDatasets)
	admin.POST("/datasets/:id/versions/:versionId/publish", securedHandler.Publish)
	return router
}
