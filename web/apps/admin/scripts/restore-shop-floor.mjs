import fs from 'fs'
import path from 'path'

const orig = fs.readFileSync(path.resolve('web/apps/admin/scripts/_prod_hub_orig.vue'), 'utf8')
const outPath = path.resolve('web/apps/admin/src/views/production/sections/ShopFloorSection.vue')

let script = orig.match(/<script setup lang="ts">([\s\S]*?)<\/script>/)[1]

script = script.replace(
  /import \{ computed, onMounted, reactive, ref, watch \} from 'vue'\nimport \{ useRoute \} from 'vue-router'/,
  `import { computed, onMounted, reactive, ref, watch } from 'vue'`,
)
script = script.replace(
  /import \{ useCarrierCodeLabel \} from '\.\.\/\.\.\/composables\/useCarrierCodeLabel'/,
  `import { useCarrierCodeLabel } from '../../../composables/useCarrierCodeLabel'
import { PRODUCTION_TITLE_MAP } from './hubMeta'
import {
  statusTagType,
  docStatusLabel,
  shiftStatusLabel,
  shiftStatusTagType,
  traceStepStatusLabel,
  traceStepStatusType,
} from './hubDocHelpers'
import './productionSectionStyles.css'`,
)
script = script.replace(
  /from '\.\.\/\.\.\/components\/select'/,
  `from '../../../components/select'`,
)
script = script.replace(
  /from '\.\.\/\.\.\/components\/mobile\/TableOrCards\.vue'/,
  `from '../../../components/mobile/TableOrCards.vue'`,
)
script = script.replace(
  /from '\.\.\/\.\.\/components\/mobile\/MobileDataCards\.vue'/,
  `from '../../../components/mobile/MobileDataCards.vue'`,
)
script = script.replace(/import PieceIssueView[\s\S]*?RoutingView[\s\S]*?\n/, '')
script = script.replace(
  /  PROCESS_TYPE_OPTIONS,\n  PROCESS_PAY_MODE_OPTIONS,\n  STATUS_ACTIVE_OPTIONS,\n  STATION_FLOW_EVENT_OPTIONS,\n  formOptionLabel,\n  QC_TYPE_OPTIONS,\n  CONSIGNMENT_PROGRESS_OPTIONS,\n/,
  '  STATION_FLOW_EVENT_OPTIONS,\n',
)
script = script.replace(
  /  DispatchSelect,\n  SupplierSelect,\n  CustomerSelect,\n  EmployeeSelect,\n  RoleSelect,\n  WarehouseSelect,\n/,
  '  EmployeeSelect,\n',
)
script = script.replace(/type Row = Record<string, unknown>/, "import type { HubRow as Row } from './hubMeta'")

// remove unused col blocks
for (const name of [
  'processCols',
  'bomCols',
  'mrpCols',
  'reqCols',
  'yieldTraceCols',
  'progressCols',
  'mergeCols',
  'drawingCols',
  'qcCols',
  'reworkCols',
  'scrapCols',
  'processReturnCols',
  'outsourceCols',
  'consignmentCols',
  'costHideCols',
]) {
  if (name === 'processReturnCols') {
    script = script.replace(/const processReturnCols = computed[\s\S]*?\]\)\n/, '')
  } else {
    script = script.replace(new RegExp(`const ${name}[\\s\\S]*?\\]\\n`), '')
  }
}

script = script.replace(
  /const route = useRoute\(\)[\s\S]*?const embedPieceIssue[\s\S]*?\)\n\n/,
  `const props = defineProps<{ section: string }>()
const active = computed(() => props.section)
const title = computed(() => PRODUCTION_TITLE_MAP[active.value] || '生产管理')

`,
)

for (const fn of [
  /function statusTagType[\s\S]*?return 'info'\n\}\n\n/,
  /function docStatusLabel[\s\S]*?return map\[s\] \|\| s \|\| '—'\n\}\n/,
  /function traceStepStatusLabel[\s\S]*?function traceStepStatusType[\s\S]*?\}\n/,
  /function shiftStatusLabel[\s\S]*?function shiftStatusTagType[\s\S]*?\}\n\n/,
]) {
  script = script.replace(fn, '')
}

script = script.replace(/const yieldTraceCode = ref\(''\)\n/, '')

script = script.replace(
  /const processEditDlg[\s\S]*?const hideForm[\s\S]*?\}\)\nconst pieceBizDate/,
  `const pieceBizDate`,
)

script = script.replace(
  /if \(processes\.value\[0\]\) \{\n    const id = Number\(processes\.value\[0\]\.id\)\n    dispatchForm\.process_id = id\n    scrapForm\.process_id = id[\s\S]*?outForm\.process_id = id\n  \}/,
  `if (processes.value[0]) {
    dispatchForm.process_id = Number(processes.value[0].id)
  }`,
)
script = script.replace(/    bomForm\.product_id = pid\n/, '')

