package routes

import (
	"github.com/Pana77/euprava/backend/internal/handlers"
	"github.com/gin-gonic/gin"
)

func New(db handlers.Pinger) *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())
	router.GET("/health/live", handlers.Live)
	router.GET("/health/ready", handlers.Ready(db))
	return router
}
