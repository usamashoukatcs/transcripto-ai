package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/usama1031/transcripto-ai/controllers"
)

func TranscribeRoutes(incomingRoutes *gin.Engine) {
	incomingRoutes.GET("/transcribe", controllers.TranscribeHandler())
	incomingRoutes.POST("/transcribe", controllers.TranscribeHandler())
}
