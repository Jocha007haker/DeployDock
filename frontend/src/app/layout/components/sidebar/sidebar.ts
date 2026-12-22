
import { Component } from '@angular/core';
import { RouterLink, RouterLinkActive } from '@angular/router';

@Component({
  selector: 'app-sidebar',
  imports: [RouterLink, RouterLinkActive],
  templateUrl: './sidebar.html',
  styleUrl: './sidebar.scss'
})
export class Sidebar {
  protected readonly navigation = [
    {
      section: 'OVERVIEW',
      items: [
        { label: 'Dashboard', icon: '◫', route: '/dashboard' }
      ]
    },
    {
      section: 'MANAGEMENT',
      items: [
        { label: 'Applications', icon: '▣', route: '/applications' },
        { label: 'Containers', icon: '▤', route: '/containers' },
        { label: 'Deployments', icon: '⇧', route: '/deployments' }
      ]
    },
    {
      section: 'INFRASTRUCTURE',
      items: [
        { label: 'Monitoring', icon: '◉', route: '/monitoring' },
        { label: 'Network', icon: '⌘', route: '/network' },
        { label: 'Logs', icon: '≡', route: '/logs' },
        { label: 'Backups', icon: '▧', route: '/backups' }
      ]
    },
    {
      section: 'SYSTEM',
      items: [
        { label: 'Notifications', icon: '♧', route: '/notifications' },
        { label: 'Users', icon: '♙', route: '/users' },
        { label: 'Settings', icon: '⚙', route: '/settings' }
      ]
    }
  ];
}
