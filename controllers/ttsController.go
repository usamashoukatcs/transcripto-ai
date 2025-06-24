package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/usama1031/transcripto-ai/services"
)

type TTSRequest struct {
	Text string `json:"text"`
}

func TextToSpeechHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var request TTSRequest

		if err := c.BindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Text is required"})
			return
		}

		outputPath, err := services.ProcessTTS(request.Text)

		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Text to speech failed" + err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Text to speech completed successfully", "audio_file": outputPath})
	}

}
