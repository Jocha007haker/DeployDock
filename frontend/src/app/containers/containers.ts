import { Component, OnInit, inject, signal } from '@angular/core';
import { ApiService, Container, DockerImage } from '../core/services/api.service';

@Component({
  selector: 'app-containers',
  imports: [],
  template: `
    <div class="page-shell">
      <div class="page-header">
        <div>
          <span class="eyebrow">MANAGEMENT / DOCKER</span>
          <h2>Container Manager</h2>
          <p>Inspect, start, stop, restart containers and review local images.</p>
        </div>
        <button type="button" class="btn" (click)="load()">Refresh</button>
      </div>

      @if (banner()) {
        <div class="alert-banner success">{{ banner() }}</div>
      }

      <section class="panel">
        <div class="panel-heading">
          <div>
            <span class="eyebrow">RUNTIME</span>
            <h3>Containers</h3>
          </div>
          <span class="badge info">{{ containers().length }} total</span>
        </div>
        <div class="table-container">
          <table>
            <thead>
              <tr>
                <th>NAME</th>
                <th>IMAGE</th>
                <th>STATE</th>
                <th>PORTS</th>
                <th>CPU / MEM</th>
                <th>ACTIONS</th>
              </tr>
            </thead>
            <tbody>
              @for (c of containers(); track c.id) {
                <tr>
                  <td><strong>{{ c.name }}</strong><div style="font-size: 11px; color: #74818d;">{{ c.id }}</div></td>
                  <td><code>{{ c.image }}</code></td>
                  <td><span class="badge" [class]="c.state">{{ c.state }}</span></td>
                  <td>{{ c.ports.join(', ') || '--' }}</td>
                  <td>{{ c.cpu }} / {{ c.memory }}</td>
                  <td>
                    <div class="actions-row">
                      <button type="button" class="btn btn-sm" (click)="act(c, 'start')" [disabled]="c.state === 'running'">Start</button>
                      <button type="button" class="btn btn-sm" (click)="act(c, 'stop')" [disabled]="c.state !== 'running'">Stop</button>
                      <button type="button" class="btn btn-sm" (click)="act(c, 'restart')">Restart</button>
                      <button type="button" class="btn btn-primary btn-sm" (click)="viewLogs(c)">Logs</button>
                    </div>
                  </td>
                </tr>
              }
            </tbody>
          </table>
        </div>
      </section>

      <section class="panel">
        <div class="panel-heading">
          <div>
            <span class="eyebrow">REGISTRY CACHE</span>
            <h3>Docker Images</h3>
          </div>
        </div>
        <div class="table-container">
          <table>
            <thead>
              <tr>
                <th>REPOSITORY</th>
                <th>TAG</th>
                <th>SIZE</th>
                <th>CREATED</th>
              </tr>
            </thead>
            <tbody>
              @for (img of images(); track img.id) {
                <tr>
                  <td><strong>{{ img.repository }}</strong></td>
                  <td><span class="badge info">{{ img.tag }}</span></td>
                  <td>{{ img.size }}</td>
                  <td>{{ img.created }}</td>
                </tr>
              }
            </tbody>
          </table>
        </div>
      </section>

      @if (selectedLogs() !== null) {
        <div class="modal-backdrop" (click)="selectedLogs.set(null)">
          <div class="modal-card" (click)="$event.stopPropagation()">
            <div class="panel-heading" style="margin: 0;">
              <div>
                <span class="eyebrow">CONTAINER LOGS</span>
                <h3>{{ selectedContainerName() }}</h3>
              </div>
              <button type="button" class="btn btn-sm" (click)="selectedLogs.set(null)">Close</button>
            </div>
            <pre class="log-pre">{{ selectedLogs() }}</pre>
          </div>
        </div>
      }
    </div>
  `
})
export class Containers implements OnInit {
  private readonly api = inject(ApiService);

  protected readonly containers = signal<Container[]>([]);
  protected readonly images = signal<DockerImage[]>([]);
  protected readonly banner = signal('');
  protected readonly selectedLogs = signal<string | null>(null);
  protected readonly selectedContainerName = signal('');

  ngOnInit(): void {
    this.load();
  }

  protected load(): void {
    this.api.getContainers().subscribe({ next: (c) => this.containers.set(c) });
    this.api.getImages().subscribe({ next: (imgs) => this.images.set(imgs) });
  }

  protected act(c: Container, action: 'start' | 'stop' | 'restart'): void {
    this.api.containerAction(c.id, action).subscribe({
      next: () => {
        this.banner.set(`Container ${c.name}: ${action} executed`);
        this.load();
      }
    });
  }

  protected viewLogs(c: Container): void {
    this.selectedContainerName.set(c.name);
    this.api.getContainerLogs(c.id).subscribe({
      next: (res) => this.selectedLogs.set(res.logs)
    });
  }
}
