<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { platformApi, type PlatformTenant } from '@erp/shared'
import { ElMessage, ElMessageBox } from 'element-plus'

const loading = ref(false)
const list = ref<PlatformTenant[]>([])
const createVisible = ref(false)
const editVisible = ref(false)
const editing = ref<PlatformTenant | null>(null)

const createForm = reactive({
  code: '',
  name: '',
  plan: 'lean',
  owner_login: 'admin',
  owner_password: 'admin123',
  seat_limit: 50,
  billing_cycle: 'monthly',
  expires_at: '',
  seed_demo: true,
  remark: '',
})

const editForm = reactive({
  name: '',
  plan: 'lean',
  remark: '',
  seat_limit: 50,
  billing_cycle: 'monthly',
  expires_at: '',
  auto_suspend: 1,
})

async function load() {
  loading.value = true
  try {
    const r = await platformApi.listTenants()
    if (r.code !== 1) {
      ElMessage.error(r.msg || '加载失败')
      return
    }
    list.value = r.data?.list || []
  } finally {
    loading.value = false
  }
}

async function onCreate() {
  const r = await platformApi.createTenant({ ...createForm })
  if (r.code !== 1) {
    ElMessage.error(r.msg || '开通失败')
    return
  }
  ElMessage.success('租户已开通')
  createVisible.value = false
  await load()
}

function openEdit(row: PlatformTenant) {
  editing.value = row
  editForm.name = row.name
  editForm.plan = row.plan || 'lean'
  editForm.remark = row.remark || ''
  editForm.seat_limit = row.seat_limit || 50
  editForm.billing_cycle = row.billing_cycle || 'monthly'
  editForm.expires_at = row.expires_at || ''
  editForm.auto_suspend = row.auto_suspend ?? 1
  editVisible.value = true
}

async function onSaveEdit() {
  if (!editing.value) return
  const r = await platformApi.updateTenant(editing.value.id, { ...editForm })
  if (r.code !== 1) {
    ElMessage.error(r.msg || '保存失败')
    return
  }
  ElMessage.success('已保存')
  editVisible.value = false
  await load()
}

async function renew(row: PlatformTenant, months: number) {
  const r = await platformApi.renewTenant(row.id, { months })
  if (r.code !== 1) {
    ElMessage.error(r.msg || '续期失败')
    return
  }
  ElMessage.success(`已续期 ${months} 个月`)
  await load()
}

async function toggleStatus(row: PlatformTenant) {
  const next = row.status === 'active' ? 'suspend' : 'activate'
  await ElMessageBox.confirm(
    next === 'suspend' ? `停用租户 ${row.code}？` : `启用租户 ${row.code}？`,
    '确认',
  )
  const r =
    next === 'suspend'
      ? await platformApi.suspendTenant(row.id)
      : await platformApi.activateTenant(row.id)
  if (r.code !== 1) {
    ElMessage.error(r.msg || '操作失败')
    return
  }
  ElMessage.success('已更新状态')
  await load()
}

onMounted(load)
</script>

<template>
  <div v-loading="loading">
    <div class="head">
      <div>
        <h2>租户列表</h2>
        <p class="hint">订阅台账：套餐 / 席位 / 到期 / 续期 · 不接支付</p>
      </div>
      <el-button type="primary" @click="createVisible = true">开通租户</el-button>
    </div>

    <el-table :data="list" stripe border>
      <el-table-column prop="id" label="ID" width="64" />
      <el-table-column prop="code" label="编码" width="120" />
      <el-table-column prop="name" label="名称" min-width="140" />
      <el-table-column prop="plan" label="套餐" width="80" />
      <el-table-column prop="status" label="状态" width="100" />
      <el-table-column prop="seat_limit" label="席位" width="72" />
      <el-table-column prop="billing_cycle" label="周期" width="90" />
      <el-table-column prop="expires_at" label="到期" min-width="150" />
      <el-table-column label="操作" width="280" fixed="right">
        <template #default="{ row }">
          <el-button link type="primary" @click="openEdit(row)">编辑</el-button>
          <el-button link @click="renew(row, 1)">续期1月</el-button>
          <el-button link @click="renew(row, 12)">续期1年</el-button>
          <el-button link type="warning" @click="toggleStatus(row)">
            {{ row.status === 'active' ? '停用' : '启用' }}
          </el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog v-model="createVisible" title="开通租户" width="480px">
      <el-form label-width="100px">
        <el-form-item label="编码" required><el-input v-model="createForm.code" placeholder="plant_a" /></el-form-item>
        <el-form-item label="名称" required><el-input v-model="createForm.name" /></el-form-item>
        <el-form-item label="套餐">
          <el-select v-model="createForm.plan" style="width:100%">
            <el-option label="lean（小厂）" value="lean" />
            <el-option label="full" value="full" />
          </el-select>
        </el-form-item>
        <el-form-item label="业主账号"><el-input v-model="createForm.owner_login" /></el-form-item>
        <el-form-item label="业主密码"><el-input v-model="createForm.owner_password" type="password" show-password /></el-form-item>
        <el-form-item label="席位"><el-input-number v-model="createForm.seat_limit" :min="1" :max="5000" /></el-form-item>
        <el-form-item label="计费周期">
          <el-select v-model="createForm.billing_cycle" style="width:100%">
            <el-option label="月付" value="monthly" />
            <el-option label="年付" value="yearly" />
            <el-option label="人工" value="manual" />
          </el-select>
        </el-form-item>
        <el-form-item label="到期日"><el-input v-model="createForm.expires_at" placeholder="可选 YYYY-MM-DD，空=不过期" /></el-form-item>
        <el-form-item label="演示种子"><el-switch v-model="createForm.seed_demo" /></el-form-item>
        <el-form-item label="备注"><el-input v-model="createForm.remark" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="createVisible = false">取消</el-button>
        <el-button type="primary" @click="onCreate">开通</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="editVisible" title="编辑订阅" width="480px">
      <el-form label-width="100px">
        <el-form-item label="名称"><el-input v-model="editForm.name" /></el-form-item>
        <el-form-item label="套餐">
          <el-select v-model="editForm.plan" style="width:100%">
            <el-option label="lean" value="lean" />
            <el-option label="full" value="full" />
          </el-select>
        </el-form-item>
        <el-form-item label="席位"><el-input-number v-model="editForm.seat_limit" :min="1" :max="5000" /></el-form-item>
        <el-form-item label="计费周期">
          <el-select v-model="editForm.billing_cycle" style="width:100%">
            <el-option label="monthly" value="monthly" />
            <el-option label="yearly" value="yearly" />
            <el-option label="manual" value="manual" />
          </el-select>
        </el-form-item>
        <el-form-item label="到期日"><el-input v-model="editForm.expires_at" placeholder="空=不过期" /></el-form-item>
        <el-form-item label="到期停用">
          <el-switch v-model="editForm.auto_suspend" :active-value="1" :inactive-value="0" />
        </el-form-item>
        <el-form-item label="备注"><el-input v-model="editForm.remark" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="editVisible = false">取消</el-button>
        <el-button type="primary" @click="onSaveEdit">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.head {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 16px;
  gap: 12px;
}
h2 {
  margin: 0 0 4px;
  font-size: 20px;
  color: #1a2b34;
}
.hint {
  margin: 0;
  font-size: 13px;
  color: #6b7c86;
}
</style>
