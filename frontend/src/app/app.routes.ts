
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

export const routes: Routes = [
  {
    path: '',
    component: Layout,
    children: [
      { path: '', redirectTo: 'dashboard', pathMatch: 'full' },
      { path: 'dashboard', component: Dashboard },
      { path: 'applications', component: Applications },
      { path: 'containers', component: Containers },
      { path: 'deployments', component: Deployments },
      { path: 'monitoring', component: Monitoring },
      { path: 'network', component: Network },
      { path: 'logs', component: Logs },
      { path: 'backups', component: Backups },
      { path: 'notifications', component: Notifications },
      { path: 'users', component: Users },
      { path: 'settings', component: Settings }
    ]
  },
  { path: '**', redirectTo: 'dashboard' }
];
