package models

import "time"

// AnalyzeRequest is the input for the /api/analyze endpoint.
type AnalyzeRequest struct {
	ResumeText     string `json:"resume_text" binding:"required_without=ResumeFile"`
	ResumeFile     []byte `json:"-"` // populated from multipart upload
	JobDescription string `json:"job_description" binding:"required"`
}

// GapAnalysis is the structured resume feedback (Task 1).
type GapAnalysis struct {
	MatchScore       int              `json:"match_score"`
	MissingKeywords  []string         `json:"missing_keywords"`
	BulletSuggestions []string         `json:"bullet_suggestions"`
}

// AnalyzeResponse is the full response from /api/analyze.
type AnalyzeResponse struct {
	ID             string      `json:"id"`
	GapAnalysis    GapAnalysis `json:"gap_analysis"`
	CoverLetter    string      `json:"cover_letter"`
	CreatedAt      time.Time   `json:"created_at"`
}

// Analysis is the persisted record stored in the database.
type Analysis struct {
	ID             string      `json:"id"`
	ResumeText     string      `json:"resume_text"`
	JobDescription string      `json:"job_description"`
	GapAnalysis    GapAnalysis `json:"gap_analysis"`
	CoverLetter    string      `json:"cover_letter"`
	CreatedAt      time.Time   `json:"created_at"`
}
