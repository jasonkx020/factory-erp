<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { crmApi, useAuthStore } from '@erp/shared'
import TableOrCards from '../../components/mobile/TableOrCards.vue'
import type { MobileCardColumn } from '../../components/mobile/MobileDataCards.vue'
import { PageShell, FilterBar, ListPageLayout } from '../../components/layout'
import { UserSelect } from '../../components/select'
import CustomerDetailDrawer from './components/CustomerDetailDrawer.vue'

type Row = Record<string, unknown>

const props = withDefaults(defineProps<{
  /** locks / hides：列表预过滤；默认全部客户立户 */
  mode?: 'all' | 'locks' | 'hides'
}>(), {
  mode: 'all',
})

const customerCols: MobileCardColumn[] = [
  { prop: 'code', label: '编码', primary: true },
  { prop: 'name', label: '名称' },
  { prop: 'party_kind', label: '主体' },
  { prop: 'contact_name', label: '联系人' },
  { prop: 'mobile', label: '手机' },
  { prop: 'level', label: '等级' },
  { prop: 'status', label: '状态' },
  { prop: 'credit_limit', label: '信用额' },
  { prop: 'owner_user_id', label: '归属' },
]

const loading = ref(false)
const list = ref<Row[]>([])
const total = ref(0)
const pageNum = ref(1)
const pageSize = ref(50)
const filter = reactive({
  q: '',
  status: '',
  level: '',
  party_kind: '',
  owner_user_id: null as number | null,
  sea_only: false,
  mine_only: false,
  locked_only: false,
  hidden_only: false,
})
const auth = useAuthStore()
const drawerOpen = ref(false)
const drawerId = ref<number | null>(null)
const drawerTab = ref('profile')
const drawerParty = ref<'person' | 'enterprise'>('enterprise')

const title = props.mode === 'locks' ? '线索锁定' : props.mode === 'hides' ? '线索隐藏' : '客户档案'
const hint = props.mode === 'all'
  ? '立户并打开 360：档案、跟进、商机、订单与询价。可筛公海/我的客户；行内可冻结/拉黑/锁定。'
  : props.mode === 'locks'
    ? '仅显示已锁定客户；可在此解锁或打开详情。'
    : '仅显示已隐藏客户；可在此取消隐藏或打开详情。'

function statusLabel(status: unknown): string {
  const s = String(status || '')
  if (s === 'active') return '正常'
  if (s === 'frozen') return '冻结'
  if (s === 'blacklist') return '黑名单'
  if (s === 'inactive') return '停用'
  return s || '-'
}

function partyLabel(row: Row): string {
  return String(row.party_kind || '') === 'person' ? '个人' : '企业'
}

async function loadList() {
  loading.value = true
  try {
    const qs = new URLSearchParams()
    qs.set('page_num', String(pageNum.value))
    qs.set('page_size', String(pageSize.value))
    qs.set('tradable_only', '0')
    if (filter.q.trim()) qs.set('keyword', filter.q.trim())
    if (filter.status) qs.set('status', filter.status)
    if (filter.level) qs.set('level', filter.level)
    if (filter.party_kind) qs.set('party_kind', filter.party_kind)
    if (filter.mine_only && auth.user?.id) qs.set('owner_user_id', String(auth.user.id))
    else if (filter.owner_user_id) qs.set('owner_user_id', String(filter.owner_user_id))
    if (filter.sea_only) qs.set('is_public_sea', '1')
    if (props.mode === 'hides' || filter.hidden_only) qs.set('is_hidden', '1')
    if (props.mode === 'locks' || filter.locked_only) qs.set('is_locked', '1')
    const res = await crmApi.customers(qs.toString())
    if (res.code !== 1) {
      ElMessage.error(res.msg || '加载失败')
      list.value = []
      total.value = 0
      return
    }
    const data = res.data as { list?: Row[]; total?: number }
    list.value = data?.list || []
    total.value = data?.total ?? list.value.length
  } finally {
    loading.value = false
  }
}

function onSearch() {
  pageNum.value = 1
  void loadList()
}

function openCreate(party: 'person' | 'enterprise' = 'enterprise') {
  drawerId.value = null
  drawerTab.value = 'profile'
  drawerParty.value = party
  drawerOpen.value = true
}

