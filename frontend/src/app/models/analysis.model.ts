export interface GapAnalysis {
  match_score: number;
  missing_keywords: string[];
  bullet_suggestions: string[];
}

export interface AnalyzeResponse {
  id: string;
  gap_analysis: GapAnalysis;
  cover_letter: string;
  created_at: string;
}

export interface Analysis {
  id: string;
  resume_text: string;
  job_description: string;
  gap_analysis: GapAnalysis;
  cover_letter: string;
  created_at: string;
}
