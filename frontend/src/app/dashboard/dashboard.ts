
import { Component } from '@angular/core';

@Component({
  selector: 'app-dashboard',
  imports: [],
  templateUrl: './dashboard.html',
  styleUrl: './dashboard.scss'
})
export class Dashboard {
  protected readonly metrics = [
    { label: 'CPU USAGE', value: '24.8%', detail: 'Normal operation', icon: 'CPU', progress: 25, status: 'normal' },
    { label: 'MEMORY USAGE', value: '6.4 GB', detail: 'Of 16 GB available', icon: 'RAM', progress: 40, status: 'normal' },
    { label: 'DISK USAGE', value: '128 GB', detail: 'Of 512 GB available', icon: 'SSD', progress: 25, status: 'normal' },
    { label: 'ACTIVE CONTAINERS', value: '08', detail: '8 running containers', icon: 'CTR', progress: 80, status: 'normal' }
  ];

  protected readonly deployments = [
    { name: 'api-production', branch: 'main', status: 'Successful', time: '12 min ago' },
    { name: 'frontend-dashboard', branch: 'main', status: 'Successful', time: '34 min ago' },
    { name: 'worker-service', branch: 'develop', status: 'Failed', time: '1 hour ago' },
    { name: 'database-service', branch: 'main', status: 'Successful', time: '3 hours ago' }
  ];

  protected readonly activities = [
    { title: 'Deployment completed', description: 'api-production deployed successfully', time: '12 min ago', type: 'success' },
    { title: 'Container restarted', description: 'worker-service restarted', time: '28 min ago', type: 'info' },
    { title: 'Configuration updated', description: 'Environment variables modified', time: '45 min ago', type: 'info' },
    { title: 'Deployment failed', description: 'worker-service deployment failed', time: '1 hour ago', type: 'error' }
  ];
}
