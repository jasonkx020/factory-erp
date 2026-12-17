<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { crmApi } from '@erp/shared'

type Row = Record<string, unknown>

const props = withDefaults(defineProps<{
  modelValue: boolean
  tradableOnly?: boolean
  selectedId?: number | null
}>(), {
  tradableOnly: true,
  selectedId: null,
})

const emit = defineEmits<{
  'update:modelValue': [boolean]
  pick: [row: Row]
}>()

const visible = computed({
  get: () => props.modelValue,
  set: (v) => emit('update:modelValue', v),
})

const loading = ref(false)
const list = ref<Row[]>([])
const total = ref(0)
const query = reactive({
  keyword: '',
  status: '',
  level: '',
  page_num: 1,
  page_size: 20,
})

const statusLabel: Record<string, string> = {
  active: '正常',
  inactive: '停用',
  frozen: '冻结',
  blacklist: '黑名单',
}

async function load() {
  loading.value = true
  try {
    const parts = [
      props.tradableOnly ? 'tradable_only=1' : 'tradable_only=0',
      `page_num=${query.page_num}`,
      `page_size=${query.page_size}`,
    ]
    if (query.keyword.trim()) parts.push(`keyword=${encodeURIComponent(query.keyword.trim())}`)
    if (query.status) parts.push(`status=${encodeURIComponent(query.status)}`)
    if (query.level) parts.push(`level=${encodeURIComponent(query.level)}`)
    const res = await crmApi.customers(parts.join('&'))
    if (res.code !== 1) {
      list.value = []
      total.value = 0
      return
    }
    const data = res.data as { list?: Row[]; total?: number } | undefined
    list.value = data?.list || []
    total.value = Number(data?.total || 0)
  } finally {
    loading.value = false
  }
}

function search() {
  query.page_num = 1
  void load()
}

function onPick(row: Row) {
  emit('pick', row)
  visible.value = false
}

watch(
  () => props.modelValue,
  (open) => {
    if (open) {
      query.keyword = ''
      query.status = ''
      query.level = ''
      query.page_num = 1
      void load()
    }
  },
)
</script>

<template>
  <el-dialog
    v-model="visible"
    title="选择客户"
    width="860px"
    top="8vh"
    append-to-body
    destroy-on-close
  >
    <el-form inline size="small" @submit.prevent="search">
      <el-form-item label="搜索">
        <el-input
          v-model="query.keyword"
          clearable
          placeholder="名称 / 编码 / 手机 / 抬头 / 税号"
          style="width:240px"
          @keyup.enter="search"
        />
      </el-form-item>
      <el-form-item v-if="!tradableOnly" label="状态">
        <el-select v-model="query.status" clearable placeholder="全部" style="width:110px">
          <el-option label="正常" value="active" />
          <el-option label="冻结" value="frozen" />
          <el-option label="黑名单" value="blacklist" />
          <el-option label="停用" value="inactive" />
        </el-select>
      </el-form-item>
      <el-form-item label="等级">
        <el-select v-model="query.level" clearable placeholder="全部" style="width:90px">
          <el-option label="A" value="A" />
          <el-option label="B" value="B" />
          <el-option label="C" value="C" />
        </el-select>
      </el-form-item>
      <el-button type="primary" @click="search">查询</el-button>
    </el-form>

    <el-table
      v-loading="loading"
      :data="list"
      size="small"
      height="420"
      highlight-current-row
      style="width:100%;margin-top:8px"
      @row-dblclick="onPick"
    >
      <el-table-column prop="code" label="编码" width="120" />
      <el-table-column prop="name" label="名称" min-width="140" />
      <el-table-column prop="contact_name" label="联系人" width="100" />
      <el-table-column prop="mobile" label="手机" width="120" />
      <el-table-column prop="level" label="等级" width="70" />
      <el-table-column label="状态" width="90">
        <template #default="{ row }">
          {{ statusLabel[String(row.status)] || row.status || '-' }}
        </template>
      </el-table-column>
      <el-table-column prop="address" label="地址" min-width="140" show-overflow-tooltip />
      <el-table-column label="操作" width="80" fixed="right">
        <template #default="{ row }">
          <el-button
            link
            type="primary"
            :disabled="selectedId != null && Number(row.id) === Number(selectedId)"
            @click="onPick(row)"
          >
            {{ selectedId != null && Number(row.id) === Number(selectedId) ? '已选' : '选择' }}
          </el-button>
        </template>
      </el-table-column>
    </el-table>

    <div class="pager">
      <el-pagination
        v-model:current-page="query.page_num"
        v-model:page-size="query.page_size"
        background
        layout="total, sizes, prev, pager, next"
        :total="total"
        :page-sizes="[10, 20, 50]"
        @current-change="load"
        @size-change="() => { query.page_num = 1; load() }"
      />
    </div>
    <p class="hint">双击行也可选中</p>
  </el-dialog>
</template>

<style scoped>
.pager { display:flex; justify-content:flex-end; margin-top:12px; }
.hint { margin:8px 0 0; color:#667; font-size:12px; }
</style>
