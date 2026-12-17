<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch, type StyleValue } from 'vue'
import { crmApi, useAuthStore } from '@erp/shared'

type Row = Record<string, unknown>

const props = withDefaults(
  defineProps<{
    modelValue?: number | null
    placeholder?: string
    clearable?: boolean
    style?: StyleValue
    tradableOnly?: boolean
    disabled?: boolean
  }>(),
  {
    placeholder: '选择客户',
    clearable: true,
    style: 'width:240px',
    tradableOnly: true,
    disabled: false,
  },
)

const emit = defineEmits<{ 'update:modelValue': [number | null] }>()

const auth = useAuthStore()
const open = ref(false)
const panelMode = ref<'quick' | 'table'>('quick')
const keyword = ref('')
const loading = ref(false)
const quickList = ref<Row[]>([])
const tableList = ref<Row[]>([])
const tableTotal = ref(0)
const tablePage = ref(1)
const tablePageSize = ref(20)
const selectedRow = ref<Row | null>(null)
const rootEl = ref<HTMLElement | null>(null)
const inputEl = ref<HTMLInputElement | null>(null)
let searchTimer: ReturnType<typeof setTimeout> | null = null
let searchSeq = 0

const userId = computed(() => Number(auth.user?.id || 0))
const recentKey = computed(() => `erp.customer.recent.${userId.value || 'anon'}`)

const displayText = computed(() => {
  const r = selectedRow.value
  if (!r) return ''
  return formatLabel(r)
})

function formatLabel(row: Row): string {
  const name = String(row.name || '').trim()
  const code = String(row.code || '').trim()
  const mobile = String(row.mobile || '').trim()
  const bits = [name || `#${row.id}`]
  if (code) bits.push(code)
  if (mobile) bits.push(mobile)
  return bits.join(' · ')
}

function baseQs(extra: string[] = []): string {
  return [props.tradableOnly ? 'tradable_only=1' : 'tradable_only=0', ...extra].join('&')
}

function readRecent(): Row[] {
  try {
    const raw = localStorage.getItem(recentKey.value)
    if (!raw) return []
    const arr = JSON.parse(raw)
    return Array.isArray(arr) ? arr.slice(0, 8) : []
  } catch {
    return []
  }
}

function pushRecent(row: Row) {
  const id = Number(row.id || 0)
  if (id <= 0) return
  const next = [row, ...readRecent().filter((r) => Number(r.id) !== id)].slice(0, 8)
  try {
    localStorage.setItem(recentKey.value, JSON.stringify(next.map((r) => ({
      id: r.id, code: r.code, name: r.name, mobile: r.mobile, status: r.status,
    }))))
  } catch { /* ignore quota */ }
}

async function loadMine(): Promise<Row[]> {
  const uid = userId.value
  if (uid <= 0) return []
  const res = await crmApi.customers(baseQs([`owner_user_id=${uid}`, 'page_size=12']))
  return ((res.data as { list?: Row[] })?.list) || []
}

async function searchQuick(kw: string) {
  const seq = ++searchSeq
  loading.value = true
  try {
    if (!kw.trim()) {
      const [mine, recent] = await Promise.all([loadMine(), Promise.resolve(readRecent())])
      if (seq !== searchSeq) return
      const map = new Map<number, Row>()
      for (const r of [...recent, ...mine]) {
        const id = Number(r.id || 0)
        if (id > 0) map.set(id, r)
      }
      quickList.value = Array.from(map.values()).slice(0, 16)
      return
    }
    const res = await crmApi.customers(baseQs([
      `page_size=20`,
      `keyword=${encodeURIComponent(kw.trim())}`,
    ]))
    if (seq !== searchSeq) return
    quickList.value = ((res.data as { list?: Row[] })?.list) || []
  } finally {
    if (seq === searchSeq) loading.value = false
  }
}

async function loadTable() {
  loading.value = true
  try {
    const parts = [
      `page_num=${tablePage.value}`,
      `page_size=${tablePageSize.value}`,
    ]
    if (keyword.value.trim()) parts.push(`keyword=${encodeURIComponent(keyword.value.trim())}`)
    const res = await crmApi.customers(baseQs(parts))
    tableList.value = ((res.data as { list?: Row[] })?.list) || []
    tableTotal.value = Number((res.data as { total?: number })?.total || 0)
  } finally {
    loading.value = false
  }
}