function openEdit(row: Row, tab = 'profile') {
  drawerId.value = Number(row.id)
  drawerTab.value = tab
  drawerParty.value = String(row.party_kind || '') === 'person' ? 'person' : 'enterprise'
  drawerOpen.value = true
}

async function doStatus(row: Row, act: 'freeze' | 'unfreeze' | 'blacklist' | 'activate') {
  const id = Number(row.id)
  const map = {
    freeze: crmApi.freezeCustomer,
    unfreeze: crmApi.unfreezeCustomer,
    blacklist: crmApi.blacklistCustomer,
    activate: crmApi.activateCustomer,
  }
  const confirmMap: Record<string, string> = {
    freeze: '冻结后不可下单，确认？',
    unfreeze: '解冻并恢复可交易？',
    blacklist: '拉黑后不可下单，确认？',
    activate: '激活为可交易状态？',
  }
  await ElMessageBox.confirm(confirmMap[act], '确认')
  const res = await map[act](id)
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('状态已更新')
  await loadList()
}

async function doLock(row: Row) {
  const id = Number(row.id)
  const locked = !!row.is_locked
  await ElMessageBox.confirm(locked ? '解锁该客户？' : '锁定线索（禁止再分配）？', '确认')
  const res = locked ? await crmApi.unlockCustomer(id) : await crmApi.lockCustomer(id)
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success(locked ? '已解锁' : '已锁定')
  await loadList()
}

async function doHide(row: Row) {
  const id = Number(row.id)
  const hidden = !!row.is_hidden
  await ElMessageBox.confirm(hidden ? '取消隐藏？' : '隐藏该客户？', '确认')
  const res = hidden ? await crmApi.unhideCustomer(id) : await crmApi.hideCustomer(id)
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success(hidden ? '已取消隐藏' : '已隐藏')
  await loadList()
}

async function removeRow(row: Row) {
  await ElMessageBox.confirm('确认删除该客户？此操作不可恢复。', '提示', { type: 'warning' })
  const res = await crmApi.deleteCustomer(Number(row.id))
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('已删除')
  await loadList()
}

onMounted(loadList)
</script>

