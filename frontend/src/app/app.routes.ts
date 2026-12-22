import { Routes } from '@angular/router';
import { Layout } from './layout/layout/layout';
import { Dashboard } from './dashboard/dashboard';
import { Applications } from './applications/applications';
import { Containers } from './containers/containers';
import { Deployments } from './deployments/deployments';
import { Monitoring } from './monitoring/monitoring';
import { Network } from './network/network';
import { Logs } from './logs/logs';
import { Backups } from './backups/backups';
import { Notifications } from './notifications/notifications';
import { Users } from './users/users';
import { Settings } from './settings/settings';
import { Login } from './auth/login/login';
import { authGuard } from './core/guards/auth.guard';

export const routes: Routes = [
  { path: 'login', component: Login },
  {
    path: '',
    component: Layout,
    canActivate: [authGuard],
    children: [
      { path: '', redirectTo: 'dashboard', pathMatch: 'full' },
      { path: 'dashboard', component: Dashboard, data: { title: 'Dashboard' } },
      { path: 'applications', component: Applications, data: { title: 'Applications' } },
      { path: 'containers', component: Containers, data: { title: 'Containers' } },
      { path: 'deployments', component: Deployments, data: { title: 'Deployments' } },
      { path: 'monitoring', component: Monitoring, data: { title: 'Monitoring' } },
      { path: 'network', component: Network, data: { title: 'Network' } },
      { path: 'logs', component: Logs, data: { title: 'Logs' } },
      { path: 'backups', component: Backups, data: { title: 'Backups' } },
      { path: 'notifications', component: Notifications, data: { title: 'Notifications' } },
      { path: 'users', component: Users, data: { title: 'Users' } },
      { path: 'settings', component: Settings, data: { title: 'Settings' } }
    ]
  },
  { path: '**', redirectTo: 'dashboard' }
];
