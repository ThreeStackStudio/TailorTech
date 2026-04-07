package models

import "time"

// AnalyzeRequest is the input for the /api/analyze endpoint.
type AnalyzeRequest struct {
	ResumeText     string `json:"resume_text" binding:"required_without=ResumeFile"`
	ResumeFile     []byte `json:"-"` // populated from multipart upload
	JobDescription string `json:"job_description" binding:"required"`
}

// DimensionScore is a scored dimension with an explanatory note.
type DimensionScore struct {
	Score int    `json:"score"` // 0–10
	Notes string `json:"notes"`
}

// Dimensions holds the three scored evaluation axes.
type Dimensions struct {
	TechnicalFit    DimensionScore `json:"technical_fit"`
	RoleQuality     DimensionScore `json:"role_quality"`
	ATSOptimization DimensionScore `json:"ats_optimization"`
}

// GapAnalysis is the structured resume feedback.
type GapAnalysis struct {
	MatchScore        int        `json:"match_score"`        // composite 0–100
	Grade             string     `json:"grade"`              // A/B/C/D/F
	Dimensions        Dimensions `json:"dimensions"`
	MissingKeywords   []string   `json:"missing_keywords"`
	BulletSuggestions []string   `json:"bullet_suggestions"`
	ATSFlags          []string   `json:"ats_flags"`
}

// AnalyzeResponse is the full response from /api/analyze.
type AnalyzeResponse struct {
	ID          string      `json:"id"`
	Company     string      `json:"company"`
	JobTitle    string      `json:"job_title"`
	GapAnalysis GapAnalysis `json:"gap_analysis"`
	CoverLetter string      `json:"cover_letter"`
	Status      string      `json:"status"`
	CreatedAt   time.Time   `json:"created_at"`
}

// Analysis is the persisted record stored in the database.
type Analysis struct {
	ID             string      `json:"id"`
	ResumeText     string      `json:"resume_text"`
	JobDescription string      `json:"job_description"`
	Company        string      `json:"company"`
	JobTitle       string      `json:"job_title"`
	GapAnalysis    GapAnalysis `json:"gap_analysis"`
	CoverLetter    string      `json:"cover_letter"`
	Status         string      `json:"status"`
	CreatedAt      time.Time   `json:"created_at"`
}

// UpdateStatusRequest is the body for PATCH /api/analyses/:id/status.
type UpdateStatusRequest struct {
	Status string `json:"status" binding:"required"`
}
