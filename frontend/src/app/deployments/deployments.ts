import { Component, OnInit, inject, signal } from '@angular/core';
import { DatePipe } from '@angular/common';
import { FormsModule } from '@angular/forms';
import { ApiService, Application, Deployment } from '../core/services/api.service';

@Component({
  selector: 'app-deployments',
  imports: [DatePipe, FormsModule],
  template: `
    <div class="page-shell">
      <div class="page-header">
        <div>
          <span class="eyebrow">MANAGEMENT / DEPLOYMENTS</span>
          <h2>Deployment Manager</h2>
          <p>Trigger builds, inspect deployment logs, and perform rollbacks.</p>
        </div>
        <div class="actions-row">
          <select [(ngModel)]="selectedAppId" style="background: #14171a; border: 1px solid #2d343b; color: #e5e8ec; padding: 7px 10px; font-size: 12px;">
            <option value="">Select application...</option>
            @for (app of apps(); track app.id) {
              <option [value]="app.id">{{ app.name }}</option>
            }
          </select>
          <button type="button" class="btn btn-primary" [disabled]="!selectedAppId" (click)="triggerDeploy()">Trigger Deploy</button>
        </div>
      </div>

      @if (banner()) {
        <div class="alert-banner success">{{ banner() }}</div>
      }

      <section class="panel">
        <div class="table-container">
          <table>
            <thead>
              <tr>
                <th>APPLICATION</th>
                <th>BRANCH</th>
                <th>COMMIT</th>
                <th>STATUS</th>
                <th>STARTED</th>
                <th>ACTIONS</th>
              </tr>
            </thead>
            <tbody>
              @for (d of deployments(); track d.id) {
                <tr>
                  <td><strong>{{ d.application_name || d.application_id }}</strong></td>
                  <td><span class="badge info">{{ d.branch }}</span></td>
                  <td><code>{{ d.commit_hash }}</code></td>
                  <td><span class="badge" [class]="d.status">{{ d.status }}</span></td>
                  <td>{{ d.started_at | date:'short' }}</td>
                  <td>
                    <div class="actions-row">
                      <button type="button" class="btn btn-sm" (click)="activeDeployment.set(d)">Logs</button>
                      <button type="button" class="btn btn-sm" (click)="rollback(d)">Rollback</button>
                    </div>
                  </td>
                </tr>
              }
            </tbody>
          </table>
        </div>
      </section>

      @if (activeDeployment(); as dep) {
        <div class="modal-backdrop" (click)="activeDeployment.set(null)">
          <div class="modal-card" (click)="$event.stopPropagation()">
            <div class="panel-heading" style="margin: 0;">
              <div>
                <span class="eyebrow">DEPLOYMENT LOGS</span>
                <h3>{{ dep.application_name }} ({{ dep.commit_hash }})</h3>
              </div>
              <button type="button" class="btn btn-sm" (click)="activeDeployment.set(null)">Close</button>
            </div>
            <pre class="log-pre">{{ dep.logs }}</pre>
          </div>
        </div>
      }
    </div>
  `
})
export class Deployments implements OnInit {
  private readonly api = inject(ApiService);

  protected readonly deployments = signal<Deployment[]>([]);
  protected readonly apps = signal<Application[]>([]);
  protected readonly activeDeployment = signal<Deployment | null>(null);
  protected readonly banner = signal('');
  protected selectedAppId = '';

  ngOnInit(): void {
    this.load();
    this.api.getApplications().subscribe({ next: (a) => this.apps.set(a) });
  }

  protected load(): void {
    this.api.getDeployments().subscribe({ next: (d) => this.deployments.set(d) });
  }

  protected triggerDeploy(): void {
    if (!this.selectedAppId) return;
    this.api.createDeployment(this.selectedAppId).subscribe({
      next: (dep) => {
        this.banner.set(`Deployment ${dep.commit_hash} completed`);
        this.load();
      }
    });
  }

  protected rollback(d: Deployment): void {
    this.api.rollbackDeployment(d.id).subscribe({
      next: (rb) => {
        this.banner.set(`Rolled back ${rb.application_name} to commit ${rb.commit_hash}`);
        this.load();
      }
    });
  }
}
