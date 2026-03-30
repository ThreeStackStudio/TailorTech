package services

import (
	"bytes"

	"github.com/jung-kurt/gofpdf"
)

type PDFGenerator struct{}

func NewPDFGenerator() *PDFGenerator {
	return &PDFGenerator{}
}

func (g *PDFGenerator) GenerateCoverLetter(coverLetter string) ([]byte, error) {
	doc := gofpdf.New("P", "mm", "A4", "")
	doc.SetMargins(25, 25, 25)
	doc.AddPage()

	// Title
	doc.SetFont("Helvetica", "B", 18)
	doc.CellFormat(0, 12, "Cover Letter", "", 1, "C", false, 0, "")
	doc.Ln(10)

	// Body
	doc.SetFont("Helvetica", "", 11)
	doc.SetCellMargin(0)
	doc.MultiCell(0, 6, coverLetter, "", "L", false)

	var buf bytes.Buffer
	if err := doc.Output(&buf); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}
