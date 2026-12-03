import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '../stores/auth'

import AdminLayout from '../components/AdminLayout.vue'
import LoginView from '../views/LoginView.vue'
import DashboardView from '../views/DashboardView.vue'
import UsersView from '../views/UsersView.vue'
import WalletsView from '../views/WalletsView.vue'
import NodesView from '../views/NodesView.vue'
import BalanceView from '../views/BalanceView.vue'
import TxView from '../views/TxView.vue'
import TransfersView from '../views/TransfersView.vue'
import SendTransferView from '../views/SendTransferView.vue'
import ReceiversView from '../views/ReceiversView.vue'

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
          component: DashboardView,
          meta: { title: '仪表盘' },
        },
        {
          path: 'users',
          name: 'users',
          component: UsersView,
          meta: { title: '用户管理' },
        },
        {
          path: 'wallets',
          name: 'wallets',
          component: WalletsView,
          meta: { title: '钱包管理' },
        },
        {
          path: 'nodes',
          name: 'nodes',
          component: NodesView,
          meta: { title: '节点管理' },
        },
        {
          path: 'balance',
          name: 'balance',
          component: BalanceView,
          meta: { title: '余额查询' },
        },
        {
          path: 'tx',
          name: 'tx',
          component: TxView,
          meta: { title: '交易查询' },
        },
        {
          path: 'transfers',
          name: 'transfers',
          component: TransfersView,
          meta: { title: '转账记录' },
        },
        {
          path: 'transfers/send',
          name: 'transfers-send',
          component: SendTransferView,
          meta: { title: '发起转账' },
        },
        {
          path: 'receivers',
          name: 'receivers',
          component: ReceiversView,
          meta: { title: '接收记录' },
        },
      ],
    },
    {
      path: '/login',
      name: 'login',
      component: LoginView,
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
