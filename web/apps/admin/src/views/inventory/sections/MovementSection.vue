<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { inventoryApi, productApi } from '@erp/shared'
import { WarehouseSelect, SalesOrderSelect } from '../../../components/select'
import TableOrCards from '../../../components/mobile/TableOrCards.vue'
import type { MobileCardColumn } from '../../../components/mobile/MobileDataCards.vue'
import { FilterBar, ListPageLayout } from '../../../components/layout'
import type { HubRow as Row } from './hubMeta'
import './inventorySectionStyles.css'

const props = defineProps<{ section: string }>()

const openingCols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '单号', primary: true },
  { prop: 'warehouse_id', label: '仓' },
  { prop: 'status', label: '状态' },
  { prop: 'created_at', label: '创建时间' },
]
const peelCols: MobileCardColumn[] = [
  { prop: 'doc_no', label: '单号', primary: true },
  { prop: 'product_id', label: '物料' },
  { prop: 'peel_qty', label: '退皮量' },
  { prop: 'status', label: '状态' },
]

const loading = ref(false)
const list = ref<Row[]>([])
const products = ref<Row[]>([])

const transferTab = ref<'transfer' | 'consume'>('transfer')
const assembleTab = ref<'assemble' | 'price'>('assemble')

const transferForm = reactive({
  from_warehouse_id: 1,
  to_warehouse_id: 2,
  product_id: 1,
  qty: 100,
  remark: '',
})
const consumeForm = reactive({
  warehouse_id: 1,
  product_id: 1,
  qty: 10,
  remark: '',
})
const openingForm = reactive({ warehouse_id: 1, product_id: 1, qty: 1000, remark: '' })
const peelForm = reactive({ warehouse_id: 1, product_id: 1, peel_qty: 10, sales_order_id: 0 as number })
const assembleForm = reactive({
  biz_type: 'assemble',
  warehouse_id: 1,
  parent_product_id: 1,
  parent_qty: 1,
  child_product_id: 1,
  child_qty: 2,
})
const priceForm = reactive({ product_id: 1, old_price: 0, new_price: 1, remark: '' })

const transferCols = computed<MobileCardColumn[]>(() =>
  transferTab.value === 'transfer'
    ? [
        { prop: 'doc_no', label: '单号', primary: true },
        { prop: 'from_warehouse_id', label: '出仓' },
        { prop: 'to_warehouse_id', label: '入仓' },
        { prop: 'biz_date', label: '日期' },
        { prop: 'status', label: '状态' },
      ]
    : [
        { prop: 'doc_no', label: '单号', primary: true },
        { prop: 'warehouse_id', label: '仓' },
        { prop: 'biz_date', label: '日期' },
        { prop: 'status', label: '状态' },
      ],
)
const assembleCols = computed<MobileCardColumn[]>(() =>
  assembleTab.value === 'assemble'
    ? [
        { prop: 'doc_no', label: '单号', primary: true },
        { prop: 'biz_type', label: '类型' },
        { prop: 'status', label: '状态' },
      ]
    : [
        { prop: 'doc_no', label: '单号', primary: true },
        { prop: 'product_id', label: '物料' },
        { prop: 'old_price', label: '原价' },
        { prop: 'new_price', label: '新价' },
        { prop: 'status', label: '状态' },
      ],
)

async function loadMeta() {
  const p = await productApi.list()
  products.value = ((p.data as { list?: Row[] })?.list) || []
  if (products.value[0]) {
    const pid = Number(products.value[0].id)
    transferForm.product_id = pid
    consumeForm.product_id = pid
    openingForm.product_id = pid
    peelForm.product_id = pid
    assembleForm.parent_product_id = pid
    assembleForm.child_product_id = pid
    priceForm.product_id = pid
  }
}

async function refresh() {
  loading.value = true
  try {
    let res
    if (props.section === 'transfers') {
      res =
        transferTab.value === 'transfer'
          ? await inventoryApi.transfers()
          : await inventoryApi.consumes()
    } else if (props.section === 'assemble') {
      res =
        assembleTab.value === 'assemble'
          ? await inventoryApi.assembleSplits()
          : await inventoryApi.priceAdjusts()
    } else if (props.section === 'peels') {
      res = await inventoryApi.peelReturns()
    } else {
      res = await inventoryApi.openings()
    }
    if (res.code !== 1) return ElMessage.error(res.msg)
    list.value = ((res.data as { list?: Row[] })?.list) || []
  } finally {
    loading.value = false
  }
}

