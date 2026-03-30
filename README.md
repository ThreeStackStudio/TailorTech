# TailorTech

Resume analyzer and cover letter generator powered by Claude AI.

Upload your resume and a job description to get:
- **Gap Analysis** — Match score, missing keywords, and bullet-point rewrite suggestions
- **Cover Letter** — A humanized, ready-to-use cover letter grounded entirely in your resume
- **PDF Export** — Download the generated cover letter as a formatted PDF

## Architecture

| Layer    | Tech                  |
|----------|-----------------------|
| Frontend | Angular 19, SCSS      |
| Backend  | Go, Gin, SQLite       |
| AI       | Claude API (Anthropic)|
| PDF      | gofpdf (generation), ledongthuc/pdf (parsing) |

## Quick Start

### Prerequisites
- Go 1.21+
- Node.js 18+
- An [Anthropic API key](https://console.anthropic.com/)

### Backend
```bash
cd backend
export ANTHROPIC_API_KEY=your-key-here
go run ./cmd/server
```
API runs on http://localhost:8080

### Frontend
```bash
cd frontend
npm install
npx ng serve
```
App runs on http://localhost:4200

### Docker
```bash
cp .env.example .env
# Edit .env with your API key
docker compose up --build
```
App at http://localhost:4200, API at http://localhost:8080

## API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| POST | `/api/analyze` | Analyze resume against job description |
| GET | `/api/analyses` | List all past analyses |
| GET | `/api/analyses/:id` | Get a specific analysis |
| DELETE | `/api/analyses/:id` | Delete an analysis |
| GET | `/api/analyses/:id/cover-letter/pdf` | Download cover letter as PDF |

### POST /api/analyze

**JSON body:**
```json
{
  "resume_text": "Your resume content...",
  "job_description": "The target job description..."
}
```

**Or multipart form:**
- `resume_file` — PDF file upload
- `job_description` — text field
