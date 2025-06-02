package services

import (
	"errors"
	"os"
)

type Result struct {
	TranscriptPath string
	SummaryPath    string
}

func ProcessFile(filePath, userEmail string) (*Result, error) {

	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return nil, errors.New("file does not exist")
	}

	transcript, err := TranscribeFile(filePath)

	if err != nil {
		return nil, err
	}

	summary, err := SummarizeText(transcript)
	if err != nil {
		return nil, err
	}

	transcriptPath := "transcript.txt"
	summaryPath := "summary.txt"

	if err := os.WriteFile(transcriptPath, []byte(transcript), 0644); err != nil {
		return nil, err
	}

	if err := os.WriteFile(summaryPath, []byte(summary), 0644); err != nil {
		return nil, err
	}

	return &Result{
		TranscriptPath: transcriptPath,
		SummaryPath:    summaryPath,
	}, err

}
