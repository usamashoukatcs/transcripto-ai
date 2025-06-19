package controllers

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/usama1031/transcripto-ai/config"
	"github.com/usama1031/transcripto-ai/models"
	"github.com/usama1031/transcripto-ai/services"
)

func TranscriptHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req models.TranscriptRequest

		if err := c.BindJSON(&req); err != nil || req.AudioURL == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Missing or invalid audio_url"})
			return
		}

		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Minute)
		defer cancel()

		transcribedText, summary, transcriptID, err := services.TranscribeFileWithContext(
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

		emailValue, exists := c.Get("Email")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		email, ok := emailValue.(string)
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid email format in context"})
			return
		}

		user, err := models.FindUserByEmail(email)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "User not found"})
			return
		}

		transcription := models.Transcriptions{
			TranscriptID: transcriptID,
			Text:         transcribedText,
			Summary:      summary,
			UserID:       user.ID,
		}

		user.Transcripts = append(user.Transcripts, transcription)

		fmt.Println("UserID", transcription.UserID)

		if err := config.GetDB().Create(&transcription).Error; err != nil {
			fmt.Println("DB Error:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save transcription to database"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"message": "Transcription completed successfully",
			"id":      transcriptID,
			"userId":  user.ID,
			"text":    transcribedText,
			"summary": summary,
		})

	}
}

func GetTranscriptsByUser() gin.HandlerFunc {
	return func(c *gin.Context) {

		emailValue, exists := c.Get("Email")

		if !exists {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Unauthorized"})
			return
		}

		email, ok := emailValue.(string)

		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Invalid email format in context"})
			return
		}

		user, err := models.FindUserByEmail(email)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "User not found"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"transcripts": user.Transcripts})

	}
}

func GetTranscript() gin.HandlerFunc {
	return func(c *gin.Context) {

		transID := c.Param("transcript_id")

		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Minute)
		defer cancel()

		transcript, summary, err := services.GetTranscriptById(ctx, transID)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get the transcription", "details": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"transcript": transcript,
			"summary":    summary,
		})

	}
}

func DeleteTranscript() gin.HandlerFunc {
	return func(c *gin.Context) {

		transID := c.Param("transcript_id")

		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Minute)
		defer cancel()

		_, err := services.DeleteTranscript(ctx, transID)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete the transcript", "details": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"success": "Successfully delete the transcript!"})
	}
}
