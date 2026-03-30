package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/amsan/tailortech/backend/internal/models"
)

type LLMService struct {
	apiKey string
	model  string
}

func NewLLMService(apiKey string) *LLMService {
	return &LLMService{
		apiKey: apiKey,
		model:  "claude-sonnet-4-6",
	}
}

type claudeRequest struct {
	Model     string          `json:"model"`
	MaxTokens int             `json:"max_tokens"`
	Messages  []claudeMessage `json:"messages"`
}

type claudeMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type claudeResponse struct {
	Content []struct {
		Text string `json:"text"`
	} `json:"content"`
}

type llmOutput struct {
	GapAnalysis models.GapAnalysis `json:"gap_analysis"`
	CoverLetter string             `json:"cover_letter"`
}

func (s *LLMService) Analyze(resumeText, jobDescription string) (*models.GapAnalysis, string, error) {
	prompt := buildPrompt(resumeText, jobDescription)

	reqBody := claudeRequest{
		Model:     s.model,
		MaxTokens: 4096,
		Messages: []claudeMessage{
			{Role: "user", Content: prompt},
		},
	}

	body, err := json.Marshal(reqBody)
	if err != nil {
		return nil, "", fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequest("POST", "https://api.anthropic.com/v1/messages", bytes.NewReader(body))
	if err != nil {
		return nil, "", fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", s.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, "", fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "", fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("claude API error (status %d): %s", resp.StatusCode, string(respBody))
	}

	var claudeResp claudeResponse
	if err := json.Unmarshal(respBody, &claudeResp); err != nil {
		return nil, "", fmt.Errorf("unmarshal response: %w", err)
	}

	if len(claudeResp.Content) == 0 {
		return nil, "", fmt.Errorf("empty response from Claude")
	}

	rawText := claudeResp.Content[0].Text

	var output llmOutput
	if err := json.Unmarshal([]byte(rawText), &output); err != nil {
		// Try to extract JSON from markdown code fences
		cleaned := extractJSON(rawText)
		if err2 := json.Unmarshal([]byte(cleaned), &output); err2 != nil {
			return nil, "", fmt.Errorf("parse LLM output: %w (raw: %s)", err2, rawText[:min(len(rawText), 500)])
		}
	}

	return &output.GapAnalysis, output.CoverLetter, nil
}

func extractJSON(s string) string {
	// Strip ```json ... ``` wrappers if present
	start := 0
	if idx := indexOf(s, "```json"); idx >= 0 {
		start = idx + 7
	} else if idx := indexOf(s, "```"); idx >= 0 {
		start = idx + 3
	}

	end := len(s)
	if idx := lastIndexOf(s, "```"); idx > start {
		end = idx
	}

	return s[start:end]
}

func indexOf(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

func lastIndexOf(s, substr string) int {
	for i := len(s) - len(substr); i >= 0; i-- {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

func buildPrompt(resumeText, jobDescription string) string {
	return fmt.Sprintf(`You are an elite career coach and technical recruiter. Analyze the candidate's resume against the job description and produce a JSON response with exactly this structure (no markdown, no code fences, just raw JSON):

{
  "gap_analysis": {
    "match_score": <number 0-100>,
    "missing_keywords": ["keyword1", "keyword2", "keyword3"],
    "bullet_suggestions": ["suggestion1", "suggestion2", "suggestion3"]
  },
  "cover_letter": "<full cover letter text>"
}

Rules for gap_analysis:
- match_score: How well the resume matches the job (0-100)
- missing_keywords: 3 critical keywords missing from the resume that the candidate likely has experience with based on context clues. Do NOT suggest adding fake experience.
- bullet_suggestions: 3 specific suggestions on how to reword existing resume bullets to better match the job description

Rules for cover_letter:
- 3-4 paragraphs
- Tone: Confident, professional, conversational, human. NO phrases like "I am writing to express my profound interest," "delve into," "testament to," or "esteemed company."
- Hook: Open with a direct, energetic statement about why their background fits this role
- Body: Connect 1-2 specific achievements from the resume to a core requirement in the job description. Use numbers from the resume.
- Close: Brief professional call to action
- Ground every claim in the provided resume. Do NOT invent skills, years of experience, or passions.

CANDIDATE RESUME:
%s

TARGET JOB DESCRIPTION:
%s`, resumeText, jobDescription)
}
