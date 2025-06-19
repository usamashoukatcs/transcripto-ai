package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/usama1031/transcripto-ai/controllers"
)

func TranscribeRoutes(incomingRoutes *gin.Engine) {
	incomingRoutes.POST("/transcript", controllers.TranscriptHandler())
	incomingRoutes.GET("/transcript/:transcript_id", controllers.GetTranscript())
	incomingRoutes.GET("/transcripts", controllers.GetTranscriptsByUser())
	incomingRoutes.DELETE("/transcript/:transcript_id", controllers.DeleteTranscript())
}