function onKeywordInput() {
  if (searchTimer) clearTimeout(searchTimer)
  searchTimer = setTimeout(() => {
    if (panelMode.value === 'table') {
      tablePage.value = 1
      void loadTable()
    } else {
      void searchQuick(keyword.value)
    }
  }, 280)
}

async function openPanel() {
  if (props.disabled) return
  open.value = true
  panelMode.value = 'quick'
  keyword.value = ''
  await nextTick()
  inputEl.value?.focus()
  await searchQuick('')
}

function closePanel() {
  open.value = false
}

function pick(row: Row) {
  const id = Number(row.id || 0)
  if (id <= 0) return
  selectedRow.value = row
  pushRecent(row)
  emit('update:modelValue', id)
  closePanel()
}

function clear() {
  selectedRow.value = null
  emit('update:modelValue', null)
}

async function switchToTable() {
  panelMode.value = 'table'
  tablePage.value = 1
  await loadTable()
}

async function ensureSelected() {
  const id = Number(props.modelValue || 0)
  if (id <= 0) {
    selectedRow.value = null
    return
  }
  if (selectedRow.value && Number(selectedRow.value.id) === id) return
  const hit = [...quickList.value, ...tableList.value, ...readRecent()].find((r) => Number(r.id) === id)
  if (hit) {
    selectedRow.value = hit
    return
  }
  const res = await crmApi.getCustomer(id)
  if (res.code === 1 && res.data) selectedRow.value = res.data as Row
}

function onDocClick(e: MouseEvent) {
  if (!open.value) return
  const t = e.target as Node
  if (rootEl.value && !rootEl.value.contains(t)) closePanel()
}

watch(() => props.modelValue, () => { void ensureSelected() })

onMounted(() => {
  void ensureSelected()
  document.addEventListener('mousedown', onDocClick)
})
onUnmounted(() => {
  document.removeEventListener('mousedown', onDocClick)
  if (searchTimer) clearTimeout(searchTimer)
})
</script>

<template>
  <div ref="rootEl" class="cust-picker" :style="style">
    <div
      class="cust-picker__field"
      :class="{ open, disabled }"
      @click="openPanel"
    >
      <span v-if="displayText" class="cust-picker__value" :title="displayText">{{ displayText }}</span>
      <span v-else class="cust-picker__ph">{{ placeholder }}</span>
      <button
        v-if="clearable && modelValue"
        type="button"
        class="cust-picker__icon"
        title="清空"
        @click.stop="clear"
      >×</button>
      <button type="button" class="cust-picker__icon search" title="搜索选择" @click.stop="openPanel">⌕</button>
    </div>

    <div v-if="open" class="cust-picker__panel" :class="{ wide: panelMode === 'table' }">
      <div class="cust-picker__search">
        <input
          ref="inputEl"
          v-model="keyword"
          class="cust-picker__input"
          placeholder="搜索名称 / 编码 / 手机"
          @input="onKeywordInput"
          @keydown.esc="closePanel"
        />
        <el-button
          v-if="panelMode === 'quick'"
          size="small"
          @click="switchToTable"
        >表格浏览</el-button>
        <el-button
          v-else
          size="small"
          @click="panelMode = 'quick'; searchQuick(keyword)"
        >快捷列表</el-button>
      </div>

      <div v-loading="loading" class="cust-picker__body">
        <template v-if="panelMode === 'quick'">
          <div v-if="!keyword.trim()" class="cust-picker__section-label">我的 / 最近</div>
          <div v-else class="cust-picker__section-label">搜索结果</div>
          <button
            v-for="row in quickList"
            :key="String(row.id)"
            type="button"
            class="cust-picker__item"
            :class="{ active: Number(row.id) === Number(modelValue) }"
            @click="pick(row)"
          >
            <span class="name">{{ row.name || ('#' + row.id) }}</span>
            <span class="meta">{{ [row.code, row.mobile].filter(Boolean).join(' · ') }}</span>
          </button>
          <div v-if="!quickList.length && !loading" class="cust-picker__empty">无匹配客户，可切换「表格浏览」</div>
        </template>

        <template v-else>
          <el-table
            :data="tableList"
            size="small"
            height="320"
            highlight-current-row
            @row-click="pick"
          >
            <el-table-column prop="code" label="编码" width="110" />
            <el-table-column prop="name" label="名称" min-width="140" />
            <el-table-column prop="mobile" label="手机" width="120" />
            <el-table-column prop="level" label="等级" width="60" />
            <el-table-column label="" width="64" fixed="right">
              <template #default="{ row }">
                <el-button link type="primary" @click.stop="pick(row)">选择</el-button>
              </template>
            </el-table-column>
          </el-table>
          <div class="cust-picker__pager">
            <el-pagination
              v-model:current-page="tablePage"
              v-model:page-size="tablePageSize"
              small
              layout="total, prev, pager, next"
              :total="tableTotal"
              :page-sizes="[20]"
              @current-change="loadTable"
            />
          </div>
        </template>
      </div>
    </div>
  </div>
