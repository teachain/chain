<script setup>
import { computed, markRaw } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessageBox } from 'element-plus'
import { useAuthStore } from '../stores/auth'
import {
  ArrowDown, Coin, Collection, Connection, Document, Odometer, Position, Sort, User, Wallet,
} from '@element-plus/icons-vue'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()

const activeMenu = computed(() => route.path)
const pageTitle = computed(() => route.meta.title || '')

const menus = [
  { path: '/dashboard', label: '仪表盘', icon: markRaw(Odometer) },
  { path: '/users', label: '用户管理', icon: markRaw(User) },
  { path: '/wallets', label: '钱包管理', icon: markRaw(Wallet) },
  { path: '/nodes', label: '节点管理', icon: markRaw(Connection) },
  { path: '/balance', label: '余额查询', icon: markRaw(Coin) },
  { path: '/tx', label: '交易查询', icon: markRaw(Document) },
  { path: '/transfers/send', label: '发起转账', icon: markRaw(Position) },
  { path: '/transfers', label: '转账记录', icon: markRaw(Sort) },
  { path: '/receivers', label: '接收记录', icon: markRaw(Collection) },
]

async function logout() {
  try {
    await ElMessageBox.confirm('确定退出登录吗？', '提示', { type: 'warning' })
  } catch {
    return
  }
  auth.logout()
  router.push('/login')
}
</script>

<template>
  <el-container class="admin-layout">
    <el-aside width="220px" class="aside">
      <div class="logo">
        <el-icon :size="22"><Coin /></el-icon>
        <span>chain 管理后台</span>
      </div>
      <el-menu
        :default-active="activeMenu"
        router
        background-color="#001529"
        text-color="#a6adb4"
        active-text-color="#ffffff"
        class="menu"
      >
        <el-menu-item v-for="m in menus" :key="m.path" :index="m.path">
          <el-icon><component :is="m.icon" /></el-icon>
          <span>{{ m.label }}</span>
        </el-menu-item>
      </el-menu>
    </el-aside>

    <el-container>
      <el-header class="header">
        <div class="header-title">{{ pageTitle }}</div>
        <el-dropdown @command="(cmd) => cmd === 'logout' && logout()">
          <span class="header-user">
            <el-icon><User /></el-icon>
            {{ auth.user?.username || '未登录' }}
            <el-icon><ArrowDown /></el-icon>
          </span>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item command="logout">退出登录</el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </el-header>
      <el-main class="main">
        <RouterView />
      </el-main>
    </el-container>
  </el-container>
</template>

<style scoped>
.admin-layout {
  height: 100vh;
}

.aside {
  display: flex;
  flex-direction: column;
  background-color: #001529;
}

.logo {
  display: flex;
  align-items: center;
  gap: 8px;
  height: 60px;
  padding: 0 20px;
  color: #fff;
  font-size: 16px;
  font-weight: 600;
  white-space: nowrap;
}

.menu {
  flex: 1;
  border-right: none;
}

.menu :deep(.el-menu-item.is-active) {
  background-color: #409eff;
}

.header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  background: #fff;
  border-bottom: 1px solid #e4e7ed;
}

.header-title {
  font-size: 16px;
  font-weight: 600;
}

.header-user {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  cursor: pointer;
  color: #606266;
}

.main {
  overflow-y: auto;
}
</style>
