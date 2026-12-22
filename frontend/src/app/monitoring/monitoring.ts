import { Component, OnInit, inject, signal } from '@angular/core';
import { ApiService, SystemMetrics } from '../core/services/api.service';

@Component({
  selector: 'app-monitoring',
  imports: [],
  template: `
    <div class="page-shell">
      <div class="page-header">
        <div>
          <span class="eyebrow">INFRASTRUCTURE / MONITORING</span>
          <h2>Resource Monitoring</h2>
          <p>Real-time CPU, memory, disk, and network utilization.</p>
        </div>
        <button type="button" class="btn" (click)="load()">Refresh Metrics</button>
      </div>

      @if (metrics(); as m) {
        <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(210px, 1fr)); gap: 16px;">
          <article class="panel">
            <span class="eyebrow">CPU LOAD</span>
            <div style="font-size: 28px; font-weight: 600; margin: 12px 0 4px;">{{ m.cpu_percent }}%</div>
            <div style="font-size: 11px; color: #818b96;">{{ m.goroutines }} runtime goroutines</div>
          </article>
          <article class="panel">
            <span class="eyebrow">MEMORY</span>
            <div style="font-size: 28px; font-weight: 600; margin: 12px 0 4px;">{{ m.memory_used_gb }} GB</div>
            <div style="font-size: 11px; color: #818b96;">{{ m.memory_percent }}% of {{ m.memory_total_gb }} GB</div>
          </article>
          <article class="panel">
            <span class="eyebrow">DISK STORAGE</span>
            <div style="font-size: 28px; font-weight: 600; margin: 12px 0 4px;">{{ m.disk_used_gb }} GB</div>
            <div style="font-size: 11px; color: #818b96;">{{ m.disk_percent }}% of {{ m.disk_total_gb }} GB</div>
          </article>
          <article class="panel">
            <span class="eyebrow">NETWORK THROUGHPUT</span>
            <div style="font-size: 28px; font-weight: 600; margin: 12px 0 4px;">{{ m.network_rx_mbps }} Mbps</div>
            <div style="font-size: 11px; color: #818b96;">TX {{ m.network_tx_mbps }} Mbps · Uptime {{ m.uptime }}</div>
          </article>
        </div>

        <section class="panel">
          <div class="panel-heading">
            <div>
              <span class="eyebrow">TELEMETRY HISTORY</span>
              <h3>CPU & Memory Timeline (Last 60m)</h3>
            </div>
          </div>
          <div style="display: grid; grid-template-columns: repeat(12, 1fr); gap: 8px; align-items: end; height: 180px; padding-top: 16px;">
            @for (pt of m.history; track pt.timestamp) {
              <div style="display: flex; flex-direction: column; align-items: center; gap: 6px; height: 100%; justify-content: flex-end;">
                <div style="display: flex; gap: 3px; align-items: flex-end; height: 130px; width: 100%; justify-content: center;">
                  <div [style.height.%]="pt.cpu" style="width: 10px; background: #438ce8;" [title]="'CPU: ' + pt.cpu + '%'"></div>
                  <div [style.height.%]="pt.memory" style="width: 10px; background: #34d399;" [title]="'MEM: ' + pt.memory + '%'"></div>
                </div>
                <span style="font-size: 10px; color: #74818d;">{{ pt.timestamp }}</span>
              </div>
            }
          </div>
          <div class="actions-row" style="margin-top: 14px; font-size: 11px; color: #818b96;">
            <span><i style="display:inline-block;width:10px;height:10px;background:#438ce8;margin-right:4px;"></i>CPU %</span>
            <span><i style="display:inline-block;width:10px;height:10px;background:#34d399;margin-right:4px;"></i>Memory %</span>
          </div>
        </section>
      }
    </div>
  `
})
export class Monitoring implements OnInit {
  private readonly api = inject(ApiService);
  protected readonly metrics = signal<SystemMetrics | null>(null);

  ngOnInit(): void {
    this.load();
  }

  protected load(): void {
    this.api.getMonitoring().subscribe({ next: (m) => this.metrics.set(m) });
  }
}
