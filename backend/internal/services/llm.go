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
	Company     string             `json:"company"`
	JobTitle    string             `json:"job_title"`
}

func (s *LLMService) Analyze(resumeText, jobDescription string) (*models.GapAnalysis, string, string, string, error) {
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
		return nil, "", "", "", fmt.Errorf("marshal request: %w", err)
	}

	req, err := http.NewRequest("POST", "https://api.anthropic.com/v1/messages", bytes.NewReader(body))
	if err != nil {
		return nil, "", "", "", fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", s.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, "", "", "", fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "", "", "", fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, "", "", "", fmt.Errorf("claude API error (status %d): %s", resp.StatusCode, string(respBody))
	}

	var claudeResp claudeResponse
	if err := json.Unmarshal(respBody, &claudeResp); err != nil {
		return nil, "", "", "", fmt.Errorf("unmarshal response: %w", err)
	}

	if len(claudeResp.Content) == 0 {
		return nil, "", "", "", fmt.Errorf("empty response from Claude")
	}

	rawText := claudeResp.Content[0].Text

	var output llmOutput
	if err := json.Unmarshal([]byte(rawText), &output); err != nil {
		cleaned := extractJSON(rawText)
		if err2 := json.Unmarshal([]byte(cleaned), &output); err2 != nil {
			return nil, "", "", "", fmt.Errorf("parse LLM output: %w (raw: %s)", err2, rawText[:min(len(rawText), 500)])
		}
	}

	return &output.GapAnalysis, output.CoverLetter, output.Company, output.JobTitle, nil
}

func extractJSON(s string) string {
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
	return fmt.Sprintf(`You are an elite career coach, ATS expert, and technical recruiter. Analyze the candidate's resume against the job description and produce a JSON response with EXACTLY this structure (raw JSON only — no markdown, no code fences):

{
  "company": "<company name extracted from job description, or 'Unknown' if not found>",
  "job_title": "<job title extracted from job description>",
  "gap_analysis": {
    "match_score": <weighted composite 0-100: (technical_fit*4 + role_quality*3 + ats_optimization*3) / 10>,
    "grade": "<A if >=85, B if >=70, C if >=55, D if >=40, F if <40>",
    "dimensions": {
      "technical_fit": {
        "score": <0-10>,
        "notes": "<1-2 sentences on stack match, seniority alignment, skills gaps>"
      },
      "role_quality": {
        "score": <0-10>,
        "notes": "<1-2 sentences on comp signals, company stage, growth trajectory>"
      },
      "ats_optimization": {
        "score": <0-10>,
        "notes": "<1-2 sentences on keyword density and formatting for ATS scanners>"
      }
    },
    "missing_keywords": ["keyword1", "keyword2", "keyword3"],
    "bullet_suggestions": ["suggestion1", "suggestion2", "suggestion3"],
    "ats_flags": ["flag1", "flag2"]
  },
  "cover_letter": "<full cover letter text>"
}

Rules for dimensions:
- technical_fit (weight 4): Score how well the candidate's tech stack, seniority, and skills match the JD requirements. Note specific gaps or strengths.
- role_quality (weight 3): Score the opportunity itself — infer comp range from title/company/stage, growth potential, and whether this role advances the candidate's career.
- ats_optimization (weight 3): Score how well the resume will pass ATS scanners for this specific JD — keyword density, presence of required section headers, bullet length, and formatting red flags.

Rules for missing_keywords:
- 3 high-value keywords from the JD that are absent from the resume but the candidate likely has experience with based on context clues.
- Do NOT suggest adding fake experience.

Rules for bullet_suggestions:
- 3 specific, concrete rewrites of existing resume bullets to better match the JD language.
- Preserve the candidate's actual achievements — only reword, never invent.

Rules for ats_flags:
- 2-4 specific ATS red flags found in the resume (e.g. "No dedicated Skills section", "Bullets exceed 2 lines on average", "Missing quantified achievements in last role", "Job title not verbatim-matched to JD"). If none, return [].

Rules for cover_letter:
- 3-4 paragraphs. Tone: confident, professional, conversational, human.
- No phrases like "I am writing to express my profound interest," "delve into," "testament to," or "esteemed company."
- Hook: direct, energetic statement about why their background fits this exact role.
- Body: connect 1-2 specific achievements from the resume to a core requirement in the JD. Use numbers from the resume.
- Close: brief professional call to action.
- Ground every claim in the provided resume. Do NOT invent skills, years, or passions.

CANDIDATE RESUME:
%s

TARGET JOB DESCRIPTION:
%s`, resumeText, jobDescription)
}
