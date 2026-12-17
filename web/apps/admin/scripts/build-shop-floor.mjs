import fs from 'fs'
import path from 'path'

const srcPath = path.resolve('web/apps/admin/scripts/_prod_hub_orig.vue')
const outPath = path.resolve('web/apps/admin/src/views/production/sections/ShopFloorSection.vue')
const src = fs.readFileSync(srcPath, 'utf8')

const KEEP = new Set([
  'shifts',
  'tasks',
  'multi-products',
  'dispatches',
  'flex',
  'reports',
  'process-reports',
  'piecework',
  'workbench',
  'process-wip',
  'trace-production',
])

function shouldKeepCondition(cond) {
  const ids = [...cond.matchAll(/active\s*===\s*'([^']+)'/g)].map((m) => m[1])
  return ids.length > 0 && ids.every((id) => KEEP.has(id))
}

const tpl = src.match(/<template>([\s\S]*?)<\/template>/)[1]
const parts = []
const re = /<template\s+(v-(?:else-)?if="([^"]+)")>([\s\S]*?)<\/template>/g
let m
while ((m = re.exec(tpl)) !== null) {
  if (shouldKeepCondition(m[2])) {
    const cond = m[2].replace(/\bactive\b/g, 'section')
    parts.push(`    <template ${m[1].replace(m[2], cond)}>\n${m[3]}    </template>`)
  }
}

const taskDrawer = tpl.match(/<el-drawer[\s\S]*?v-model="taskDetailDrawer"[\s\S]*?<\/el-drawer>/)?.[0]
if (taskDrawer) parts.push('\n' + taskDrawer.replace(/^/gm, '    '))

let script = src.match(/<script setup lang="ts">([\s\S]*?)<\/script>/)[1]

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
script = script.replace(/type Row = Record<string, unknown>/, "import type { HubRow as Row } from './hubMeta'")

script = script.replace(
  /const route = useRoute\(\)\nconst TITLE_MAP[\s\S]*?const embedPieceIssue = computed\(\(\) => active\.value === 'piece-issue'\)\n\n/,
  `const props = defineProps<{ section: string }>()
const active = computed(() => props.section)
const title = computed(() => PRODUCTION_TITLE_MAP[active.value] || '生产管理')

`,
)

script = script.replace(/import PieceIssueView from '\.\/PieceIssueView\.vue'\nimport RoutingView from '\.\.\/automation\/RoutingView\.vue'\n/, '')

script = script.replace(
  /function statusTagType[\s\S]*?function docStatusLabel[\s\S]*?return map\[s\] \|\| s \|\| '—'\n\}\n/,
  '',
)
script = script.replace(/function shiftStatusLabel[\s\S]*?function shiftStatusTagType[\s\S]*?\}\n\n/, '')
script = script.replace(/function traceStepStatusLabel[\s\S]*?function traceStepStatusType[\s\S]*?\}\n/, '')

script = script.replace(/  PROCESS_TYPE_OPTIONS,\n  PROCESS_PAY_MODE_OPTIONS,\n  STATUS_ACTIVE_OPTIONS,\n  formOptionLabel,\n  QC_TYPE_OPTIONS,\n  CONSIGNMENT_PROGRESS_OPTIONS,\n/, '')
script = script.replace(
  /  SupplierSelect,\n  CustomerSelect,\n  EmployeeSelect,\n  RoleSelect,\n  WarehouseSelect,\n/,
  '  EmployeeSelect,\n',
)
script = script.replace(/  EnumSelect,\n/, '')
script = script.replace(/  processForm[\s\S]*?const processDlg = ref\(false\)\n/, '')
script = script.replace(/const bomForm[\s\S]*?const hideForm[\s\S]*?\}\)\n/, '')
script = script.replace(/const scrapForm[\s\S]*?const transferUserId[\s\S]*?\n/, '')
script = script.replace(/const qcForm[\s\S]*?const drawingForm[\s\S]*?\}\)\n/, '')
script = script.replace(/const outForm[\s\S]*?const hideForm[\s\S]*?\}\)\n/, '')

script = script.replace(/function processTypeLabel[\s\S]*?const processDisplayList[\s\S]*?\)\n\n/, '')
script = script.replace(/function resetProcessForm[\s\S]*?async function saveEditProcess[\s\S]*?await refresh\(\)\n\}\n\n/, '')
script = script.replace(/async function createBom[\s\S]*?async function createHide[\s\S]*?await refresh\(\)\n\}\n\n/, '')

script = script.replace(/  if \(embedRoutings\.value \|\| embedPieceIssue\.value\) return\n/, '')

const switchStart = script.indexOf('switch (active.value)')
const switchEnd = script.indexOf('default:', switchStart)
const newCases = `    switch (active.value) {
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
      `
script = script.slice(0, switchStart) + newCases + script.slice(switchEnd)

script = script.replace(/watch\(active,/, 'watch(() => props.section,')

const out = `<script setup lang="ts">\n${script}\n</script>\n\n<template>\n  <div class="production-section" v-loading="loading">\n${parts.join('\n')}\n  </div>\n</template>\n`

fs.writeFileSync(outPath, out)
console.log('Wrote', outPath, 'template blocks', parts.length)