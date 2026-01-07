import { createRouter, createWebHistory, type RouteRecordRaw } from 'vue-router';
import CesiumMap from '../components/CesiumMap/CesiumMap.vue';

const routes: Array<RouteRecordRaw> = [
  {
    path: '/',
    name: 'Home',
    component: CesiumMap
  },
  {
    path: '/admin',
    name: 'Admin',
    component: () => import('../views/Admin.vue')
  }
];

const router = createRouter({
  history: createWebHistory(),
  routes
});

export default router;
