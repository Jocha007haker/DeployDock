import { Component, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { Router } from '@angular/router';
import { AuthService } from '../../core/services/auth.service';

@Component({
  selector: 'app-login',
  imports: [FormsModule],
  template: `
    <div class="auth-page">
      <div class="auth-card">
        <div class="auth-brand">
          <span class="eyebrow">DEPLOYMENT MANAGER</span>
          <h1>DeployDock</h1>
          <p>{{ mode() === 'login' ? 'Sign in to manage your infrastructure' : 'Create a new DeployDock account' }}</p>
        </div>

        @if (error()) {
          <div class="alert-banner error">{{ error() }}</div>
        }

        <form (ngSubmit)="submit()" class="auth-form">
          @if (mode() === 'register') {
            <div class="field">
              <label for="name">Full Name</label>
              <input id="name" name="name" type="text" [(ngModel)]="name" placeholder="Josue DevOps" required />
            </div>
          }

          <div class="field">
            <label for="email">Email Address</label>
            <input id="email" name="email" type="email" [(ngModel)]="email" placeholder="admin@deploydock.local" required />
          </div>

          <div class="field">
            <label for="password">Password</label>
            <input id="password" name="password" type="password" [(ngModel)]="password" placeholder="••••••••" required />
          </div>

          <button type="submit" class="btn btn-primary auth-submit" [disabled]="loading()">
            {{ loading() ? 'Authenticating...' : (mode() === 'login' ? 'Sign In' : 'Create Account') }}
          </button>
        </form>

        <div class="auth-footer">
          @if (mode() === 'login') {
            <button type="button" class="btn btn-sm" (click)="fillDemo()">Use Demo Admin</button>
            <button type="button" class="link-btn" (click)="toggleMode()">Create account</button>
          } @else {
            <span>Already have an account?</span>
            <button type="button" class="link-btn" (click)="toggleMode()">Sign in</button>
          }
        </div>
      </div>
    </div>
  `,
  styles: [`
    .auth-page {
      min-height: 100vh;
      display: flex;
      align-items: center;
      justify-content: center;
      padding: 24px;
      background: #131619;
    }
    .auth-card {
      width: 100%;
      max-width: 400px;
      background: #191d21;
      border: 1px solid #292f35;
      padding: 28px;
      display: flex;
      flex-direction: column;
      gap: 18px;
    }
    .auth-brand h1 {
      margin: 6px 0 4px;
      font-size: 24px;
      font-weight: 600;
      color: #f1f5f9;
    }
    .auth-brand p {
      margin: 0;
      font-size: 12px;
      color: #818b96;
    }
    .auth-form {
      display: flex;
      flex-direction: column;
      gap: 14px;
    }
    .auth-submit {
      justify-content: center;
      padding: 10px;
      margin-top: 4px;
    }
    .auth-footer {
      display: flex;
      align-items: center;
      justify-content: space-between;
      border-top: 1px solid #262c32;
      padding-top: 14px;
      font-size: 12px;
      color: #818b96;
    }
    .link-btn {
      background: none;
      border: none;
      color: #6fa8f5;
      cursor: pointer;
      font-size: 12px;
      padding: 0;
    }
  `]
})
export class Login {
  private readonly auth = inject(AuthService);
  private readonly router = inject(Router);

  protected readonly mode = signal<'login' | 'register'>('login');
  protected readonly loading = signal(false);
  protected readonly error = signal('');

  protected name = '';
  protected email = '';
  protected password = '';

  protected toggleMode(): void {
    this.error.set('');
    this.mode.update((m) => (m === 'login' ? 'register' : 'login'));
  }

  protected fillDemo(): void {
    this.email = 'admin@deploydock.local';
    this.password = 'admin123';
  }

  protected submit(): void {
    this.error.set('');
    this.loading.set(true);
    const req$ =
      this.mode() === 'login'
        ? this.auth.login(this.email, this.password)
        : this.auth.register(this.name, this.email, this.password);

    req$.subscribe({
      next: () => {
        this.loading.set(false);
        void this.router.navigate(['/dashboard']);
      },
      error: (err) => {
        this.loading.set(false);
        this.error.set(err?.error?.message || err?.error?.error || 'Authentication failed');
      }
    });
  }
}
