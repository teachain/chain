<script setup>
import { onMounted, onUnmounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { transferApi } from '../api'
import { formatDateTime, formatDuration } from '../utils/format'

const loading = ref(false)
const rows = ref([])
const total = ref(0)
const query = reactive({ page: 1, pageSize: 10, keyword: '' })

// 转账状态展示
const statusMap = {
  pending: { label: '待确认', type: 'warning' },
  confirmed: { label: '上链成功', type: 'success' },
  failed: { label: '上链失败', type: 'danger' },
  manual: { label: '手动记录', type: 'info' },
}

function statusOf(row) {
  return statusMap[row.status] || { label: '手动记录', type: 'info' }
}

let refreshTimer = null

async function load() {
  loading.value = true
  try {
    const data = await transferApi.list({ ...query })
    rows.value = data.items || []
    total.value = data.total

    // 存在待确认的转账时自动轮询刷新（服务端后台回填确认信息）
    clearTimeout(refreshTimer)
    if (rows.value.some((r) => r.status === 'pending')) {
      refreshTimer = setTimeout(load, 5000)
    }
  } catch (err) {
    ElMessage.error(err.message)
  } finally {
    loading.value = false
  }
}

function search() {
  query.page = 1
  load()
}

// 发起时间：链上转账取 sentAt，手动记录回退 createdAt
function sentTimeOf(row) {
  return row.sentAt || row.createdAt
}

onMounted(load)
onUnmounted(() => clearTimeout(refreshTimer))
</script>

<template>
  <el-card shadow="never">
    <div class="toolbar">
      <el-input
        v-model="query.keyword"
        placeholder="按 from/to/链名称 搜索"
        clearable
        style="width: 260px"
        @keyup.enter="search"
        @clear="search"
      />
      <el-button type="primary" @click="search">搜索</el-button>
    </div>

    <el-table v-loading="loading" :data="rows" stripe>
      <el-table-column prop="id" label="ID" width="60" />
      <el-table-column prop="from" label="From" min-width="200" show-overflow-tooltip />
      <el-table-column prop="to" label="To" min-width="200" show-overflow-tooltip />
      <el-table-column label="数量（wei）" min-width="160" show-overflow-tooltip>
        <template #default="{ row }">{{ row.value }}</template>
      </el-table-column>
      <el-table-column prop="chainName" label="链名称" min-width="110" />
      <el-table-column label="状态" width="90">
        <template #default="{ row }">
          <el-tag :type="statusOf(row).type" size="small">{{ statusOf(row).label }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="交易哈希" min-width="170" show-overflow-tooltip>
        <template #default="{ row }">
          <span v-if="row.txHash" class="mono">{{ truncate(row.txHash, 18) }}</span>
          <span v-else class="none">—</span>
        </template>
      </el-table-column>
      <el-table-column label="发起时间" min-width="165">
        <template #default="{ row }">{{ formatDateTime(sentTimeOf(row)) }}</template>
      </el-table-column>
      <el-table-column label="上链时间" min-width="165">
        <template #default="{ row }">{{ formatDateTime(row.confirmedAt) }}</template>
      </el-table-column>
      <el-table-column label="确认耗时" min-width="100">
        <template #default="{ row }">
          <span :class="{ dur: row.status === 'confirmed' }">{{ formatDuration(row.confirmSeconds) }}</span>
        </template>
      </el-table-column>
    </el-table>

    <div class="pager">
      <el-pagination
        v-model:current-page="query.page"
        v-model:page-size="query.pageSize"
        :total="total"
        :page-sizes="[10, 20, 50]"
        layout="total, sizes, prev, pager, next"
        @current-change="load"
        @size-change="search"
      />
    </div>
  </el-card>
</template>

<style scoped>
.toolbar {
  display: flex;
  gap: 8px;
  margin-bottom: 16px;
}

.pager {
  display: flex;
  justify-content: flex-end;
  margin-top: 16px;
}

.mono {
  font-family: monospace;
  font-size: 12px;
}

.none {
  color: #c0c4cc;
}

.dur {
  font-weight: 600;
  color: #67c23a;
}
</style>
