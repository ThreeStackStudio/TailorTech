import { Component } from '@angular/core';
import { RouterLink, RouterLinkActive } from '@angular/router';

@Component({
  selector: 'app-navbar',
  standalone: true,
  imports: [RouterLink, RouterLinkActive],
  template: `
    <nav class="navbar">
      <a class="navbar-brand" routerLink="/">TailorTech</a>
      <div class="navbar-links">
        <a routerLink="/analyze" routerLinkActive="active">Analyze</a>
        <a routerLink="/history" routerLinkActive="active">History</a>
      </div>
    </nav>
  `,
  styles: [`
    .navbar {
      display: flex;
      align-items: center;
      justify-content: space-between;
      padding: 1rem 2rem;
      background: #1a1a2e;
      border-bottom: 2px solid #16213e;
    }
    .navbar-brand {
      font-size: 1.5rem;
      font-weight: 700;
      color: #e94560;
      text-decoration: none;
    }
    .navbar-links {
      display: flex;
      gap: 1.5rem;
    }
    .navbar-links a {
      color: #a0a0b0;
      text-decoration: none;
      font-weight: 500;
      transition: color 0.2s;
    }
    .navbar-links a:hover,
    .navbar-links a.active {
      color: #e94560;
    }
  `]
})
export class NavbarComponent {}
