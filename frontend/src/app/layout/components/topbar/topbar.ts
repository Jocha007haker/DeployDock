import { Component, OnInit, computed, inject, signal } from '@angular/core';
import { RouterLink } from '@angular/router';
import { ApiService } from '../../../core/services/api.service';
import { AuthService } from '../../../core/services/auth.service';

@Component({
  selector: 'app-topbar',
  imports: [RouterLink],
  templateUrl: './topbar.html',
  styleUrl: './topbar.scss'
})
export class Topbar implements OnInit {
  private readonly api = inject(ApiService);
  private readonly auth = inject(AuthService);

  readonly title = signal('Dashboard');
  readonly apiConnected = signal(false);
  readonly user = this.auth.currentUser;
  readonly initials = computed(() => {
    const name = this.user()?.name || 'AD';
    return name
      .split(' ')
      .map((p) => p[0])
      .join('')
      .slice(0, 2)
      .toUpperCase();
  });

  ngOnInit(): void {
    this.api.getHealth().subscribe({
      next: () => this.apiConnected.set(true),
      error: () => this.apiConnected.set(false)
    });
  }

  protected logout(): void {
    this.auth.logout();
  }
}
