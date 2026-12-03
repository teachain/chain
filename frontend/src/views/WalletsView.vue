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
const form = reactive({ name: '', address: '', keystore: '' })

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
  form.name = ''
  form.address = ''
  form.keystore = ''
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
  if (!form.name || !form.address) {
    ElMessage.warning('请填写钱包名称和地址')
    return
  }
  try {
    if (dialog.mode === 'create') {
      await walletApi.create({ ...form })
      ElMessage.success('创建成功')
    } else {
      await walletApi.update(dialog.id, { ...form })
      ElMessage.success('更新成功')
    }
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

  <el-dialog v-model="dialog.visible" :title="dialog.mode === 'create' ? '新建钱包' : '编辑钱包'" width="560px">
    <el-form label-width="90px">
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
      <el-button type="primary" @click="submit">确定</el-button>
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
