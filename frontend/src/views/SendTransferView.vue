<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Position, Lock } from '@element-plus/icons-vue'
import { nodeApi, transferApi, walletApi } from '../api'
import { truncate } from '../utils/format'

const router = useRouter()

const wallets = ref([])
const nodes = ref([])
const balance = ref('')
const balanceLoading = ref(false)
const sending = ref(false)

const form = reactive({
  walletId: null,
  nodeId: null,
  toMode: 'wallet', // wallet=从钱包选择, manual=手动输入
  toWalletId: null,
  toAddress: '',
  value: '',
})

const pwdDialog = reactive({ visible: false, password: '' })

const sender = computed(() => wallets.value.find((w) => w.id === form.walletId))
const receiver = computed(() => {
  if (form.toMode === 'wallet') {
    return wallets.value.find((w) => w.id === form.toWalletId)
  }
  return null
})
const toAddress = computed(() =>
  form.toMode === 'wallet' ? receiver.value?.address || '' : form.toAddress.trim()
)
const chain = computed(() => nodes.value.find((n) => n.id === form.nodeId))

async function load() {
  try {
    const [w, n] = await Promise.all([
      walletApi.list({ page: 1, pageSize: 100 }),
      nodeApi.list({ page: 1, pageSize: 100 }),
    ])
    wallets.value = w.items || []
    nodes.value = n.items || []
  } catch (err) {
    ElMessage.error(err.message)
  }
}

async function loadBalance() {
  balance.value = ''
  if (!form.walletId || !form.nodeId) return
  balanceLoading.value = true
  try {
    const data = await walletApi.balance(form.walletId, form.nodeId)
    balance.value = data.balance
  } catch {
    // 余额查询失败不阻断转账（如演示 endpoint），仅显示为空
    balance.value = ''
  } finally {
    balanceLoading.value = false
  }
}

function onSenderChange() {
  loadBalance()
}

function onNodeChange() {
  loadBalance()
}

function openConfirm() {
  if (!form.walletId) return ElMessage.warning('请选择发送者钱包')
  if (!form.nodeId) return ElMessage.warning('请选择链节点')
  if (!toAddress.value) return ElMessage.warning('请选择或输入接收地址')
  if (!form.value) return ElMessage.warning('请输入转账数量')
  pwdDialog.password = ''
  pwdDialog.visible = true
}

async function submit() {
  if (!pwdDialog.password) {
    ElMessage.warning('请输入钱包密码')
    return
  }
  sending.value = true
  try {
    const t = await transferApi.send({
      walletId: form.walletId,
      nodeId: form.nodeId,
      to: toAddress.value,
      value: form.value,
      password: pwdDialog.password,
    })
    pwdDialog.visible = false
    try {
      await ElMessageBox.alert(
        `交易哈希：${t.txHash}`,
        '转账已广播',
        { confirmButtonText: '复制哈希并查看记录', type: 'success' }
      )
      navigator.clipboard?.writeText(t.txHash).catch(() => {})
    } catch {
      // 用户关闭弹窗
    }
    router.push('/transfers')
  } catch (err) {
    ElMessage.error(err.message)
  } finally {
    sending.value = false
  }
}

onMounted(load)
</script>

<template>
  <el-card shadow="never">
    <template #header>
      <div class="header">
        <el-icon :size="18"><Position /></el-icon>
        <span>发起转账</span>
      </div>
    </template>

    <el-form label-width="110px" style="max-width: 640px">
      <el-form-item label="链节点" required>
        <el-select v-model="form.nodeId" placeholder="选择节点（决定链与 RPC）" style="width: 100%" @change="onNodeChange">
          <el-option v-for="n in nodes" :key="n.id" :value="n.id" :label="`${n.chainName}（chainId ${n.chainId}）`" />
        </el-select>
      </el-form-item>

      <el-form-item label="发送者钱包" required>
        <el-select v-model="form.walletId" placeholder="选择钱包" style="width: 100%" @change="onSenderChange">
          <el-option v-for="w in wallets" :key="w.id" :value="w.id" :label="`${w.name}（${truncate(w.address, 14)}）`" />
        </el-select>
        <div v-if="sender" class="balance">
          余额：
          <span v-loading="balanceLoading" class="balance-value">{{ balance || '—' }} ETH</span>
        </div>
      </el-form-item>

      <el-form-item label="接收者" required>
        <el-radio-group v-model="form.toMode">
          <el-radio-button value="wallet">从钱包选择</el-radio-button>
          <el-radio-button value="manual">手动输入地址</el-radio-button>
        </el-radio-group>
        <el-select
          v-if="form.toMode === 'wallet'"
          v-model="form.toWalletId"
          placeholder="选择接收钱包"
          style="width: 100%; margin-top: 8px"
        >
          <el-option v-for="w in wallets" :key="w.id" :value="w.id" :label="`${w.name}（${truncate(w.address, 14)}）`" />
        </el-select>
        <el-input
          v-else
          v-model="form.toAddress"
          placeholder="输入接收钱包地址（0x...）"
          clearable
          style="margin-top: 8px"
        />
      </el-form-item>

      <el-form-item label="数量" required>
        <el-input v-model="form.value" placeholder="如 0.001">
          <template #append>ETH</template>
        </el-input>
      </el-form-item>

      <el-form-item>
        <el-button type="primary" :icon="Position" @click="openConfirm">发送</el-button>
      </el-form-item>
    </el-form>
  </el-card>

  <el-dialog v-model="pwdDialog.visible" title="确认转账" width="460px">
    <el-alert type="warning" :closable="false" class="confirm-alert">
      <p>请确认以下转账信息：</p>
      <p>发送：{{ sender?.name }}（{{ truncate(sender?.address, 16) }}）</p>
      <p>接收：{{ truncate(toAddress, 20) }}</p>
      <p>数量：{{ form.value }} ETH　　链：{{ chain?.chainName }}</p>
    </el-alert>
    <el-form label-width="90px" style="margin-top: 12px">
      <el-form-item label="钱包密码">
        <el-input
          v-model="pwdDialog.password"
          type="password"
          show-password
          placeholder="输入发送者钱包 keystore 的解密密码"
          :prefix-icon="Lock"
          @keyup.enter="submit"
        />
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="pwdDialog.visible = false">取消</el-button>
      <el-button type="primary" :loading="sending" @click="submit">确认并发送</el-button>
    </template>
  </el-dialog>
</template>

<style scoped>
.header {
  display: flex;
  align-items: center;
  gap: 8px;
  font-weight: 600;
}

.balance {
  width: 100%;
  margin-top: 4px;
  font-size: 13px;
  color: #909399;
}

.balance-value {
  color: #303133;
  font-weight: 600;
}

.confirm-alert p {
  margin: 2px 0;
}
</style>
