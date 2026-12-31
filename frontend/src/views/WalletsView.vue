<script setup>
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { walletApi } from '../api'
import { formatDateTime, truncate } from '../utils/format'

const loading = ref(false)
const rows = ref([])
const total = ref(0)
const query = reactive({ page: 1, pageSize: 10, keyword: '' })

const dialog = reactive({ visible: false, mode: 'create', id: null })
const createTab = ref('generate') // generate=生成新钱包, import=导入 keystore, privateKey=导入私钥
const generating = ref(false)
const importing = ref(false)
const form = reactive({
  name: '',
  // 生成 / 导入私钥
  password: '',
  confirmPassword: '',
  // 导入 / 编辑
  address: '',
  keystore: '',
  // 导入私钥
  privateKey: '',
})

async function load() {
  loading.value = true
  try {
    const data = await walletApi.list({ ...query })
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

function openCreate() {
  dialog.mode = 'create'
  dialog.id = null
  createTab.value = 'generate'
  form.name = ''
  form.password = ''
  form.confirmPassword = ''
  form.address = ''
  form.keystore = ''
  form.privateKey = ''
  dialog.visible = true
}

function openEdit(row) {
  dialog.mode = 'edit'
  dialog.id = row.id
  form.name = row.name
  form.address = row.address
  form.keystore = row.keystore || ''
  dialog.visible = true
}

async function submit() {
  if (dialog.mode === 'edit') {
    if (!form.name || !form.address) {
      ElMessage.warning('请填写钱包名称和地址')
      return
    }
    try {
      await walletApi.update(dialog.id, { ...form })
      ElMessage.success('更新成功')
      dialog.visible = false
      await load()
    } catch (err) {
      ElMessage.error(err.message)
    }
    return
  }

  if (createTab.value === 'generate') {
    if (!form.name) return ElMessage.warning('请输入钱包名称')
    if (form.password.length < 8) return ElMessage.warning('密码长度至少 8 位')
    if (form.password !== form.confirmPassword) return ElMessage.warning('两次输入的密码不一致')
    generating.value = true
    try {
      const w = await walletApi.generate({ name: form.name, password: form.password })
      dialog.visible = false
      await load()
      try {
        await ElMessageBox.confirm(
          `钱包地址：${w.address}\n请牢记钱包密码，丢失后无法找回私钥。`,
          '钱包创建成功',
          { confirmButtonText: '复制地址', cancelButtonText: '关闭', type: 'success' }
        )
        navigator.clipboard?.writeText(w.address).catch(() => {})
        ElMessage.success('地址已复制')
      } catch {
        // 用户关闭弹窗
      }
    } catch (err) {
      ElMessage.error(err.message)
    } finally {
      generating.value = false
    }
    return
  }

  // 导入私钥
  if (createTab.value === 'privateKey') {
    if (!form.name) return ElMessage.warning('请输入钱包名称')
    if (!form.privateKey.trim()) return ElMessage.warning('请输入私钥')
    if (form.password.length < 8) return ElMessage.warning('密码长度至少 8 位')
    if (form.password !== form.confirmPassword) return ElMessage.warning('两次输入的密码不一致')
    importing.value = true
    try {
      const w = await walletApi.importPrivateKey({
        name: form.name,
        privateKey: form.privateKey.trim(),
        password: form.password,
      })
      dialog.visible = false
      await load()
      try {
        await ElMessageBox.confirm(
          `钱包地址：${w.address}\n请牢记钱包密码，丢失后无法使用该钱包转账。`,
          '钱包导入成功',
          { confirmButtonText: '复制地址', cancelButtonText: '关闭', type: 'success' }
        )
        navigator.clipboard?.writeText(w.address).catch(() => {})
        ElMessage.success('地址已复制')
      } catch {
        // 用户关闭弹窗
      }
    } catch (err) {
      ElMessage.error(err.message)
    } finally {
      importing.value = false
    }
    return
  }

  // 导入 keystore
  if (!form.name || !form.address || !form.keystore) {
    ElMessage.warning('请完整填写名称、地址和 keystore 内容')
    return
  }
  try {
    await walletApi.create({ name: form.name, address: form.address, keystore: form.keystore })
    ElMessage.success('导入成功')
    dialog.visible = false
    await load()
  } catch (err) {
    ElMessage.error(err.message)
  }
}

async function remove(row) {
  try {
    await ElMessageBox.confirm(`确定删除钱包「${row.name}」吗？`, '删除确认', { type: 'warning' })
  } catch {
    return
  }
  try {
    await walletApi.remove(row.id)
    ElMessage.success('删除成功')
    await load()
  } catch (err) {
    ElMessage.error(err.message)
  }
}

onMounted(load)
</script>

<template>
  <el-card shadow="never">
    <div class="toolbar">
      <el-input
        v-model="query.keyword"
        placeholder="按名称或地址搜索"
        clearable
        style="width: 240px"
        @keyup.enter="search"
        @clear="search"
      />
      <el-button type="primary" @click="search">搜索</el-button>
      <div class="spacer" />
      <el-button type="primary" @click="openCreate">新建钱包</el-button>
    </div>

    <el-table v-loading="loading" :data="rows" stripe>
      <el-table-column prop="id" label="ID" width="70" />
      <el-table-column prop="name" label="钱包名称" min-width="130" />
      <el-table-column prop="address" label="钱包地址" min-width="240" show-overflow-tooltip />
      <el-table-column label="Keystore" min-width="180">
        <template #default="{ row }">{{ truncate(row.keystore) }}</template>
      </el-table-column>
      <el-table-column label="创建时间" min-width="170">
        <template #default="{ row }">{{ formatDateTime(row.createdAt) }}</template>
      </el-table-column>
      <el-table-column label="更新时间" min-width="170">
        <template #default="{ row }">{{ formatDateTime(row.updatedAt) }}</template>
      </el-table-column>
      <el-table-column label="操作" width="140" fixed="right">
        <template #default="{ row }">
          <el-button link type="primary" @click="openEdit(row)">编辑</el-button>
          <el-button link type="danger" @click="remove(row)">删除</el-button>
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

  <el-dialog
    v-model="dialog.visible"
    :title="dialog.mode === 'edit' ? '编辑钱包' : '新建钱包'"
    width="560px"
  >
    <el-tabs v-if="dialog.mode === 'create'" v-model="createTab">
      <el-tab-pane label="生成新钱包" name="generate">
        <el-form label-width="90px">
          <el-form-item label="钱包名称">
            <el-input v-model="form.name" placeholder="请输入钱包名称" />
          </el-form-item>
          <el-form-item label="密码">
            <el-input
              v-model="form.password"
              type="password"
              show-password
              placeholder="至少 8 位，用于加密 keystore"
            />
          </el-form-item>
          <el-form-item label="确认密码">
            <el-input
              v-model="form.confirmPassword"
              type="password"
              show-password
              placeholder="再次输入密码"
              @keyup.enter="submit"
            />
          </el-form-item>
          <el-alert
            type="info"
            :closable="false"
            title="将随机生成 Ethereum 私钥，用密码加密为 keystore 保存。密码丢失将无法导出私钥，请务必牢记。"
          />
        </el-form>
      </el-tab-pane>

      <el-tab-pane label="导入 Keystore" name="import">
        <el-form label-width="90px">
          <el-form-item label="钱包名称">
            <el-input v-model="form.name" placeholder="请输入钱包名称" />
          </el-form-item>
          <el-form-item label="钱包地址">
            <el-input v-model="form.address" placeholder="请输入钱包地址（0x...）" />
          </el-form-item>
          <el-form-item label="Keystore">
            <el-input v-model="form.keystore" type="textarea" :rows="6" placeholder="请输入 keystore 内容（JSON）" />
          </el-form-item>
        </el-form>
      </el-tab-pane>

      <el-tab-pane label="导入私钥" name="privateKey">
        <el-form label-width="90px">
          <el-form-item label="钱包名称">
            <el-input v-model="form.name" placeholder="请输入钱包名称" />
          </el-form-item>
          <el-form-item label="私钥">
            <el-input
              v-model="form.privateKey"
              type="password"
              show-password
              placeholder="64 位十六进制字符串，可带 0x 前缀"
            />
          </el-form-item>
          <el-form-item label="密码">
            <el-input
              v-model="form.password"
              type="password"
              show-password
              placeholder="至少 8 位，用于加密 keystore"
            />
          </el-form-item>
          <el-form-item label="确认密码">
            <el-input
              v-model="form.confirmPassword"
              type="password"
              show-password
              placeholder="再次输入密码"
              @keyup.enter="submit"
            />
          </el-form-item>
          <el-alert
            type="warning"
            :closable="false"
            title="私钥将用密码加密为 keystore 存储，不会明文保存；地址由私钥自动推导。密码丢失将无法使用该钱包转账，请务必牢记。"
          />
        </el-form>
      </el-tab-pane>
    </el-tabs>

    <el-form v-else label-width="90px">
      <el-form-item label="钱包名称">
        <el-input v-model="form.name" placeholder="请输入钱包名称" />
      </el-form-item>
      <el-form-item label="钱包地址">
        <el-input v-model="form.address" placeholder="请输入钱包地址" />
      </el-form-item>
      <el-form-item label="Keystore">
        <el-input v-model="form.keystore" type="textarea" :rows="6" placeholder="请输入 keystore 内容（JSON）" />
      </el-form-item>
    </el-form>

    <template #footer>
      <el-button @click="dialog.visible = false">取消</el-button>
      <el-button
        v-if="dialog.mode === 'create' && createTab === 'generate'"
        type="primary"
        :loading="generating"
        @click="submit"
      >
        生成钱包
      </el-button>
      <el-button
        v-else-if="dialog.mode === 'create' && createTab === 'privateKey'"
        type="primary"
        :loading="importing"
        @click="submit"
      >
        导入钱包
      </el-button>
      <el-button v-else type="primary" @click="submit">确定</el-button>
    </template>
  </el-dialog>
</template>

<style scoped>
.toolbar {
  display: flex;
  gap: 8px;
  margin-bottom: 16px;
}

.spacer {
  flex: 1;
}

.pager {
  display: flex;
  justify-content: flex-end;
  margin-top: 16px;
}
</style>