async function createTransfer() {
  const res = await inventoryApi.createTransfer({ ...transferForm })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success(`调拨单 ${(res.data as Row)?.doc_no}`)
  await refresh()
}

async function postTransfer(id: number) {
  const res = await inventoryApi.postTransfer(id)
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('调拨过账完成')
  await refresh()
}

async function createConsume() {
  const res = await inventoryApi.createConsume({ ...consumeForm })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success(`耗用单 ${(res.data as Row)?.doc_no}`)
  await refresh()
}

async function postConsume(id: number) {
  const res = await inventoryApi.postConsume(id)
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('耗用过账完成')
  await refresh()
}

async function createOpening() {
  const res = await inventoryApi.createOpening({ ...openingForm })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success(`期初单 ${(res.data as Row)?.doc_no}`)
  await refresh()
}

async function postOpening(id: number) {
  const res = await inventoryApi.postOpening(id)
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('期初过账完成')
  await refresh()
}

async function createPeel() {
  const res = await inventoryApi.createPeelReturn({ ...peelForm })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success(`退皮单 ${(res.data as Row)?.doc_no}`)
  await refresh()
}

async function postPeel(id: number) {
  const res = await inventoryApi.postPeelReturn(id)
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('退皮入库完成')
  await refresh()
}

async function createAssemble() {
  const res = await inventoryApi.createAssembleSplit({ ...assembleForm })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success(`组装/拆分 ${(res.data as Row)?.doc_no}`)
  await refresh()
}

async function postAssemble(id: number) {
  const res = await inventoryApi.postAssembleSplit(id)
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success('过账完成')
  await refresh()
}

async function createPrice() {
  const res = await inventoryApi.createPriceAdjust({ ...priceForm })
  if (res.code !== 1) return ElMessage.error(res.msg)
  ElMessage.success(`调价单 ${(res.data as Row)?.doc_no}`)
  await refresh()
}

watch(() => props.section, () => refresh())
watch([transferTab, assembleTab], () => {
  if (props.section === 'transfers' || props.section === 'assemble') refresh()
})
onMounted(async () => {
  await loadMeta()
  await refresh()
})
</script>

