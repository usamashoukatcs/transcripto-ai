package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/usama1031/transcripto-ai/controllers"
)

func TTSRoutes(incomingRoutes *gin.Engine) {
	incomingRoutes.POST("/text-to-speech", controllers.TextToSpeechHandler())
}
