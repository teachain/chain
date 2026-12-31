<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { Search, CopyDocument, Coin } from '@element-plus/icons-vue'
import { chainApi, nodeApi, walletApi } from '../api'
import { truncate } from '../utils/format'

const nodes = ref([])
const wallets = ref([])
const querying = ref(false)
const result = ref(null) // { address, balance }

const form = reactive({
  nodeId: null,
  mode: 'wallet', // wallet=从钱包选择, manual=手动输入
  walletId: null,
  address: '',
})

const address = computed(() =>
  form.mode === 'wallet' ? wallets.value.find((w) => w.id === form.walletId)?.address || '' : form.address.trim()
)
const walletName = computed(() => wallets.value.find((w) => w.id === form.walletId)?.name || '')

async function load() {
  try {
    const [n, w] = await Promise.all([
      nodeApi.list({ page: 1, pageSize: 100 }),
      walletApi.list({ page: 1, pageSize: 100 }),
    ])
    nodes.value = n.items || []
    wallets.value = w.items || []
  } catch (err) {
    ElMessage.error(err.message)
  }
}

async function query() {
  if (!form.nodeId) return ElMessage.warning('请选择节点')
  if (!address.value) return ElMessage.warning('请选择或输入钱包地址')
  querying.value = true
  result.value = null
  try {
    result.value = await chainApi.balance(address.value, form.nodeId)
  } catch (err) {
    ElMessage.error(err.message)
  } finally {
    querying.value = false
  }
}

function copyText(text) {
  navigator.clipboard?.writeText(text).then(
    () => ElMessage.success('已复制'),
    () => ElMessage.error('复制失败')
  )
}

onMounted(load)
</script>

<template>
  <el-card shadow="never">
    <template #header>
      <div class="header">
        <el-icon :size="18"><Coin /></el-icon>
        <span>余额查询</span>
      </div>
    </template>

    <el-form label-width="110px" style="max-width: 640px">
      <el-form-item label="节点" required>
        <el-select v-model="form.nodeId" placeholder="选择节点（决定链与 RPC）" style="width: 100%">
          <el-option v-for="n in nodes" :key="n.id" :value="n.id" :label="`${n.chainName}（chainId ${n.chainId}）`" />
        </el-select>
      </el-form-item>

      <el-form-item label="钱包地址" required>
        <el-radio-group v-model="form.mode">
          <el-radio-button value="wallet">从钱包选择</el-radio-button>
          <el-radio-button value="manual">手动输入地址</el-radio-button>
        </el-radio-group>
        <el-select
          v-if="form.mode === 'wallet'"
          v-model="form.walletId"
          placeholder="选择钱包"
          style="width: 100%; margin-top: 8px"
        >
          <el-option v-for="w in wallets" :key="w.id" :value="w.id" :label="`${w.name}（${truncate(w.address, 14)}）`" />
        </el-select>
        <el-input
          v-else
          v-model="form.address"
          placeholder="输入钱包地址（0x...），可查询任意地址"
          clearable
          style="margin-top: 8px"
          @keyup.enter="query"
        />
      </el-form-item>

      <el-form-item>
        <el-button type="primary" :icon="Search" :loading="querying" @click="query">查询</el-button>
      </el-form-item>
    </el-form>

    <el-result
      v-if="result"
      :icon="null"
      class="result"
    >
      <template #title>
        <div class="result-balance">
          {{ result.balance }}
          <span class="unit">ETH</span>
        </div>
      </template>
      <template #sub-title>
        <div class="result-address">
          {{ result.address }}
          <el-button link type="primary" :icon="CopyDocument" @click="copyText(result.address)">复制</el-button>
        </div>
        <div v-if="form.mode === 'wallet' && walletName" class="result-name">钱包：{{ walletName }}</div>
      </template>
    </el-result>
  </el-card>
</template>

<style scoped>
.header {
  display: flex;
  align-items: center;
  gap: 8px;
  font-weight: 600;
}

.result {
  padding: 12px 0;
}

.result-balance {
  font-size: 40px;
  font-weight: 700;
  color: #303133;
}

.unit {
  font-size: 16px;
  font-weight: 500;
  color: #909399;
  margin-left: 4px;
}

.result-address {
  display: flex;
  align-items: center;
  gap: 4px;
  font-family: monospace;
  font-size: 13px;
  color: #606266;
}

.result-name {
  margin-top: 4px;
  color: #909399;
}
</style>
