<script setup>
import { onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { transferApi } from '../api'
import { formatDateTime } from '../utils/format'

const loading = ref(false)
const rows = ref([])
const total = ref(0)
const query = reactive({ page: 1, pageSize: 10, keyword: '' })

async function load() {
  loading.value = true
  try {
    const data = await transferApi.list({ ...query })
    rows.value = data.items || []
    total.value = data.total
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

onMounted(load)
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
      <el-table-column prop="id" label="ID" width="70" />
      <el-table-column prop="from" label="From" min-width="240" show-overflow-tooltip />
      <el-table-column prop="to" label="To" min-width="240" show-overflow-tooltip />
      <el-table-column prop="value" label="数量（wei）" min-width="180" show-overflow-tooltip />
      <el-table-column prop="chainName" label="链名称" min-width="130" />
      <el-table-column label="交易哈希" min-width="200" show-overflow-tooltip>
        <template #default="{ row }">
          <span v-if="row.txHash" class="txhash">{{ truncate(row.txHash, 20) }}</span>
          <span v-else class="txhash-none">—</span>
        </template>
      </el-table-column>
      <el-table-column label="创建时间" min-width="170">
        <template #default="{ row }">{{ formatDateTime(row.createdAt) }}</template>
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

.txhash {
  font-family: monospace;
  font-size: 12px;
}

.txhash-none {
  color: #c0c4cc;
}
</style>
