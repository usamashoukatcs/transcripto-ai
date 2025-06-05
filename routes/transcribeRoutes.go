package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/usama1031/transcripto-ai/controllers"
)

func transcribeRoutes(incomingRoutes *gin.Engine) {
	incomingRoutes.GET("/transcribe", controllers.TranscribeHandler())
}
