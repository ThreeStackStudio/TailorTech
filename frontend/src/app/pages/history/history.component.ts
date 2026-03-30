import { Component, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { RouterLink } from '@angular/router';
import { ApiService } from '../../services/api.service';
import { Analysis } from '../../models/analysis.model';

@Component({
  selector: 'app-history',
  standalone: true,
  imports: [CommonModule, RouterLink],
  templateUrl: './history.component.html',
  styleUrl: './history.component.scss'
})
export class HistoryComponent implements OnInit {
  analyses: Analysis[] = [];
  loading = true;

  constructor(private api: ApiService) {}

  ngOnInit() {
    this.loadAnalyses();
  }

  loadAnalyses() {
    this.loading = true;
    this.api.listAnalyses().subscribe({
      next: (data) => {
        this.analyses = data;
        this.loading = false;
      },
      error: () => {
        this.loading = false;
      }
    });
  }

  deleteAnalysis(id: string, event: Event) {
    event.stopPropagation();
    this.api.deleteAnalysis(id).subscribe({
      next: () => {
        this.analyses = this.analyses.filter(a => a.id !== id);
      }
    });
  }

  truncate(text: string, length: number): string {
    return text.length > length ? text.substring(0, length) + '...' : text;
  }
}
