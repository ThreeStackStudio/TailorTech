import { Component, OnInit } from '@angular/core';
import { CommonModule } from '@angular/common';
import { RouterLink } from '@angular/router';
import { ApiService } from '../../services/api.service';
import { Analysis, ApplicationStatus } from '../../models/analysis.model';

interface KanbanColumn {
  status: ApplicationStatus;
  label: string;
  items: Analysis[];
}

@Component({
  selector: 'app-history',
  standalone: true,
  imports: [CommonModule, RouterLink],
  templateUrl: './history.component.html',
  styleUrl: './history.component.scss'
})
export class HistoryComponent implements OnInit {
  columns: KanbanColumn[] = [
    { status: 'saved',        label: 'Saved',        items: [] },
    { status: 'applied',      label: 'Applied',      items: [] },
    { status: 'interviewing', label: 'Interviewing', items: [] },
    { status: 'offer',        label: 'Offer',        items: [] },
    { status: 'rejected',     label: 'Rejected',     items: [] },
  ];
  loading = true;
  totalCount = 0;

  constructor(private api: ApiService) {}

  ngOnInit() {
    this.loadAnalyses();
  }

  loadAnalyses() {
    this.loading = true;
    this.api.listAnalyses().subscribe({
      next: (data) => {
        this.totalCount = data.length;
        for (const col of this.columns) col.items = [];
        for (const analysis of data) {
          const col = this.columns.find(c => c.status === analysis.status);
          if (col) col.items.push(analysis);
        }
        this.loading = false;
      },
      error: () => {
        this.loading = false;
      }
    });
  }

  moveStatus(analysis: Analysis, newStatus: ApplicationStatus, event: Event) {
    event.stopPropagation();
    const oldStatus = analysis.status;
    // Optimistic update
    const oldCol = this.columns.find(c => c.status === oldStatus);
    const newCol = this.columns.find(c => c.status === newStatus);
    if (!oldCol || !newCol) return;

    oldCol.items = oldCol.items.filter(a => a.id !== analysis.id);
    analysis.status = newStatus;
    newCol.items.unshift(analysis);

    this.api.updateStatus(analysis.id, newStatus).subscribe({
      error: () => {
        // Revert on failure
        newCol.items = newCol.items.filter(a => a.id !== analysis.id);
        analysis.status = oldStatus;
        oldCol.items.unshift(analysis);
      }
    });
  }

  deleteAnalysis(id: string, currentStatus: ApplicationStatus, event: Event) {
    event.stopPropagation();
    const col = this.columns.find(c => c.status === currentStatus);
    if (col) col.items = col.items.filter(a => a.id !== id);
    this.totalCount--;
    this.api.deleteAnalysis(id).subscribe();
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

  nextStatus(current: ApplicationStatus): ApplicationStatus | null {
    const order: ApplicationStatus[] = ['saved', 'applied', 'interviewing', 'offer'];
    const idx = order.indexOf(current);
    return idx >= 0 && idx < order.length - 1 ? order[idx + 1] : null;
  }

  nextStatusLabel(current: ApplicationStatus): string {
    const next = this.nextStatus(current);
    if (!next) return '';
    return this.columns.find(c => c.status === next)?.label ?? '';
  }
}
