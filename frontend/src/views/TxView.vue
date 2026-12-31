<script setup>
import { onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { Search, CopyDocument, Document } from '@element-plus/icons-vue'
import { chainApi, nodeApi } from '../api'

const nodes = ref([])
const querying = ref(false)
const result = ref(null)

const form = reactive({ nodeId: null, hash: '' })

async function load() {
  try {
    const n = await nodeApi.list({ page: 1, pageSize: 100 })
    nodes.value = n.items || []
  } catch (err) {
    ElMessage.error(err.message)
  }
}

async function query() {
  if (!form.nodeId) return ElMessage.warning('请选择节点')
  if (!form.hash.trim()) return ElMessage.warning('请输入交易哈希')
  querying.value = true
  result.value = null
  try {
    result.value = await chainApi.tx(form.hash.trim(), form.nodeId)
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

function statusTag(status) {
  return { 成功: 'success', 失败: 'danger', 待确认: 'warning' }[status] || 'info'
}

onMounted(load)
</script>

<template>
  <el-card shadow="never">
    <template #header>
      <div class="header">
        <el-icon :size="18"><Document /></el-icon>
        <span>交易查询</span>
      </div>
    </template>

    <el-form label-width="100px" style="max-width: 680px">
      <el-form-item label="节点" required>
        <el-select v-model="form.nodeId" placeholder="选择节点（决定链与 RPC）" style="width: 100%">
          <el-option v-for="n in nodes" :key="n.id" :value="n.id" :label="`${n.chainName}（chainId ${n.chainId}）`" />
        </el-select>
      </el-form-item>

      <el-form-item label="交易哈希" required>
        <el-input
          v-model="form.hash"
          placeholder="输入交易哈希（0x 开头的 64 位十六进制）"
          clearable
          style="font-family: monospace"
          @keyup.enter="query"
        />
      </el-form-item>

      <el-form-item>
        <el-button type="primary" :icon="Search" :loading="querying" @click="query">查询</el-button>
      </el-form-item>
    </el-form>

    <el-descriptions
      v-if="result"
      :column="1"
      border
      title="交易详情"
      style="max-width: 680px; margin-top: 8px"
    >
      <el-descriptions-item label="状态">
        <el-tag :type="statusTag(result.status)">{{ result.status }}</el-tag>
      </el-descriptions-item>
      <el-descriptions-item label="交易哈希">
        <span class="mono">{{ result.hash }}</span>
        <el-button link type="primary" :icon="CopyDocument" @click="copyText(result.hash)" />
      </el-descriptions-item>
      <el-descriptions-item label="区块">
        {{ result.blockNumber || '待确认' }}
      </el-descriptions-item>
      <el-descriptions-item label="发送者">
        <span class="mono">{{ result.from || '—' }}</span>
        <el-button v-if="result.from" link type="primary" :icon="CopyDocument" @click="copyText(result.from)" />
      </el-descriptions-item>
      <el-descriptions-item label="接收者">
        <span class="mono">{{ result.to }}</span>
        <el-button
          v-if="!result.to.startsWith('（')"
          link
          type="primary"
          :icon="CopyDocument"
          @click="copyText(result.to)"
        />
      </el-descriptions-item>
      <el-descriptions-item label="数量">
        {{ result.value }} ETH
      </el-descriptions-item>
      <el-descriptions-item label="Nonce">
        {{ result.nonce }}
      </el-descriptions-item>
      <el-descriptions-item label="Gas 限制 / 已用">
        {{ result.gasLimit.toLocaleString() }} / {{ result.gasUsed ? result.gasUsed.toLocaleString() : '—' }}
      </el-descriptions-item>
      <el-descriptions-item label="Gas 价格">
        {{ result.gasPrice }} wei
      </el-descriptions-item>
    </el-descriptions>
  </el-card>
</template>

<style scoped>
.header {
  display: flex;
  align-items: center;
  gap: 8px;
  font-weight: 600;
}

.mono {
  font-family: monospace;
  font-size: 12px;
  word-break: break-all;
}
</style>
