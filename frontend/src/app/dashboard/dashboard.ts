import { Component, OnInit, computed, inject, signal } from '@angular/core';
import { DatePipe } from '@angular/common';
import { RouterLink } from '@angular/router';
import { ApiService, DashboardData } from '../core/services/api.service';

@Component({
  selector: 'app-dashboard',
  imports: [DatePipe, RouterLink],
  templateUrl: './dashboard.html',
  styleUrl: './dashboard.scss'
})
export class Dashboard implements OnInit {
  private readonly api = inject(ApiService);

  protected readonly loading = signal(true);
  protected readonly error = signal('');
  protected readonly data = signal<DashboardData | null>(null);

  protected readonly metrics = computed(() => {
    const m = this.data()?.metrics;
    if (!m) {
      return [
        { label: 'CPU USAGE', value: '--', detail: 'Loading...', icon: 'CPU', progress: 0 },
        { label: 'MEMORY USAGE', value: '--', detail: 'Loading...', icon: 'RAM', progress: 0 },
        { label: 'DISK USAGE', value: '--', detail: 'Loading...', icon: 'SSD', progress: 0 },
        { label: 'ACTIVE CONTAINERS', value: '--', detail: 'Loading...', icon: 'CTR', progress: 0 }
      ];
    }
    return [
      {
        label: 'CPU USAGE',
        value: `${m.cpu_percent}%`,
        detail: `${m.goroutines} active goroutines`,
        icon: 'CPU',
        progress: m.cpu_percent
      },
      {
        label: 'MEMORY USAGE',
        value: `${m.memory_used_gb} GB`,
        detail: `Of ${m.memory_total_gb} GB available`,
        icon: 'RAM',
        progress: m.memory_percent
      },
      {
        label: 'DISK USAGE',
        value: `${m.disk_used_gb} GB`,
        detail: `Of ${m.disk_total_gb} GB available`,
        icon: 'SSD',
        progress: m.disk_percent
      },
      {
        label: 'ACTIVE CONTAINERS',
        value: String(m.active_containers).padStart(2, '0'),
        detail: `${m.active_containers} of ${m.total_containers} running`,
        icon: 'CTR',
        progress: m.total_containers ? Math.round((m.active_containers / m.total_containers) * 100) : 0
      }
    ];
  });

  ngOnInit(): void {
    this.refresh();
  }

  protected refresh(): void {
    this.loading.set(true);
    this.api.getDashboard().subscribe({
      next: (res) => {
        this.data.set(res);
        this.loading.set(false);
      },
      error: () => {
        this.error.set('Unable to load dashboard metrics from API');
        this.loading.set(false);
      }
    });
  }
}
