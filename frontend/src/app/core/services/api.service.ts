import { Injectable, inject } from '@angular/core';
import { HttpClient, HttpParams } from '@angular/common/http';
import { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';

export interface HealthResponse {
  status: string;
  service: string;
  version: string;
}

export interface Application {
  id: string;
  user_id: string;
  name: string;
  description: string;
  repository_url: string;
  branch: string;
  compose_path: string;
  port: number;
  status: string;
  env_vars: Record<string, string>;
  last_deployed_at?: string;
  created_at: string;
  updated_at: string;
}

export interface Deployment {
  id: string;
  application_id: string;
  application_name?: string;
  branch: string;
  commit_hash: string;
  status: string;
  logs: string;
  started_at: string;
  finished_at?: string;
  created_at: string;
}

export interface Container {
  id: string;
  name: string;
  image: string;
  status: string;
  state: string;
  ports: string[];
  created: string;
  cpu: string;
  memory: string;
}

export interface DockerImage {
  id: string;
  repository: string;
  tag: string;
  size: string;
  created: string;
}

export interface NetworkInfo {
  id: string;
  name: string;
  driver: string;
  scope: string;
  subnet: string;
  containers: string[];
}

export interface MetricPoint {
  timestamp: string;
  cpu: number;
  memory: number;
  network_in: number;
}

export interface SystemMetrics {
  cpu_percent: number;
  memory_used_gb: number;
  memory_total_gb: number;
  memory_percent: number;
  disk_used_gb: number;
  disk_total_gb: number;
  disk_percent: number;
  network_rx_mbps: number;
  network_tx_mbps: number;
  uptime: string;
  goroutines: number;
  docker_available: boolean;
  active_containers: number;
  total_containers: number;
  total_applications: number;
  history: MetricPoint[];
}

export interface LogEntry {
  id: string;
  source: string;
  level: string;
  message: string;
  created_at: string;
}

export interface NotificationItem {
  id: string;
  title: string;
  message: string;
  level: string;
  read: boolean;
  created_at: string;
}

export interface BackupItem {
  id: string;
  application_id?: string;
  app_name?: string;
  name: string;
  backup_type: string;
  size_bytes: number;
  checksum: string;
  status: string;
  file_path: string;
  created_at: string;
}

export interface UserItem {
  id: string;
  email: string;
  name: string;
  role: string;
  created_at: string;
}

export interface DashboardData {
  metrics: SystemMetrics;
  recent_deployments: Deployment[];
  recent_logs: LogEntry[];
  unread_alerts: number;
}

@Injectable({
  providedIn: 'root'
})
export class ApiService {
  private readonly http = inject(HttpClient);
  private readonly apiUrl = environment.apiUrl;

  getHealth(): Observable<HealthResponse> {
    return this.http.get<HealthResponse>(`${this.apiUrl}/health`);
  }

  getDashboard(): Observable<DashboardData> {
    return this.http.get<DashboardData>(`${this.apiUrl}/dashboard`);
  }

  getMonitoring(): Observable<SystemMetrics> {
    return this.http.get<SystemMetrics>(`${this.apiUrl}/monitoring`);
  }

  getNetwork(): Observable<{ networks: NetworkInfo[]; proxy: Record<string, string> }> {
    return this.http.get<{ networks: NetworkInfo[]; proxy: Record<string, string> }>(`${this.apiUrl}/network`);
  }

  // Applications
  getApplications(): Observable<Application[]> {
    return this.http.get<Application[]>(`${this.apiUrl}/applications`);
  }

  createApplication(payload: Partial<Application>): Observable<Application> {
    return this.http.post<Application>(`${this.apiUrl}/applications`, payload);
  }

  updateApplication(id: string, payload: Partial<Application>): Observable<Application> {
    return this.http.put<Application>(`${this.apiUrl}/applications/${id}`, payload);
  }

  deleteApplication(id: string): Observable<{ status: string }> {
    return this.http.delete<{ status: string }>(`${this.apiUrl}/applications/${id}`);
  }

  deployApplication(id: string): Observable<Deployment> {
    return this.http.post<Deployment>(`${this.apiUrl}/applications/${id}/deploy`, {});
  }

  // Containers
  getContainers(): Observable<Container[]> {
    return this.http.get<Container[]>(`${this.apiUrl}/containers`);
  }

  containerAction(id: string, action: 'start' | 'stop' | 'restart'): Observable<{ status: string }> {
    return this.http.post<{ status: string }>(`${this.apiUrl}/containers/${id}/${action}`, {});
  }

  getContainerLogs(id: string): Observable<{ id: string; logs: string }> {
    return this.http.get<{ id: string; logs: string }>(`${this.apiUrl}/containers/${id}/logs`);
  }

  getImages(): Observable<DockerImage[]> {
    return this.http.get<DockerImage[]>(`${this.apiUrl}/images`);
  }

  // Deployments
  getDeployments(applicationId?: string): Observable<Deployment[]> {
    let params = new HttpParams();
    if (applicationId) params = params.set('application_id', applicationId);
    return this.http.get<Deployment[]>(`${this.apiUrl}/deployments`, { params });
  }

  createDeployment(applicationId: string, branch?: string): Observable<Deployment> {
    return this.http.post<Deployment>(`${this.apiUrl}/deployments`, { application_id: applicationId, branch });
  }

  rollbackDeployment(id: string): Observable<Deployment> {
    return this.http.post<Deployment>(`${this.apiUrl}/deployments/${id}/rollback`, {});
  }

  // Backups
  getBackups(): Observable<BackupItem[]> {
    return this.http.get<BackupItem[]>(`${this.apiUrl}/backups`);
  }

  createBackup(payload: { name: string; backup_type: string; application_id?: string }): Observable<BackupItem> {
    return this.http.post<BackupItem>(`${this.apiUrl}/backups`, payload);
  }

  verifyBackup(id: string): Observable<BackupItem> {
    return this.http.post<BackupItem>(`${this.apiUrl}/backups/${id}/verify`, {});
  }

  restoreBackup(id: string): Observable<{ status: string; message: string }> {
    return this.http.post<{ status: string; message: string }>(`${this.apiUrl}/backups/${id}/restore`, {});
  }

  deleteBackup(id: string): Observable<{ status: string }> {
    return this.http.delete<{ status: string }>(`${this.apiUrl}/backups/${id}`);
  }

  // Logs & Notifications
  getLogs(filters?: { level?: string; source?: string; q?: string }): Observable<LogEntry[]> {
    let params = new HttpParams();
    if (filters?.level) params = params.set('level', filters.level);
    if (filters?.source) params = params.set('source', filters.source);
    if (filters?.q) params = params.set('q', filters.q);
    return this.http.get<LogEntry[]>(`${this.apiUrl}/logs`, { params });
  }

  getNotifications(): Observable<NotificationItem[]> {
    return this.http.get<NotificationItem[]>(`${this.apiUrl}/notifications`);
  }

  markNotificationRead(id: string): Observable<{ status: string }> {
    return this.http.post<{ status: string }>(`${this.apiUrl}/notifications/${id}/read`, {});
  }

  markAllNotificationsRead(): Observable<{ status: string }> {
    return this.http.post<{ status: string }>(`${this.apiUrl}/notifications/read-all`, {});
  }

  // Users & Settings
  getUsers(): Observable<UserItem[]> {
    return this.http.get<UserItem[]>(`${this.apiUrl}/users`);
  }

  createUser(payload: { name: string; email: string; role: string; password: string }): Observable<UserItem> {
    return this.http.post<UserItem>(`${this.apiUrl}/users`, payload);
  }

  deleteUser(id: string): Observable<{ status: string }> {
    return this.http.delete<{ status: string }>(`${this.apiUrl}/users/${id}`);
  }

  getSettings(): Observable<Record<string, string>> {
    return this.http.get<Record<string, string>>(`${this.apiUrl}/settings`);
  }

  updateSettings(payload: Record<string, string>): Observable<Record<string, string>> {
    return this.http.put<Record<string, string>>(`${this.apiUrl}/settings`, payload);
  }
}
