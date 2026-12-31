<script setup>
import { markRaw, onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { statsApi } from '../api'
import { Collection, Connection, Odometer, Sort, User, Wallet } from '@element-plus/icons-vue'

const stats = ref({ users: 0, wallets: 0, nodes: 0, transfers: 0, receivers: 0 })

const cards = [
  { key: 'users', label: '用户数', icon: markRaw(User), color: '#409eff' },
  { key: 'wallets', label: '钱包数', icon: markRaw(Wallet), color: '#67c23a' },
  { key: 'nodes', label: '节点数', icon: markRaw(Connection), color: '#e6a23c' },
  { key: 'transfers', label: '转账记录', icon: markRaw(Sort), color: '#f56c6c' },
  { key: 'receivers', label: '接收记录', icon: markRaw(Collection), color: '#909399' },
]

onMounted(async () => {
  try {
    stats.value = await statsApi.get()
  } catch (err) {
    ElMessage.error(err.message)
  }
})
</script>

<template>
  <div>
    <el-row :gutter="16">
      <el-col v-for="card in cards" :key="card.key" :md="8" :sm="12" :xs="24" class="stat-col">
        <el-card shadow="hover">
          <div class="stat">
            <el-icon :size="40" :color="card.color"><component :is="card.icon" /></el-icon>
            <div>
              <div class="stat-value">{{ stats[card.key] }}</div>
              <div class="stat-label">{{ card.label }}</div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<style scoped>
.stat-col {
  margin-bottom: 16px;
}

.stat {
  display: flex;
  align-items: center;
  gap: 16px;
}

.stat-value {
  font-size: 28px;
  font-weight: 700;
  line-height: 1.2;
}

.stat-label {
  font-size: 13px;
  color: #909399;
}
</style>
