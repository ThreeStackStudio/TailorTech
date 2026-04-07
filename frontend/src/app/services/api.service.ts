import { Injectable } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable } from 'rxjs';
import { Analysis, AnalyzeResponse } from '../models/analysis.model';

@Injectable({
  providedIn: 'root'
})
export class ApiService {
  private baseUrl = 'http://localhost:8080/api';

  constructor(private http: HttpClient) {}

  analyzeWithText(resumeText: string, jobDescription: string): Observable<AnalyzeResponse> {
    return this.http.post<AnalyzeResponse>(`${this.baseUrl}/analyze`, {
      resume_text: resumeText,
      job_description: jobDescription
    });
  }

  analyzeWithFile(file: File, jobDescription: string): Observable<AnalyzeResponse> {
    const formData = new FormData();
    formData.append('resume_file', file);
    formData.append('job_description', jobDescription);
    return this.http.post<AnalyzeResponse>(`${this.baseUrl}/analyze`, formData);
  }

  listAnalyses(): Observable<Analysis[]> {
    return this.http.get<Analysis[]>(`${this.baseUrl}/analyses`);
  }

  getAnalysis(id: string): Observable<Analysis> {
    return this.http.get<Analysis>(`${this.baseUrl}/analyses/${id}`);
  }

  deleteAnalysis(id: string): Observable<void> {
    return this.http.delete<void>(`${this.baseUrl}/analyses/${id}`);
  }

  updateStatus(id: string, status: string): Observable<{ status: string }> {
    return this.http.patch<{ status: string }>(`${this.baseUrl}/analyses/${id}/status`, { status });
  }

  getCoverLetterPdfUrl(id: string): string {
    return `${this.baseUrl}/analyses/${id}/cover-letter/pdf`;
  }
}