<template>
  <div class="panel" v-loading="loading">
    <PageShell :title="title" :hint="hint">
      <template v-if="mode === 'all'" #actions>
        <el-button @click="openCreate('person')">新建个人</el-button>
        <el-button type="primary" @click="openCreate('enterprise')">新建客户</el-button>
      </template>
    </PageShell>

    <ListPageLayout>
      <template #filter>
        <FilterBar>
          <el-input
            v-model="filter.q"
            clearable
            placeholder="名称/编码/手机/抬头/税号"
            style="width:220px"
            @keyup.enter="onSearch"
            @clear="onSearch"
          />
          <el-select v-model="filter.status" clearable placeholder="状态" style="width:110px" @change="onSearch">
            <el-option label="正常" value="active" />
            <el-option label="冻结" value="frozen" />
            <el-option label="黑名单" value="blacklist" />
            <el-option label="停用" value="inactive" />
          </el-select>
          <el-select v-model="filter.level" clearable placeholder="等级" style="width:90px" @change="onSearch">
            <el-option label="A" value="A" />
            <el-option label="B" value="B" />
            <el-option label="C" value="C" />
          </el-select>
          <el-select v-model="filter.party_kind" clearable placeholder="主体" style="width:100px" @change="onSearch">
            <el-option label="个人" value="person" />
            <el-option label="企业" value="enterprise" />
          </el-select>
          <UserSelect v-if="!filter.mine_only" v-model="filter.owner_user_id" clearable style="width:160px" @update:model-value="onSearch" />
          <span class="sea">
            <el-switch v-model="filter.mine_only" @change="onSearch" />
            <span class="muted">仅我的</span>
          </span>
          <span class="sea">
            <el-switch v-model="filter.sea_only" @change="onSearch" />
            <span class="muted">仅公海</span>
          </span>
          <span v-if="mode === 'all'" class="sea">
            <el-switch v-model="filter.locked_only" @change="onSearch" />
            <span class="muted">仅锁定</span>
          </span>
          <span v-if="mode === 'all'" class="sea">
            <el-switch v-model="filter.hidden_only" @change="onSearch" />
            <span class="muted">仅隐藏</span>
          </span>
          <span class="muted">共 {{ total }} 家</span>
          <template #actions>
            <el-button @click="loadList">刷新</el-button>
            <el-button v-if="mode === 'all'" type="primary" @click="openCreate('enterprise')">新建客户</el-button>
          </template>
        </FilterBar>
      </template>

      <TableOrCards :data="list" :loading="loading" :columns="customerCols">
        <el-table
          :data="list"
          border
          stripe
          size="small"
          @row-dblclick="(row: Row) => openEdit(row)"
        >
          <el-table-column prop="code" label="编码" width="120" />
          <el-table-column prop="name" label="名称" min-width="140" />
          <el-table-column label="主体" width="80">
            <template #default="{ row }">
              <el-tag
                size="small"
                :type="String(row.party_kind || '') === 'person' ? 'success' : 'primary'"
                effect="plain"
              >
                {{ partyLabel(row) }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="contact_name" label="联系人" width="100" />
          <el-table-column prop="mobile" label="手机" width="120" />
          <el-table-column prop="level" label="等级" width="70" />
          <el-table-column prop="credit_limit" label="信用额" width="90" />
          <el-table-column prop="owner_user_id" label="归属" width="80" />
          <el-table-column prop="protect_until" label="保护至" width="110" />
          <el-table-column label="状态" width="200">
            <template #default="{ row }">
              <el-tag
                size="small"
                :type="row.status === 'active' ? 'success' : row.status === 'frozen' ? 'warning' : 'danger'"
              >
                {{ statusLabel(row.status) }}
              </el-tag>
              <el-tag v-if="row.is_public_sea" size="small" type="warning">公海</el-tag>
              <el-tag v-if="row.is_locked" size="small" type="danger">锁定</el-tag>
              <el-tag v-if="row.is_hidden" size="small" type="info">隐藏</el-tag>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="320" fixed="right">
            <template #default="{ row }">
              <el-button link type="primary" @click="openEdit(row)">详情</el-button>
              <el-button v-if="row.status === 'active'" link type="warning" @click="doStatus(row, 'freeze')">冻结</el-button>
              <el-button v-if="row.status === 'frozen'" link type="success" @click="doStatus(row, 'unfreeze')">解冻</el-button>
              <el-button v-if="row.status === 'blacklist' || row.status === 'inactive'" link type="success" @click="doStatus(row, 'activate')">激活</el-button>
              <el-button v-if="row.status !== 'blacklist'" link type="danger" @click="doStatus(row, 'blacklist')">拉黑</el-button>
              <el-button link @click="doLock(row)">{{ row.is_locked ? '解锁' : '锁定' }}</el-button>
              <el-button link @click="doHide(row)">{{ row.is_hidden ? '取消隐藏' : '隐藏' }}</el-button>
              <el-button link type="danger" @click="removeRow(row)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>
        <template #field-party_kind="{ row }">{{ partyLabel(row) }}</template>
        <template #field-status="{ row }">{{ statusLabel(row.status) }}</template>
        <template #actions="{ row }">
          <el-button link type="primary" @click="openEdit(row)">详情</el-button>
          <el-button v-if="row.status === 'active'" link type="warning" @click="doStatus(row, 'freeze')">冻结</el-button>
          <el-button v-if="row.status === 'frozen'" link type="success" @click="doStatus(row, 'unfreeze')">解冻</el-button>
          <el-button v-if="row.status !== 'blacklist'" link type="danger" @click="doStatus(row, 'blacklist')">拉黑</el-button>
          <el-button link @click="doLock(row)">{{ row.is_locked ? '解锁' : '锁定' }}</el-button>
        </template>
      </TableOrCards>

      <template #pager>
        <el-pagination
          v-model:current-page="pageNum"
          v-model:page-size="pageSize"
          :total="total"
          :page-sizes="[20, 50, 100]"
          layout="total, sizes, prev, pager, next"
          small
          @current-change="loadList"
          @size-change="onSearch"
        />
      </template>
    </ListPageLayout>

    <CustomerDetailDrawer
      v-model="drawerOpen"
      :customer-id="drawerId"
      :default-party-kind="drawerParty"
      :initial-tab="drawerTab"
      @saved="loadList"
    />
  </div>
</template>

<style scoped>
.panel { display: flex; flex-direction: column; gap: 12px; min-width: 0; }
.muted { color: var(--muted); font-size: 13px; }
.sea { display: inline-flex; align-items: center; gap: 6px; }
</style>