script = script.replace(/  if \(embedRoutings\.value \|\| embedPieceIssue\.value\) return\n/, '')

const switchRe = /switch \(active\.value\) \{[\s\S]*?\n    \}/
const newSwitch = `switch (active.value) {
      case 'shifts':
        res = await productionApi.shifts()
        break
      case 'tasks':
      case 'multi-products':
        res = await productionApi.listTasks()
        break
      case 'dispatches':
        res = await productionApi.listDispatches()
        break
      case 'flex':
        res = await productionApi.listFlexDispatches()
        break
      case 'reports':
      case 'process-reports':
        await loadStationFlow()
        list.value = stationFlowList.value
        return
      case 'piecework': {
        const q = pieceBizDate.value ? \`biz_date=\${encodeURIComponent(pieceBizDate.value)}\` : undefined
        res = await productionApi.pieceworkSummaries(q)
        break
      }
      case 'workbench': {
        const [ov, today] = await Promise.all([
          productionApi.workbenchOverview(),
          productionApi.workbenchToday(),
        ])
        overview.value = (ov.data as Row) || null
        list.value = ((today.data as { list?: Row[] })?.list) || []
        return
      }
      case 'process-wip': {
        const qs = wipProductId.value ? \`product_id=\${wipProductId.value}\` : ''
        res = await productionApi.processWip(qs || undefined)
        if (res.code !== 1) return ElMessage.error(res.msg || '加载失败')
        wipSummary.value = (res.data as Row) || null
        list.value = ((res.data as { steps?: Row[] })?.steps) || []
        return
      }
      case 'trace-production': {
        const qs = [
          'page_size=200',
          'page_num=1',
          ...(traceProdFilter.value ? [\`status=\${encodeURIComponent(traceProdFilter.value)}\`] : []),
        ].join('&')
        res = await productionApi.traceProductions(qs)
        break
      }
      default:
        res = await productionApi.listTasks()
    }`
script = script.replace(switchRe, newSwitch)

script = script.replace(/function processTypeLabel[\s\S]*?async function openWipBoxes/, 'async function openWipBoxes')
script = script.replace(/async function createBom[\s\S]*?async function createHide[\s\S]*?await refresh\(\)\n\}\n\nfunction openCreateShift/, 'function openCreateShift')
script = script.replace(/watch\(active,/, 'watch(() => props.section,')

const tpl = orig.match(/<template>([\s\S]*?)<\/template>/)[1]
const lines = tpl.split(/\r?\n/)
const KEEP = new Set([
  '      <template v-else-if="active===\'shifts\'">'.replace('active', 'section'),
])
const keepStarts = [
  '      <template v-else-if="active===\'shifts\'">',
  '      <template v-else-if="active===\'tasks\'">',
  '      <template v-else-if="active===\'multi-products\'">',
  '      <template v-else-if="active===\'dispatches\' || active===\'flex\'">',
  '      <template v-else-if="active===\'reports\' || active===\'process-reports\'">',
  '      <template v-else-if="active===\'piecework\'">',
  '      <template v-else-if="active===\'workbench\'">',
  '      <template v-else-if="active===\'process-wip\'">',
  '      <template v-else-if="active===\'trace-production\'">',
]
const blocks = []
let i = 0
while (i < lines.length) {
  const line = lines[i]
  if (keepStarts.includes(line)) {
    const block = []
    let d = 0
    while (i < lines.length) {
      const l = lines[i]
      let out = l.replace(/\bactive\b/g, 'section')
      if (keepStarts[0] === line && out.includes("section==='shifts'")) {
        out = out.replace('v-else-if', 'v-if')
      }
      block.push(out)
      if (l.includes('<template') && !l.includes('</template>')) d++
      if (l.trim() === '</template>') {
        d--
        if (d <= 0) {
          i++
          break
        }
      }
      i++
    }
    blocks.push(block.join('\n'))
    continue
  }
  i++
}

const drawer = orig.match(/<el-drawer\s+\n\s+v-model="taskDetailDrawer"[\s\S]*?<\/el-drawer>/)?.[0] || ''

const scoped = `
<style scoped>
.shift-table :deep(.el-table__header th) {
  background: #f6f8fa;
  color: #4a5a66;
  font-weight: 600;
}
.shift-table :deep(.is-current-shift) {
  background: #eef6f1 !important;
}
.hub-table :deep(.el-table__header th) {
  background: #f6f8fa;
  color: #4a5a66;
  font-weight: 600;
}
</style>
`

const vue = `<script setup lang="ts">\n${script}\n</script>\n\n<template>\n  <div class="production-section" v-loading="loading">\n${blocks.join('\n\n')}\n\n${drawer}\n  </div>\n</template>\n${scoped}`

fs.writeFileSync(outPath, vue)
console.log('restored', outPath, 'lines', vue.split('\n').length)