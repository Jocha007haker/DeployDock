import { Component, OnInit, inject, signal } from '@angular/core';
import { DatePipe } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { ApiService, UserItem } from '../core/services/api.service';

@Component({
  selector: 'app-users',
  imports: [DatePipe, FormsModule],
  template: `
    <div class="page-shell">
      <div class="page-header">
        <div>
          <span class="eyebrow">SYSTEM / ACCESS CONTROL</span>
          <h2>User Management</h2>
          <p>Manage administrators, operators, and viewer accounts.</p>
        </div>
      </div>

      @if (banner()) {
        <div class="alert-banner success">{{ banner() }}</div>
      }
      @if (error()) {
        <div class="alert-banner error">{{ error() }}</div>
      }

      <section class="panel">
        <div class="panel-heading">
          <div>
            <span class="eyebrow">ADD USER</span>
            <h3>Create Account</h3>
          </div>
        </div>
        <form (ngSubmit)="create()" class="form-grid">
          <div class="field">
            <label>Name</label>
            <input name="name" [(ngModel)]="form.name" placeholder="Jane Doe" required />
          </div>
          <div class="field">
            <label>Email</label>
            <input name="email" type="email" [(ngModel)]="form.email" placeholder="jane@deploydock.local" required />
          </div>
          <div class="field">
            <label>Role</label>
            <select name="role" [(ngModel)]="form.role">
              <option value="admin">Admin</option>
              <option value="operator">Operator</option>
              <option value="user">User</option>
            </select>
          </div>
          <div class="field">
            <label>Password</label>
            <input name="password" type="password" [(ngModel)]="form.password" placeholder="Min 6 chars" required />
          </div>
          <div class="actions-row" style="grid-column: 1 / -1; justify-content: flex-end;">
            <button type="submit" class="btn btn-primary">Create User</button>
          </div>
        </form>
      </section>

      <section class="panel">
        <div class="table-container">
          <table>
            <thead>
              <tr>
                <th>NAME</th>
                <th>EMAIL</th>
                <th>ROLE</th>
                <th>CREATED</th>
                <th>ACTIONS</th>
              </tr>
            </thead>
            <tbody>
              @for (u of users(); track u.id) {
                <tr>
                  <td><strong>{{ u.name }}</strong></td>
                  <td>{{ u.email }}</td>
                  <td><span class="badge info">{{ u.role }}</span></td>
                  <td>{{ u.created_at | date:'short' }}</td>
                  <td>
                    <button type="button" class="btn btn-danger btn-sm" (click)="remove(u)">Delete</button>
                  </td>
                </tr>
              }
            </tbody>
          </table>
        </div>
      </section>
    </div>
  `
})
export class Users implements OnInit {
  private readonly api = inject(ApiService);
  protected readonly users = signal<UserItem[]>([]);
  protected readonly banner = signal('');
  protected readonly error = signal('');
  protected form = { name: '', email: '', role: 'operator', password: '' };

  ngOnInit(): void {
    this.load();
  }

  protected load(): void {
    this.api.getUsers().subscribe({ next: (u) => this.users.set(u) });
  }

  protected create(): void {
    this.error.set('');
    this.api.createUser(this.form).subscribe({
      next: (u) => {
        this.form = { name: '', email: '', role: 'operator', password: '' };
        this.banner.set(`Created user ${u.email}`);
        this.load();
      },
      error: (err) => this.error.set(err?.error?.message || 'Failed to create user')
    });
  }

  protected remove(u: UserItem): void {
    this.api.deleteUser(u.id).subscribe({
      next: () => {
        this.banner.set(`Removed user ${u.email}`);
        this.load();
      }
    });
  }
}
