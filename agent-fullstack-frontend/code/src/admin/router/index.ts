import { createRouter, createWebHashHistory, RouteRecordRaw } from 'vue-router';
import Dashboard from '@/admin/views/Dashboard.vue';
import Logout from '@/admin/views/Logout.vue';

const routes: Array<RouteRecordRaw> = [
  {
    path: '/',
    name: 'Dashboard',
    component: Dashboard
  },
  {
    path: '/logout',
    name: 'Logout',
    component: Logout
  },
  {
    path: '/:pathMatch(.*)*',
    redirect: '/'
  }
];

const router = createRouter({
  history: createWebHashHistory(),
  routes
});

router.beforeEach((to) => {
  if (to.name !== 'Logout' && !localStorage.getItem('auth_token')) {
    window.location.href = '/login.html';
    return false;
  }
});

export default router;
