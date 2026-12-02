package controllers

import (
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/usama1031/transcripto-ai/services"
)

type TTSRequest struct {
	Text         string `json:"text"`
	LanguageCode string `json:"language_code"`
	Gender       string `json:"gender"`
}

func TextToSpeechHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var request TTSRequest

		if err := c.BindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
			return
		}

		if strings.TrimSpace(request.Text) == "" || len(request.Text) > 5000 || request.LanguageCode == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "text (max 5000 bytes) and language_code are required"})
			return
		}

		outputPath, err := services.ProcessTTS(request.Text, request.LanguageCode, request.Gender)

		if err != nil {
			log.Println("text to speech failed:", err)
			c.JSON(http.StatusBadGateway, gin.H{"error": "Text to speech failed"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "Text to speech completed successfully", "audio_file": outputPath})
	}

}
