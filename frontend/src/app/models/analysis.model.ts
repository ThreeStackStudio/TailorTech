export interface DimensionScore {
  score: number; // 0–10
  notes: string;
}

export interface Dimensions {
  technical_fit: DimensionScore;
  role_quality: DimensionScore;
  ats_optimization: DimensionScore;
}

export interface GapAnalysis {
  match_score: number;
  grade: string;
  dimensions: Dimensions;
  missing_keywords: string[];
  bullet_suggestions: string[];
  ats_flags: string[];
}

export type ApplicationStatus = 'saved' | 'applied' | 'interviewing' | 'offer' | 'rejected';

export interface AnalyzeResponse {
  id: string;
  company: string;
  job_title: string;
  gap_analysis: GapAnalysis;
  cover_letter: string;
  status: ApplicationStatus;
  created_at: string;
}

export interface Analysis {
  id: string;
  resume_text: string;
  job_description: string;
  company: string;
  job_title: string;
  gap_analysis: GapAnalysis;
  cover_letter: string;
  status: ApplicationStatus;
  created_at: string;
}
