package handlers

import (
	"database/sql"
	"io"
	"net/http"
	"time"

	"github.com/amsan/tailortech/backend/internal/database"
	"github.com/amsan/tailortech/backend/internal/models"
	"github.com/amsan/tailortech/backend/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Handler struct {
	llm          *services.LLMService
	pdfParser    *services.PDFParser
	pdfGenerator *services.PDFGenerator
	store        *database.AnalysisStore
}

func New(
	llm *services.LLMService,
	pdfParser *services.PDFParser,
	pdfGenerator *services.PDFGenerator,
	store *database.AnalysisStore,
) *Handler {
	return &Handler{
		llm:          llm,
		pdfParser:    pdfParser,
		pdfGenerator: pdfGenerator,
		store:        store,
	}
}

// Analyze handles resume analysis and cover letter generation.
// Accepts either JSON body with resume_text or multipart form with resume_file + job_description.
func (h *Handler) Analyze(c *gin.Context) {
	var resumeText, jobDescription string

	contentType := c.ContentType()
	if contentType == "application/json" {
		var req models.AnalyzeRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request: " + err.Error()})
			return
		}
		resumeText = req.ResumeText
		jobDescription = req.JobDescription
	} else {
		// Multipart form — resume can be PDF file or text field
		file, _, err := c.Request.FormFile("resume_file")
		if err == nil {
			defer file.Close()
			data, err := io.ReadAll(file)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "failed to read uploaded file"})
				return
			}
			extracted, err := h.pdfParser.ExtractText(data)
			if err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": "failed to parse PDF: " + err.Error()})
				return
			}
			resumeText = extracted
		} else {
			resumeText = c.PostForm("resume_text")
		}
		jobDescription = c.PostForm("job_description")
	}

	if resumeText == "" || jobDescription == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "resume_text (or resume_file) and job_description are required"})
		return
	}

	gapAnalysis, coverLetter, err := h.llm.Analyze(resumeText, jobDescription)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "analysis failed: " + err.Error()})
		return
	}

	analysis := &models.Analysis{
		ID:             uuid.New().String(),
		ResumeText:     resumeText,
		JobDescription: jobDescription,
		GapAnalysis:    *gapAnalysis,
		CoverLetter:    coverLetter,
		CreatedAt:      time.Now().UTC(),
	}

	if err := h.store.Save(analysis); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save analysis"})
		return
	}

	c.JSON(http.StatusOK, models.AnalyzeResponse{
		ID:          analysis.ID,
		GapAnalysis: analysis.GapAnalysis,
		CoverLetter: analysis.CoverLetter,
		CreatedAt:   analysis.CreatedAt,
	})
}

func (h *Handler) ListAnalyses(c *gin.Context) {
	analyses, err := h.store.List()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list analyses"})
		return
	}
	if analyses == nil {
		analyses = []models.Analysis{}
	}
	c.JSON(http.StatusOK, analyses)
}

func (h *Handler) GetAnalysis(c *gin.Context) {
	id := c.Param("id")
	analysis, err := h.store.GetByID(id)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "analysis not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get analysis"})
		return
	}
	c.JSON(http.StatusOK, analysis)
}

func (h *Handler) DeleteAnalysis(c *gin.Context) {
	id := c.Param("id")
	if err := h.store.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete analysis"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "deleted"})
}

func (h *Handler) DownloadCoverLetterPDF(c *gin.Context) {
	id := c.Param("id")
	analysis, err := h.store.GetByID(id)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "analysis not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get analysis"})
		return
	}

	pdfBytes, err := h.pdfGenerator.GenerateCoverLetter(analysis.CoverLetter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate PDF"})
		return
	}

	c.Header("Content-Type", "application/pdf")
	c.Header("Content-Disposition", "attachment; filename=cover_letter.pdf")
	c.Data(http.StatusOK, "application/pdf", pdfBytes)
}
