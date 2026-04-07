package database

import (
	"database/sql"
	"encoding/json"
	"strings"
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

	// Migrate: add new columns for existing databases, ignore if they already exist.
	for _, col := range []string{
		`ALTER TABLE analyses ADD COLUMN company TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE analyses ADD COLUMN job_title TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE analyses ADD COLUMN status TEXT NOT NULL DEFAULT 'saved'`,
	} {
		if _, err := db.Exec(col); err != nil && !isDuplicateColumnError(err) {
			return nil, err
		}
	}

	return db, nil
}

func isDuplicateColumnError(err error) bool {
	return strings.Contains(err.Error(), "duplicate column name")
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
		`INSERT INTO analyses (id, resume_text, job_description, gap_analysis_json, cover_letter, company, job_title, status, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		a.ID, a.ResumeText, a.JobDescription, string(gapJSON), a.CoverLetter,
		a.Company, a.JobTitle, a.Status, a.CreatedAt,
	)
	return err
}

func (s *AnalysisStore) GetByID(id string) (*models.Analysis, error) {
	row := s.db.QueryRow(
		`SELECT id, resume_text, job_description, gap_analysis_json, cover_letter, company, job_title, status, created_at
		 FROM analyses WHERE id = ?`, id,
	)

	var a models.Analysis
	var gapJSON string
	err := row.Scan(&a.ID, &a.ResumeText, &a.JobDescription, &gapJSON, &a.CoverLetter,
		&a.Company, &a.JobTitle, &a.Status, &a.CreatedAt)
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
		`SELECT id, resume_text, job_description, gap_analysis_json, cover_letter, company, job_title, status, created_at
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
		if err := rows.Scan(&a.ID, &a.ResumeText, &a.JobDescription, &gapJSON, &a.CoverLetter,
			&a.Company, &a.JobTitle, &a.Status, &a.CreatedAt); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(gapJSON), &a.GapAnalysis); err != nil {
			return nil, err
		}
		analyses = append(analyses, a)
	}

	return analyses, nil
}

func (s *AnalysisStore) UpdateStatus(id, status string) error {
	_, err := s.db.Exec(`UPDATE analyses SET status = ? WHERE id = ?`, status, id)
	return err
}

func (s *AnalysisStore) Delete(id string) error {
	_, err := s.db.Exec(`DELETE FROM analyses WHERE id = ?`, id)
	return err
}

func (s *AnalysisStore) ListSince(since time.Time) ([]models.Analysis, error) {
	rows, err := s.db.Query(
		`SELECT id, resume_text, job_description, gap_analysis_json, cover_letter, company, job_title, status, created_at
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
		if err := rows.Scan(&a.ID, &a.ResumeText, &a.JobDescription, &gapJSON, &a.CoverLetter,
			&a.Company, &a.JobTitle, &a.Status, &a.CreatedAt); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(gapJSON), &a.GapAnalysis); err != nil {
			return nil, err
		}
		analyses = append(analyses, a)
	}
	return analyses, nil
}
