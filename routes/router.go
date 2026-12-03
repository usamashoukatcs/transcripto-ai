package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/usama1031/transcripto-ai/middleware"
)

func NewRouter() *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger(), gin.Recovery())

	UserRoutes(router)

	router.Use(middleware.Authentication())

	TranscribeRoutes(router)
	TTSRoutes(router)

	return router
}
