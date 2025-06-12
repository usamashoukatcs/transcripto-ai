package controllers

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/usama1031/transcripto-ai/services"
)

func TranscribeHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req services.TranscriptRequest

		if err := c.BindJSON(&req); err != nil || req.AudioURL == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Missing or invalid audio_url"})
			return
		}

		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Minute)
		defer cancel()

		transcribedText, summary, err := services.TranscribeFileWithContext(
			ctx,
			req.AudioURL,
			req.Summarization,
			req.SummaryModel,
			req.SummaryType,
		)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Transcription failed!", "details": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "Transcription completed successfully",
			"text":    transcribedText,
			"summary": summary,
		})

	}
}
