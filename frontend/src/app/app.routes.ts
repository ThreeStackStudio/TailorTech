import { Routes } from '@angular/router';
import { AnalyzeComponent } from './pages/analyze/analyze.component';
import { ResultComponent } from './pages/result/result.component';
import { HistoryComponent } from './pages/history/history.component';

export const routes: Routes = [
  { path: '', redirectTo: '/analyze', pathMatch: 'full' },
  { path: 'analyze', component: AnalyzeComponent },
  { path: 'result/:id', component: ResultComponent },
  { path: 'history', component: HistoryComponent },
];
