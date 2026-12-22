import { Component, OnInit, inject, signal } from '@angular/core';
import { FormsModule } from '@angular/forms';
import { ApiService } from '../core/services/api.service';

@Component({
  selector: 'app-settings',
  imports: [FormsModule],
  template: `
    <div class="page-shell">
      <div class="page-header">
        <div>
          <span class="eyebrow">SYSTEM / CONFIGURATION</span>
          <h2>Platform Settings</h2>
          <p>Configure instance identity, backup retention, and Docker runtime paths.</p>
        </div>
      </div>

      @if (banner()) {
        <div class="alert-banner success">{{ banner() }}</div>
      }

      <section class="panel">
        <form (ngSubmit)="save()" class="form-grid">
          <div class="field">
            <label>Instance Name</label>
            <input name="instance_name" [(ngModel)]="settings['instance_name']" />
          </div>
          <div class="field">
            <label>Primary Domain</label>
            <input name="domain" [(ngModel)]="settings['domain']" />
          </div>
          <div class="field">
            <label>Default Git Branch</label>
            <input name="default_branch" [(ngModel)]="settings['default_branch']" />
          </div>
          <div class="field">
            <label>Docker Socket Path</label>
            <input name="docker_socket_path" [(ngModel)]="settings['docker_socket_path']" />
          </div>
          <div class="field">
            <label>Auto Backup Enabled</label>
            <select name="auto_backup_enabled" [(ngModel)]="settings['auto_backup_enabled']">
              <option value="true">Enabled</option>
              <option value="false">Disabled</option>
            </select>
          </div>
          <div class="field">
            <label>Backup Retention (Days)</label>
            <input name="backup_retention_days" [(ngModel)]="settings['backup_retention_days']" />
          </div>
          <div class="actions-row" style="grid-column: 1 / -1; justify-content: flex-end; margin-top: 8px;">
            <button type="submit" class="btn btn-primary">Save Settings</button>
          </div>
        </form>
      </section>
    </div>
  `
})
export class Settings implements OnInit {
  private readonly api = inject(ApiService);
  protected readonly banner = signal('');
  protected settings: Record<string, string> = {};

  ngOnInit(): void {
    this.api.getSettings().subscribe({
      next: (s) => (this.settings = { ...s })
    });
  }

  protected save(): void {
    this.api.updateSettings(this.settings).subscribe({
      next: (updated) => {
        this.settings = { ...updated };
        this.banner.set('Settings saved successfully');
      }
    });
  }
}
