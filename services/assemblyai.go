package services

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"time"

	"github.com/usama1031/transcripto-ai/models"
)

const (
	assemblyUploadURL     = "https://api.assemblyai.com/v2/upload"
	assemblyTranscriptURL = "https://api.assemblyai.com/v2/transcript"
	assemblyAPIKeyEnv     = "ASSEMBLY_AI_API_KEY"
)

func TranscribeFileWithContext(ctx context.Context, filePath string) (string, string, string, error) {

	apiKey, err := getAPIKey()
	if err != nil {
		return "", "", "", err
	}

	uploadURL, err := uploadFile(ctx, filePath, apiKey)

	if err != nil {
		return "", "", "", fmt.Errorf("upload error: %w", err)
	}

	transcriptID, err := startTranscription(ctx, models.TranscriptRequest{
		AudioURL:      uploadURL,
		Summarization: true,
		SummaryModel:  "informative",
		SummaryType:   "bullets",
	}, apiKey)

	if err != nil {
		return "", "", "", fmt.Errorf("start transcription error: %w", err)
	}

	transcriptText, summaryText, err := pollTranscriptionResult(ctx, transcriptID, apiKey)

	if err != nil {
		return "", "", "", fmt.Errorf("polling transcription error: %w", err)
	}

	return transcriptText, summaryText, transcriptID, nil

}

func TranscribeFilesConcurrently(ctx context.Context, files []string) <-chan models.TranscriptionJobResult {
	results := make(chan models.TranscriptionJobResult)

	go func() {
		defer close(results)
		for _, file := range files {
			select {
			case <-ctx.Done():
				return
			default:
				go func(f string) {
					text, summary, id, err := TranscribeFileWithContext(ctx, f)
					results <- models.TranscriptionJobResult{
						FilePath: f,
						Result:   models.TranscriptionResult{ID: id, Text: text, Summary: summary, Error: err},
					}
				}(file)
			}
		}
	}()

	return results
}

func getAPIKey() (string, error) {
	apiKey := os.Getenv(assemblyAPIKeyEnv)
	if apiKey == "" {
		return "", errors.New("AssemblyAI API key not set in environment variable " + assemblyAPIKeyEnv)
	}
	return apiKey, nil
}

func uploadFile(ctx context.Context, filePath, apiKey string) (string, error) {
	file, err := os.Open(filePath) // #nosec G304 -- filePath is checked by safeUploadPath and stays inside UPLOAD_DIR
	if err != nil {
		return "", err
	}

	defer file.Close()

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	part, err := writer.CreateFormFile("file", file.Name())

	if err != nil {
		return "", err
	}

	if _, err := io.Copy(part, file); err != nil {
		return "", err
	}

	if err := writer.Close(); err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", assemblyUploadURL, body)

	if err != nil {
		return "", err
	}

	req.Header.Set("Authorization", apiKey)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return "", fmt.Errorf("upload failed with status %d", resp.StatusCode)
	}

	var result struct {
		UploadURL string `json:"upload_url"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}

	if result.UploadURL == "" {
		return "", errors.New("no upload_url returned from AssemblyAI")
	}

	log.Printf("Upload URL: %s\n", result.UploadURL)

	return result.UploadURL, nil

}

func startTranscription(ctx context.Context, reqData models.TranscriptRequest, apiKey string) (string, error) {

	jsonPayload, err := json.Marshal(reqData)
	if err != nil {
		return "", err
	}

	log.Printf("Sending to AssemblyAI: %s\n", string(jsonPayload))

	req, err := http.NewRequestWithContext(ctx, "POST", assemblyTranscriptURL, bytes.NewBuffer(jsonPayload))
	if err != nil {
		return "", err
	}

	req.Header.Set("Authorization", apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)

	if err != nil {
		return "", err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return "", fmt.Errorf("transcription request failed with status %d", resp.StatusCode)
	}

	var transRes models.TranscriptResponse

	if err := json.NewDecoder(resp.Body).Decode(&transRes); err != nil {
		return "", err
	}

	if transRes.ID == "" {
		return "", errors.New("no transcription job ID returned")
	}

	return transRes.ID, nil

}

func pollTranscriptionResult(ctx context.Context, transcriptID, apiKey string) (string, string, error) {

	url := fmt.Sprintf("%s/%s", assemblyTranscriptURL, transcriptID)

	for {
		select {
		case <-ctx.Done():
			return "", "", ctx.Err()
		default:
			req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
			if err != nil {
				return "", "", err
			}

			req.Header.Set("Authorization", apiKey)
			req.Header.Set("Content-Type", apiKey)

			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				return "", "", err
			}

			if resp.StatusCode != http.StatusOK {
				_ = resp.Body.Close()
				return "", "", fmt.Errorf("status check failed with status %d", resp.StatusCode)
			}

			var result models.TranscriptResponse

			if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
				_ = resp.Body.Close()
				return "", "", err
			}

			_ = resp.Body.Close()

			switch result.Status {
			case "completed":
				return result.Text, result.Summary, nil
			case "error":
				return "", "", errors.New("transcription failed: " + result.Error)
			case "queued", "processing":
				log.Println("Transcription in progress...")
				time.Sleep(4 * time.Second)
			default:
				return "", "", errors.New("unexpected transcription status: " + result.Status)

			}
		}
	}
}

func GetTranscriptById(ctx context.Context, transcriptID string) (string, string, error) {

	apiKey, err := getAPIKey()
	if err != nil {
		return "", "", err
	}

	endPoint := fmt.Sprintf("%s/%s", assemblyTranscriptURL, transcriptID)

	req, err := http.NewRequestWithContext(ctx, "GET", endPoint, nil)

	if err != nil {
		return "", "", err
	}

	req.Header.Set("Authorization", apiKey)

	resp, err := http.DefaultClient.Do(req)

	if err != nil {
		return "", "", err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", "", err
	}

	var transcript models.TranscriptResponse

	if err := json.NewDecoder(resp.Body).Decode(&transcript); err != nil {
		return "", "", err
	}

	return transcript.Text, transcript.Summary, err
}

func DeleteTranscript(ctx context.Context, transcriptID string) (string, error) {

	apiKey, err := getAPIKey()

	if err != nil {
		return "", err
	}

	endPoint := fmt.Sprintf("%s/%s", assemblyTranscriptURL, transcriptID)

	req, err := http.NewRequestWithContext(ctx, "DELETE", endPoint, nil)

	if err != nil {
		return "", err
	}

	req.Header.Set("Authorization", apiKey)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", err
	}

	return "Successfully delete the transcript", err

}
