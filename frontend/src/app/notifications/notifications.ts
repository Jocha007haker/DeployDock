import { Component, OnInit, inject, signal } from '@angular/core';
import { DatePipe } from '@angular/common';
import { ApiService, NotificationItem } from '../core/services/api.service';

@Component({
  selector: 'app-notifications',
  imports: [DatePipe],
  template: `
    <div class="page-shell">
      <div class="page-header">
        <div>
          <span class="eyebrow">SYSTEM / NOTIFICATIONS</span>
          <h2>Notifications Center</h2>
          <p>Deployment alerts, backup verifications, and system events.</p>
        </div>
        <button type="button" class="btn" (click)="markAll()">Mark All Read</button>
      </div>

      <section class="panel" style="display: flex; flex-direction: column; gap: 12px;">
        @for (n of notifications(); track n.id) {
          <div style="display: flex; align-items: center; justify-content: space-between; gap: 16px; padding: 14px; background: #14171a; border: 1px solid #262c32;" [style.opacity]="n.read ? 0.65 : 1">
            <div>
              <div class="actions-row" style="margin-bottom: 4px;">
                <span class="badge" [class]="n.level">{{ n.level }}</span>
                <strong>{{ n.title }}</strong>
                @if (!n.read) {
                  <span class="badge info">Unread</span>
                }
              </div>
              <div style="font-size: 12px; color: #9aa5b1;">{{ n.message }}</div>
              <div style="font-size: 11px; color: #67727e; margin-top: 4px;">{{ n.created_at | date:'medium' }}</div>
            </div>
            @if (!n.read) {
              <button type="button" class="btn btn-sm" (click)="markRead(n)">Mark Read</button>
            }
          </div>
        } @empty {
          <p style="color: #74818d; font-size: 12px;">No notifications.</p>
        }
      </section>
    </div>
  `
})
export class Notifications implements OnInit {
  private readonly api = inject(ApiService);
  protected readonly notifications = signal<NotificationItem[]>([]);

  ngOnInit(): void {
    this.load();
  }

  protected load(): void {
    this.api.getNotifications().subscribe({ next: (list) => this.notifications.set(list) });
  }

  protected markRead(n: NotificationItem): void {
    this.api.markNotificationRead(n.id).subscribe({ next: () => this.load() });
  }

  protected markAll(): void {
    this.api.markAllNotificationsRead().subscribe({ next: () => this.load() });
  }
}
