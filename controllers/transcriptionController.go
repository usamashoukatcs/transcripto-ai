package controllers

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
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

		audioPath, err := safeUploadPath(req.AudioURL)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "audio_url must be a file inside the upload directory"})
			return
		}

		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Minute)
		defer cancel()

		transcribedText, summary, transcriptID, err := services.TranscribeFileWithContext(
			ctx,
			audioPath,
		)

		if err != nil {
			log.Println("transcription failed:", err)
			c.JSON(http.StatusBadGateway, gin.H{"error": "Transcription failed"})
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

		if err := config.GetDB().Create(&transcription).Error; err != nil {
			log.Println("DB error:", err)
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

		if _, ok := ownedTranscript(c, transID); !ok {
			return
		}

		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Minute)
		defer cancel()

		transcript, summary, err := services.GetTranscriptById(ctx, transID)

		if err != nil {
			log.Println("get transcript failed:", err)
			c.JSON(http.StatusBadGateway, gin.H{"error": "Failed to get the transcription"})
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

		owned, ok := ownedTranscript(c, transID)
		if !ok {
			return
		}

		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Minute)
		defer cancel()

		_, err := services.DeleteTranscript(ctx, transID)

		if err != nil {
			log.Println("delete transcript failed:", err)
			c.JSON(http.StatusBadGateway, gin.H{"error": "Failed to delete the transcript"})
			return
		}

		config.GetDB().Delete(&owned)

		c.JSON(http.StatusOK, gin.H{"success": "Successfully delete the transcript!"})
	}
}

func ownedTranscript(c *gin.Context, transcriptID string) (models.Transcriptions, bool) {
	var t models.Transcriptions

	user, err := models.FindUserByEmail(c.GetString("Email"))
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return t, false
	}

	result := config.GetDB().Where("transcript_id = ? AND user_id = ?", transcriptID, user.ID).First(&t)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Transcript not found"})
		return t, false
	}

	return t, true
}

func safeUploadPath(name string) (string, error) {
	dir := os.Getenv("UPLOAD_DIR")
	if dir == "" {
		dir = "uploads"
	}

	base, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}

	if filepath.IsAbs(name) {
		return "", errors.New("absolute paths are not allowed")
	}

	full := filepath.Join(base, name)
	rel, err := filepath.Rel(base, full)
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") {
		return "", errors.New("path outside upload directory")
	}

	return full, nil
}