<template>
  <div class="inventory-section" v-loading="loading">
    <template v-if="section === 'transfers'">
      <el-radio-group v-model="transferTab" size="small" class="mb">
        <el-radio-button value="transfer">仓间调拨</el-radio-button>
        <el-radio-button value="consume">物料耗用</el-radio-button>
      </el-radio-group>
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <el-form v-if="transferTab==='transfer'" inline size="small">
              <el-form-item label="出仓库"><WarehouseSelect v-model="transferForm.from_warehouse_id" /></el-form-item>
              <el-form-item label="入仓库"><WarehouseSelect v-model="transferForm.to_warehouse_id" /></el-form-item>
              <el-form-item label="物料">
                <el-select v-model="transferForm.product_id" style="width:160px" filterable>
                  <el-option v-for="p in products" :key="String(p.id)" :label="String(p.name)" :value="Number(p.id)" />
                </el-select>
              </el-form-item>
              <el-form-item label="数量"><el-input-number v-model="transferForm.qty" :min="0.01" /></el-form-item>
            </el-form>
            <el-form v-else inline size="small">
              <el-form-item label="仓库"><WarehouseSelect v-model="consumeForm.warehouse_id" /></el-form-item>
              <el-form-item label="物料">
                <el-select v-model="consumeForm.product_id" style="width:160px" filterable>
                  <el-option v-for="p in products" :key="String(p.id)" :label="String(p.name)" :value="Number(p.id)" />
                </el-select>
              </el-form-item>
              <el-form-item label="数量"><el-input-number v-model="consumeForm.qty" :min="0.01" /></el-form-item>
            </el-form>
            <template #actions>
              <el-button
                type="primary"
                size="small"
                @click="transferTab==='transfer' ? createTransfer() : createConsume()"
              >新建</el-button>
              <el-button size="small" @click="refresh">刷新</el-button>
            </template>
          </FilterBar>
        </template>
        <TableOrCards :data="list" :loading="loading" :columns="transferCols">
          <el-table :data="list" size="small">
            <el-table-column prop="doc_no" label="单号" width="150" />
            <el-table-column v-if="transferTab==='transfer'" prop="from_warehouse_id" label="出仓" width="80" />
            <el-table-column v-if="transferTab==='transfer'" prop="to_warehouse_id" label="入仓" width="80" />
            <el-table-column v-else prop="warehouse_id" label="仓" width="80" />
            <el-table-column prop="biz_date" label="日期" width="110" />
            <el-table-column prop="status" label="状态" width="90" />
            <el-table-column label="操作" width="120">
              <template #default="{ row }">
                <el-button
                  v-if="row.status==='draft'"
                  link
                  type="primary"
                  @click="transferTab==='transfer' ? postTransfer(Number(row.id)) : postConsume(Number(row.id))"
                >过账</el-button>
              </template>
            </el-table-column>
          </el-table>
          <template #extra="{ row }">
            <el-tag v-if="row.status != null" size="small">{{ row.status }}</el-tag>
          </template>
          <template #actions="{ row }">
            <el-button
              v-if="row.status==='draft'"
              link
              type="primary"
              @click="transferTab==='transfer' ? postTransfer(Number(row.id)) : postConsume(Number(row.id))"
            >过账</el-button>
          </template>
        </TableOrCards>
      </ListPageLayout>
    </template>

    <template v-else-if="section === 'peels'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <el-form inline size="small">
              <el-form-item label="仓库"><WarehouseSelect v-model="peelForm.warehouse_id" /></el-form-item>
              <el-form-item label="物料">
                <el-select v-model="peelForm.product_id" style="width:160px" filterable>
                  <el-option v-for="p in products" :key="String(p.id)" :label="String(p.name)" :value="Number(p.id)" />
                </el-select>
              </el-form-item>
              <el-form-item label="退皮量"><el-input-number v-model="peelForm.peel_qty" :min="0.01" /></el-form-item>
              <el-form-item label="销售订单"><SalesOrderSelect v-model="peelForm.sales_order_id" /></el-form-item>
            </el-form>
            <template #actions>
              <el-button type="primary" size="small" @click="createPeel">新建</el-button>
              <el-button size="small" @click="refresh">刷新</el-button>
            </template>
          </FilterBar>
        </template>
        <TableOrCards :data="list" :loading="loading" :columns="peelCols">
          <el-table :data="list" size="small">
            <el-table-column prop="doc_no" label="单号" width="150" />
            <el-table-column prop="product_id" label="物料" width="90" />
            <el-table-column prop="peel_qty" label="退皮量" width="100" />
            <el-table-column prop="status" label="状态" width="90" />
            <el-table-column label="操作" width="100">
              <template #default="{ row }">
                <el-button v-if="row.status==='draft'" link type="primary" @click="postPeel(Number(row.id))">过账入库</el-button>
              </template>
            </el-table-column>
          </el-table>
          <template #extra="{ row }">
            <el-tag v-if="row.status != null" size="small">{{ row.status }}</el-tag>
          </template>
          <template #actions="{ row }">
            <el-button v-if="row.status==='draft'" link type="primary" @click="postPeel(Number(row.id))">过账入库</el-button>
          </template>
        </TableOrCards>
      </ListPageLayout>
    </template>

    <template v-else-if="section === 'assemble'">
      <el-radio-group v-model="assembleTab" size="small" class="mb">
        <el-radio-button value="assemble">组装/拆分</el-radio-button>
        <el-radio-button value="price">商品调价</el-radio-button>
      </el-radio-group>
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <el-form v-if="assembleTab==='assemble'" inline size="small">
              <el-form-item label="类型">
                <el-select v-model="assembleForm.biz_type" style="width:110px">
                  <el-option label="组装" value="assemble" />
                  <el-option label="拆分" value="split" />
                </el-select>
              </el-form-item>
              <el-form-item label="仓库"><WarehouseSelect v-model="assembleForm.warehouse_id" /></el-form-item>
              <el-form-item label="母料">
                <el-select v-model="assembleForm.parent_product_id" style="width:140px" filterable>
                  <el-option v-for="p in products" :key="'p'+p.id" :label="String(p.name)" :value="Number(p.id)" />
                </el-select>
              </el-form-item>
              <el-form-item label="母量"><el-input-number v-model="assembleForm.parent_qty" :min="0.01" /></el-form-item>
              <el-form-item label="子料">
                <el-select v-model="assembleForm.child_product_id" style="width:140px" filterable>
                  <el-option v-for="p in products" :key="'c'+p.id" :label="String(p.name)" :value="Number(p.id)" />
                </el-select>
              </el-form-item>
              <el-form-item label="子量"><el-input-number v-model="assembleForm.child_qty" :min="0.01" /></el-form-item>
            </el-form>
            <el-form v-else inline size="small">
              <el-form-item label="物料">
                <el-select v-model="priceForm.product_id" style="width:160px" filterable>
                  <el-option v-for="p in products" :key="String(p.id)" :label="String(p.name)" :value="Number(p.id)" />
                </el-select>
              </el-form-item>
              <el-form-item label="原价"><el-input-number v-model="priceForm.old_price" :min="0" :step="0.01" /></el-form-item>
              <el-form-item label="新价"><el-input-number v-model="priceForm.new_price" :min="0" :step="0.01" /></el-form-item>
            </el-form>
            <template #actions>
              <el-button
                type="primary"
                size="small"
                @click="assembleTab==='assemble' ? createAssemble() : createPrice()"
              >新建</el-button>
              <el-button size="small" @click="refresh">刷新</el-button>
            </template>
          </FilterBar>
        </template>
        <TableOrCards :data="list" :loading="loading" :columns="assembleCols">
          <el-table :data="list" size="small">
            <el-table-column prop="doc_no" label="单号" width="150" />
            <el-table-column v-if="assembleTab==='assemble'" prop="biz_type" label="类型" width="90" />
            <el-table-column v-if="assembleTab==='price'" prop="product_id" label="物料" width="90" />
            <el-table-column v-if="assembleTab==='price'" prop="old_price" label="原价" width="90" />
            <el-table-column v-if="assembleTab==='price'" prop="new_price" label="新价" width="90" />
            <el-table-column prop="status" label="状态" width="90" />
            <el-table-column label="操作" width="100">
              <template #default="{ row }">
                <el-button
                  v-if="assembleTab==='assemble' && row.status==='draft'"
                  link
                  type="primary"
                  @click="postAssemble(Number(row.id))"
                >过账</el-button>
              </template>
            </el-table-column>
          </el-table>
          <template #extra="{ row }">
            <el-tag v-if="row.status != null" size="small">{{ row.status }}</el-tag>
          </template>
          <template #actions="{ row }">
            <el-button
              v-if="assembleTab==='assemble' && row.status==='draft'"
              link
              type="primary"
              @click="postAssemble(Number(row.id))"
            >过账</el-button>
          </template>
        </TableOrCards>
      </ListPageLayout>
    </template>

    <template v-else-if="section === 'openings'">
      <ListPageLayout>
        <template #filter>
          <FilterBar>
            <el-form inline size="small">
              <el-form-item label="仓库"><WarehouseSelect v-model="openingForm.warehouse_id" /></el-form-item>
              <el-form-item label="物料">
                <el-select v-model="openingForm.product_id" style="width:160px" filterable>
                  <el-option v-for="p in products" :key="String(p.id)" :label="String(p.name)" :value="Number(p.id)" />
                </el-select>
              </el-form-item>
              <el-form-item label="数量"><el-input-number v-model="openingForm.qty" :min="0.01" /></el-form-item>
            </el-form>
            <template #actions>
              <el-button type="primary" size="small" @click="createOpening">新建</el-button>
              <el-button size="small" @click="refresh">刷新</el-button>
            </template>
          </FilterBar>
        </template>
        <TableOrCards :data="list" :loading="loading" :columns="openingCols">
          <el-table :data="list" size="small">
            <el-table-column prop="doc_no" label="单号" width="150" />
            <el-table-column prop="warehouse_id" label="仓" width="80" />
            <el-table-column prop="status" label="状态" width="90" />
            <el-table-column prop="created_at" label="创建时间" width="160" />
            <el-table-column label="操作" width="100">
              <template #default="{ row }">
                <el-button v-if="row.status==='draft'" link type="primary" @click="postOpening(Number(row.id))">过账</el-button>
              </template>
            </el-table-column>
          </el-table>
          <template #extra="{ row }">
            <el-tag v-if="row.status != null" size="small">{{ row.status }}</el-tag>
          </template>
          <template #actions="{ row }">
            <el-button v-if="row.status==='draft'" link type="primary" @click="postOpening(Number(row.id))">过账</el-button>
          </template>
        </TableOrCards>
      </ListPageLayout>
    </template>
  </div>
</template>