</template>

<style scoped>
.cust-picker {
  position: relative;
  display: inline-block;
  max-width: 100%;
  vertical-align: middle;
}
.cust-picker__field {
  display: flex;
  align-items: center;
  gap: 4px;
  min-height: 32px;
  padding: 0 8px 0 10px;
  border: 1px solid var(--el-border-color, var(--border));
  border-radius: var(--el-border-radius-base, 4px);
  background: var(--panel);
  cursor: pointer;
  box-sizing: border-box;
  width: 100%;
}
.cust-picker__field:hover,
.cust-picker__field.open {
  border-color: var(--shell-accent);
}
.cust-picker__field.disabled {
  opacity: 0.6;
  cursor: not-allowed;
  background: #f5f7fa;
}
.cust-picker__value {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 13px;
  color: var(--text);
}
.cust-picker__ph {
  flex: 1;
  color: var(--el-text-color-placeholder, #a8abb2);
  font-size: 13px;
}
.cust-picker__icon {
  border: 0;
  background: transparent;
  color: var(--muted);
  cursor: pointer;
  font-size: 14px;
  line-height: 1;
  padding: 2px 4px;
  flex-shrink: 0;
}
.cust-picker__icon:hover { color: var(--shell-accent); }
.cust-picker__icon.search { font-size: 15px; }

.cust-picker__panel {
  position: absolute;
  z-index: 3000;
  top: calc(100% + 4px);
  left: 0;
  width: max(100%, 360px);
  background: var(--panel);
  border: 1px solid var(--border);
  border-radius: var(--radius);
  box-shadow: 0 8px 24px rgba(26, 37, 47, 0.16);
  overflow: hidden;
}
.cust-picker__panel.wide {
  width: min(720px, 92vw);
}
.cust-picker__search {
  display: flex;
  gap: 8px;
  align-items: center;
  padding: 10px;
  border-bottom: 1px solid var(--border-soft);
}
.cust-picker__input {
  flex: 1;
  min-width: 0;
  height: 30px;
  padding: 0 10px;
  border: 1px solid var(--border);
  border-radius: 4px;
  outline: none;
  font-size: 13px;
}
.cust-picker__input:focus {
  border-color: var(--shell-accent);
}
.cust-picker__body {
  max-height: 380px;
  overflow: auto;
  min-height: 120px;
}
.cust-picker__section-label {
  padding: 8px 12px 4px;
  font-size: 11px;
  font-weight: 650;
  color: var(--muted);
  letter-spacing: 0.02em;
}
.cust-picker__item {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 2px;
  width: 100%;
  border: 0;
  background: transparent;
  text-align: left;
  padding: 8px 12px;
  cursor: pointer;
}
.cust-picker__item:hover,
.cust-picker__item.active {
  background: var(--accent-soft);
}
.cust-picker__item .name {
  font-size: 13px;
  color: var(--text);
  font-weight: 500;
}
.cust-picker__item .meta {
  font-size: 12px;
  color: var(--muted);
}
.cust-picker__empty {
  padding: 24px 12px;
  text-align: center;
  color: var(--muted);
  font-size: 13px;
}
.cust-picker__pager {
  display: flex;
  justify-content: flex-end;
  padding: 8px 10px;
  border-top: 1px solid var(--border-soft);
}
</style>
