package database

import (
	"database/sql"
	"encoding/json"
	"time"

	"github.com/amsan/tailortech/backend/internal/models"
	_ "github.com/mattn/go-sqlite3"
)

func Init() (*sql.DB, error) {
	db, err := sql.Open("sqlite3", "./tailortech.db?_journal_mode=WAL")
	if err != nil {
		return nil, err
	}

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS analyses (
			id TEXT PRIMARY KEY,
			resume_text TEXT NOT NULL,
			job_description TEXT NOT NULL,
			gap_analysis_json TEXT NOT NULL,
			cover_letter TEXT NOT NULL,
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
		)
	`)
	if err != nil {
		return nil, err
	}

	return db, nil
}

type AnalysisStore struct {
	db *sql.DB
}

func NewAnalysisStore(db *sql.DB) *AnalysisStore {
	return &AnalysisStore{db: db}
}

func (s *AnalysisStore) Save(a *models.Analysis) error {
	gapJSON, err := json.Marshal(a.GapAnalysis)
	if err != nil {
		return err
	}

	_, err = s.db.Exec(
		`INSERT INTO analyses (id, resume_text, job_description, gap_analysis_json, cover_letter, created_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		a.ID, a.ResumeText, a.JobDescription, string(gapJSON), a.CoverLetter, a.CreatedAt,
	)
	return err
}

func (s *AnalysisStore) GetByID(id string) (*models.Analysis, error) {
	row := s.db.QueryRow(
		`SELECT id, resume_text, job_description, gap_analysis_json, cover_letter, created_at
		 FROM analyses WHERE id = ?`, id,
	)

	var a models.Analysis
	var gapJSON string
	err := row.Scan(&a.ID, &a.ResumeText, &a.JobDescription, &gapJSON, &a.CoverLetter, &a.CreatedAt)
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal([]byte(gapJSON), &a.GapAnalysis); err != nil {
		return nil, err
	}

	return &a, nil
}

func (s *AnalysisStore) List() ([]models.Analysis, error) {
	rows, err := s.db.Query(
		`SELECT id, resume_text, job_description, gap_analysis_json, cover_letter, created_at
		 FROM analyses ORDER BY created_at DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var analyses []models.Analysis
	for rows.Next() {
		var a models.Analysis
		var gapJSON string
		if err := rows.Scan(&a.ID, &a.ResumeText, &a.JobDescription, &gapJSON, &a.CoverLetter, &a.CreatedAt); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(gapJSON), &a.GapAnalysis); err != nil {
			return nil, err
		}
		analyses = append(analyses, a)
	}

	return analyses, nil
}

func (s *AnalysisStore) Delete(id string) error {
	_, err := s.db.Exec(`DELETE FROM analyses WHERE id = ?`, id)
	return err
}

// Unused but included for completeness — will be useful if you add filtering.
func (s *AnalysisStore) ListSince(since time.Time) ([]models.Analysis, error) {
	rows, err := s.db.Query(
		`SELECT id, resume_text, job_description, gap_analysis_json, cover_letter, created_at
		 FROM analyses WHERE created_at >= ? ORDER BY created_at DESC`, since,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var analyses []models.Analysis
	for rows.Next() {
		var a models.Analysis
		var gapJSON string
		if err := rows.Scan(&a.ID, &a.ResumeText, &a.JobDescription, &gapJSON, &a.CoverLetter, &a.CreatedAt); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(gapJSON), &a.GapAnalysis); err != nil {
			return nil, err
		}
		analyses = append(analyses, a)
	}
	return analyses, nil
}
