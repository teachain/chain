import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '../stores/auth'

import AdminLayout from '../components/AdminLayout.vue'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/',
      component: AdminLayout,
      redirect: '/dashboard',
      meta: { requiresAuth: true },
      children: [
        {
          path: 'dashboard',
          name: 'dashboard',
          component: () => import('../views/DashboardView.vue'),
          meta: { title: '仪表盘' },
        },
        {
          path: 'users',
          name: 'users',
          component: () => import('../views/UsersView.vue'),
          meta: { title: '用户管理' },
        },
        {
          path: 'wallets',
          name: 'wallets',
          component: () => import('../views/WalletsView.vue'),
          meta: { title: '钱包管理' },
        },
        {
          path: 'nodes',
          name: 'nodes',
          component: () => import('../views/NodesView.vue'),
          meta: { title: '节点管理' },
        },
        {
          path: 'balance',
          name: 'balance',
          component: () => import('../views/BalanceView.vue'),
          meta: { title: '余额查询' },
        },
        {
          path: 'tx',
          name: 'tx',
          component: () => import('../views/TxView.vue'),
          meta: { title: '交易查询' },
        },
        {
          path: 'transfers',
          name: 'transfers',
          component: () => import('../views/TransfersView.vue'),
          meta: { title: '转账记录' },
        },
        {
          path: 'transfers/send',
          name: 'transfers-send',
          component: () => import('../views/SendTransferView.vue'),
          meta: { title: '发起转账' },
        },
        {
          path: 'receivers',
          name: 'receivers',
          component: () => import('../views/ReceiversView.vue'),
          meta: { title: '接收记录' },
        },
      ],
    },
    {
      path: '/login',
      name: 'login',
      component: () => import('../views/LoginView.vue'),
    },
    {
      path: '/:pathMatch(.*)*',
      redirect: '/',
    },
  ],
})

// 登录守卫：未登录跳转登录页，已登录访问登录页跳转首页
router.beforeEach((to) => {
  const auth = useAuthStore()
  if (to.meta.requiresAuth && !auth.token) {
    return { path: '/login', query: { redirect: to.fullPath } }
  }
  if (to.path === '/login' && auth.token) {
    return '/'
  }
})

export default router
