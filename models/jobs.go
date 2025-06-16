package models

type TranscriptRequest struct {
	AudioURL      string `json:"audio_url"`
	Summarization bool   `json:"summarization"`
	SummaryModel  string `json:"summary_model"`
	SummaryType   string `json:"summary_type,omitempty"`
}

type TranscriptResponse struct {
	ID      string `json:"id"`
	Status  string `json:"status"`
	Text    string `json:"text"`
	Summary string `json:"summary"`
	Error   string `json:"error"`
}

type TranscriptionResult struct {
	ID      string
	Text    string
	Summary string
	Error   error
}

type TranscriptionJobResult struct {
	FilePath string
	Result   TranscriptionResult
}
