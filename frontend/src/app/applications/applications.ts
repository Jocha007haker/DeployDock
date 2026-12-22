import { Component, OnInit, inject, signal } from '@angular/core';
import { DatePipe } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { ApiService, Application } from '../core/services/api.service';

@Component({
  selector: 'app-applications',
  imports: [FormsModule, DatePipe],
  template: `
    <div class="page-shell">
      <div class="page-header">
        <div>
          <span class="eyebrow">MANAGEMENT / APPLICATIONS</span>
          <h2>Application Manager</h2>
          <p>Register, configure, and deploy your managed services.</p>
        </div>
        <button type="button" class="btn btn-primary" (click)="openCreate()">+ Register Application</button>
      </div>

      @if (banner()) {
        <div class="alert-banner success">{{ banner() }}</div>
      }
      @if (error()) {
        <div class="alert-banner error">{{ error() }}</div>
      }

      @if (showForm()) {
        <section class="panel">
          <div class="panel-heading">
            <div>
              <span class="eyebrow">CONFIGURATION</span>
              <h3>{{ editingId() ? 'Edit Application' : 'Register New Application' }}</h3>
            </div>
            <button type="button" class="btn btn-sm" (click)="closeForm()">Cancel</button>
          </div>
          <form (ngSubmit)="save()" class="form-grid">
            <div class="field">
              <label>Application Name</label>
              <input name="name" [(ngModel)]="form.name" placeholder="api-service" required />
            </div>
            <div class="field">
              <label>Repository URL</label>
              <input name="repo" [(ngModel)]="form.repository_url" placeholder="https://github.com/org/repo" />
            </div>
            <div class="field">
              <label>Branch</label>
              <input name="branch" [(ngModel)]="form.branch" placeholder="main" />
            </div>
            <div class="field">
              <label>Compose File</label>
              <input name="compose" [(ngModel)]="form.compose_path" placeholder="docker-compose.yml" />
            </div>
            <div class="field">
              <label>Port</label>
              <input name="port" type="number" [(ngModel)]="form.port" />
            </div>
            <div class="field">
              <label>Description</label>
              <input name="description" [(ngModel)]="form.description" placeholder="Service description" />
            </div>
            <div class="actions-row" style="grid-column: 1 / -1; justify-content: flex-end;">
              <button type="submit" class="btn btn-primary">Save Application</button>
            </div>
          </form>
        </section>
      }

      <section class="panel">
        <div class="table-container">
          <table>
            <thead>
              <tr>
                <th>NAME</th>
                <th>REPOSITORY</th>
                <th>BRANCH</th>
                <th>PORT</th>
                <th>STATUS</th>
                <th>LAST DEPLOYED</th>
                <th>ACTIONS</th>
              </tr>
            </thead>
            <tbody>
              @for (app of apps(); track app.id) {
                <tr>
                  <td>
                    <strong>{{ app.name }}</strong>
                    <div style="font-size: 11px; color: #74818d;">{{ app.description }}</div>
                  </td>
                  <td><code style="font-size: 11px;">{{ app.repository_url || '--' }}</code></td>
                  <td><span class="badge info">{{ app.branch }}</span></td>
                  <td>{{ app.port }}</td>
                  <td><span class="badge" [class]="app.status">{{ app.status }}</span></td>
                  <td>{{ app.last_deployed_at ? (app.last_deployed_at | date:'short') : 'Never' }}</td>
                  <td>
                    <div class="actions-row">
                      <button type="button" class="btn btn-primary btn-sm" (click)="deploy(app)">Deploy</button>
                      <button type="button" class="btn btn-sm" (click)="openEdit(app)">Edit</button>
                      <button type="button" class="btn btn-danger btn-sm" (click)="remove(app)">Delete</button>
                    </div>
                  </td>
                </tr>
              } @empty {
                <tr>
                  <td colspan="7" style="text-align: center; color: #74818d;">No applications registered yet.</td>
                </tr>
              }
            </tbody>
          </table>
        </div>
      </section>
    </div>
  `
})
export class Applications implements OnInit {
  private readonly api = inject(ApiService);

  protected readonly apps = signal<Application[]>([]);
  protected readonly showForm = signal(false);
  protected readonly editingId = signal<string | null>(null);
  protected readonly banner = signal('');
  protected readonly error = signal('');

  protected form = {
    name: '',
    description: '',
    repository_url: '',
    branch: 'main',
    compose_path: 'docker-compose.yml',
    port: 3000
  };

  ngOnInit(): void {
    this.load();
  }

  protected load(): void {
    this.api.getApplications().subscribe({
      next: (list) => this.apps.set(list),
      error: () => this.error.set('Failed to load applications')
    });
  }

  protected openCreate(): void {
    this.editingId.set(null);
    this.form = { name: '', description: '', repository_url: '', branch: 'main', compose_path: 'docker-compose.yml', port: 3000 };
    this.showForm.set(true);
  }

  protected openEdit(app: Application): void {
    this.editingId.set(app.id);
    this.form = {
      name: app.name,
      description: app.description,
      repository_url: app.repository_url,
      branch: app.branch,
      compose_path: app.compose_path,
      port: app.port
    };
    this.showForm.set(true);
  }

  protected closeForm(): void {
    this.showForm.set(false);
  }

  protected save(): void {
    this.error.set('');
    const id = this.editingId();
    const req$ = id ? this.api.updateApplication(id, this.form) : this.api.createApplication(this.form);
    req$.subscribe({
      next: () => {
        this.showForm.set(false);
        this.banner.set(id ? 'Application updated' : 'Application registered');
        this.load();
      },
      error: (err) => this.error.set(err?.error?.message || 'Save failed')
    });
  }

  protected deploy(app: Application): void {
    this.banner.set('');
    this.error.set('');
    this.api.deployApplication(app.id).subscribe({
      next: (dep) => {
        this.banner.set(`Deployed ${app.name} (commit ${dep.commit_hash})`);
        this.load();
      },
      error: () => this.error.set(`Failed to deploy ${app.name}`)
    });
  }

  protected remove(app: Application): void {
    this.api.deleteApplication(app.id).subscribe({
      next: () => {
        this.banner.set(`Deleted ${app.name}`);
        this.load();
      },
      error: () => this.error.set(`Failed to delete ${app.name}`)
    });
  }
}
