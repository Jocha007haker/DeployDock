import { Component, OnInit, inject, signal } from '@angular/core';
import { ApiService, NetworkInfo } from '../core/services/api.service';

@Component({
  selector: 'app-network',
  imports: [],
  template: `
    <div class="page-shell">
      <div class="page-header">
        <div>
          <span class="eyebrow">INFRASTRUCTURE / NETWORK</span>
          <h2>Network & Reverse Proxy</h2>
          <p>Inspect virtual bridge networks, subnets, and Nginx reverse proxy status.</p>
        </div>
        <button type="button" class="btn" (click)="load()">Refresh</button>
      </div>

      <section class="panel">
        <div class="panel-heading">
          <div>
            <span class="eyebrow">REVERSE PROXY</span>
            <h3>Nginx Gateway</h3>
          </div>
          <span class="badge success">{{ proxy()['status'] || 'active' }}</span>
        </div>
        <div class="actions-row" style="gap: 24px; font-size: 12px;">
          <div><span style="color:#74818d;">Engine:</span> <strong>{{ proxy()['engine'] || 'nginx' }}</strong></div>
          <div><span style="color:#74818d;">TLS:</span> <strong>{{ proxy()['tls'] || 'configured' }}</strong></div>
        </div>
      </section>

      <section class="panel">
        <div class="panel-heading">
          <div>
            <span class="eyebrow">DOCKER NETWORKS</span>
            <h3>Virtual Networks</h3>
          </div>
        </div>
        <div class="table-container">
          <table>
            <thead>
              <tr>
                <th>NAME</th>
                <th>DRIVER</th>
                <th>SCOPE</th>
                <th>SUBNET</th>
                <th>ATTACHED CONTAINERS</th>
              </tr>
            </thead>
            <tbody>
              @for (net of networks(); track net.id) {
                <tr>
                  <td><strong>{{ net.name }}</strong></td>
                  <td><span class="badge info">{{ net.driver }}</span></td>
                  <td>{{ net.scope }}</td>
                  <td><code>{{ net.subnet }}</code></td>
                  <td>{{ net.containers.join(', ') || '--' }}</td>
                </tr>
              }
            </tbody>
          </table>
        </div>
      </section>
    </div>
  `
})
export class Network implements OnInit {
  private readonly api = inject(ApiService);
  protected readonly networks = signal<NetworkInfo[]>([]);
  protected readonly proxy = signal<Record<string, string>>({});

  ngOnInit(): void {
    this.load();
  }

  protected load(): void {
    this.api.getNetwork().subscribe({
      next: (res) => {
        this.networks.set(res.networks);
        this.proxy.set(res.proxy || {});
      }
    });
  }
}
