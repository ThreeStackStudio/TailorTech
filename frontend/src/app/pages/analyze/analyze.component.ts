import { Component } from '@angular/core';
import { CommonModule } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { Router } from '@angular/router';
import { ApiService } from '../../services/api.service';

@Component({
  selector: 'app-analyze',
  standalone: true,
  imports: [CommonModule, FormsModule],
  templateUrl: './analyze.component.html',
  styleUrl: './analyze.component.scss'
})
export class AnalyzeComponent {
  resumeText = '';
  jobDescription = '';
  selectedFile: File | null = null;
  useFileUpload = false;
  loading = false;
  error = '';

  constructor(
    private api: ApiService,
    private router: Router
  ) {}

  onFileSelected(event: Event) {
    const input = event.target as HTMLInputElement;
    if (input.files && input.files.length > 0) {
      this.selectedFile = input.files[0];
    }
  }

  toggleInputMode() {
    this.useFileUpload = !this.useFileUpload;
    this.selectedFile = null;
    this.resumeText = '';
  }

  submit() {
    this.error = '';
    this.loading = true;

    const request$ = this.useFileUpload && this.selectedFile
      ? this.api.analyzeWithFile(this.selectedFile, this.jobDescription)
      : this.api.analyzeWithText(this.resumeText, this.jobDescription);

    request$.subscribe({
      next: (response) => {
        this.loading = false;
        this.router.navigate(['/result', response.id]);
      },
      error: (err) => {
        this.loading = false;
        this.error = err.error?.error || 'Something went wrong. Please try again.';
      }
    });
  }

  get isValid(): boolean {
    const hasResume = this.useFileUpload ? !!this.selectedFile : this.resumeText.trim().length > 0;
    return hasResume && this.jobDescription.trim().length > 0;
  }
}
