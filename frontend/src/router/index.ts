import { createRouter, createWebHistory } from 'vue-router'
import type { RouteRecordRaw } from 'vue-router'

export type DockKey = 'home' | 'calendar' | 'news' | 'entertainment' | 'profile'

declare module 'vue-router' {
  interface RouteMeta {
    dock?: DockKey
    title?: string
  }
}

export const routes: RouteRecordRaw[] = [
  {
    path: '/',
    name: 'home',
    component: () => import('@/views/HomeView.vue'),
    meta: { dock: 'home', title: 'Сегодня' },
  },
  {
    path: '/calendar',
    name: 'calendar',
    component: () => import('@/views/CalendarView.vue'),
    meta: { dock: 'calendar', title: 'Календарь' },
  },
  {
    path: '/entertainment',
    name: 'entertainment',
    component: () => import('@/views/EntertainmentView.vue'),
    meta: { dock: 'entertainment', title: 'Развлечения' },
  },
  {
    path: '/news',
    name: 'news',
    component: () => import('@/views/NewsView.vue'),
    meta: { dock: 'news', title: 'Новости' },
  },
  {
    path: '/news/sources',
    name: 'sources',
    component: () => import('@/views/SourcesView.vue'),
    meta: { dock: 'news', title: 'Источники' },
  },
  {
    path: '/news/adaptation',
    name: 'adaptation',
    component: () => import('@/views/AdaptationView.vue'),
    meta: { dock: 'news', title: 'Адаптация' },
  },
  {
    path: '/profile',
    name: 'profile',
    component: () => import('@/views/ProfileView.vue'),
    meta: { dock: 'profile', title: 'Профиль' },
  },
  { path: '/:pathMatch(.*)*', redirect: '/' },
]

export const router = createRouter({
  history: createWebHistory(),
  routes,
  scrollBehavior(to, from, saved) {
    if (saved) return saved
    if (to.path === from.path) return false
    return { top: 0, behavior: 'smooth' }
  },
})

router.afterEach((to) => {
  document.title = `${to.meta.title ?? 'Almanac'} · Almanac`
})
