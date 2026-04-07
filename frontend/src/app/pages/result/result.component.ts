import { Component, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { ApiService } from '../../services/api.service';
import { Analysis, ApplicationStatus } from '../../models/analysis.model';

@Component({
  selector: 'app-result',
  standalone: true,
  imports: [CommonModule, RouterLink, FormsModule],
  templateUrl: './result.component.html',
  styleUrl: './result.component.scss'
})
export class ResultComponent implements OnInit {
  analysis: Analysis | null = null;
  loading = true;
  error = '';
  statusUpdating = false;

  readonly statusOptions: { value: ApplicationStatus; label: string }[] = [
    { value: 'saved',        label: 'Saved' },
    { value: 'applied',      label: 'Applied' },
    { value: 'interviewing', label: 'Interviewing' },
    { value: 'offer',        label: 'Offer' },
    { value: 'rejected',     label: 'Rejected' },
  ];

  constructor(
    private route: ActivatedRoute,
    private api: ApiService
  ) {}

  ngOnInit() {
    const id = this.route.snapshot.paramMap.get('id');
    if (!id) {
      this.error = 'No analysis ID provided';
      this.loading = false;
      return;
    }

    this.api.getAnalysis(id).subscribe({
      next: (analysis) => {
        this.analysis = analysis;
        this.loading = false;
      },
      error: () => {
        this.error = 'Failed to load analysis';
        this.loading = false;
      }
    });
  }

  onStatusChange(status: string) {
    if (!this.analysis) return;
    this.statusUpdating = true;
    this.api.updateStatus(this.analysis.id, status).subscribe({
      next: () => {
        this.statusUpdating = false;
      },
      error: () => {
        this.statusUpdating = false;
      }
    });
  }

  downloadPdf() {
    if (this.analysis) {
      window.open(this.api.getCoverLetterPdfUrl(this.analysis.id), '_blank');
    }
  }

  gradeClass(grade: string): string {
    switch (grade) {
      case 'A': return 'grade-a';
      case 'B': return 'grade-b';
      case 'C': return 'grade-c';
      case 'D': return 'grade-d';
      default:  return 'grade-f';
    }
  }

  dimensionBarWidth(score: number): string {
    return `${score * 10}%`;
  }

  dimensionBarClass(score: number): string {
    if (score >= 8) return 'bar-high';
    if (score >= 5) return 'bar-mid';
    return 'bar-low';
  }

  getScoreClass(score: number): string {
    if (score >= 75) return 'score-high';
    if (score >= 50) return 'score-mid';
    return 'score-low';
  }
}
