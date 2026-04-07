package main

import (
	"log"
	"os"

	"github.com/amsan/tailortech/backend/internal/database"
	"github.com/amsan/tailortech/backend/internal/handlers"
	"github.com/amsan/tailortech/backend/internal/services"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	db, err := database.Init()
	if err != nil {
		log.Fatalf("failed to initialize database: %v", err)
	}
	defer db.Close()

	anthropicKey := os.Getenv("ANTHROPIC_API_KEY")
	if anthropicKey == "" {
		log.Fatal("ANTHROPIC_API_KEY environment variable is required")
	}

	llmService := services.NewLLMService(anthropicKey)
	pdfParser := services.NewPDFParser()
	pdfGenerator := services.NewPDFGenerator()
	analysisStore := database.NewAnalysisStore(db)

	h := handlers.New(llmService, pdfParser, pdfGenerator, analysisStore)

	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:4200"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
	}))

	api := r.Group("/api")
	{
		api.POST("/analyze", h.Analyze)
		api.GET("/analyses", h.ListAnalyses)
		api.GET("/analyses/:id", h.GetAnalysis)
		api.PATCH("/analyses/:id/status", h.UpdateStatus)
		api.DELETE("/analyses/:id", h.DeleteAnalysis)
		api.GET("/analyses/:id/cover-letter/pdf", h.DownloadCoverLetterPDF)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("TailorTech API running on :%s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
