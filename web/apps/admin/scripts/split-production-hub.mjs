import fs from 'fs'
import path from 'path'

const hubPath = path.resolve('web/apps/admin/src/views/production/ProductionHubView.vue')
const outDir = path.resolve('web/apps/admin/src/views/production/sections')
const src = fs.readFileSync(hubPath, 'utf8')

const scriptBody = src.match(/<script setup lang="ts">([\s\S]*?)<\/script>/)?.[1]
const templateBody = src.match(/<template>([\s\S]*?)<\/template>/)?.[1]
if (!scriptBody || !templateBody) throw new Error('Could not parse hub vue file')

const SECTIONS = {
  ShopFloor: new Set([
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
  ]),
  MasterData: new Set(['processes', 'process-mgmt']),
  Materials: new Set(['boms', 'mrp', 'requisitions']),
  Quality: new Set(['qc', 'reworks', 'scraps', 'process-returns']),
  Outsource: new Set(['outsources', 'consignments']),
  Misc: new Set(['progress', 'merges', 'drawings', 'process-yield', 'cost-hide']),
}

function extractSectionTemplates(tpl) {
  const blocks = []
  const re =
    /<template\s+v-(?:else-)?if="([^"]+)"[^>]*>([\s\S]*?)<\/template>\s*(?=\n\s*(?:<!--|</template>|<template v-|<el-drawer|<el-card v-if="detail))/g
  let m
  while ((m = re.exec(tpl)) !== null) {
    blocks.push({ cond: m[1], content: m[2] })
  }
  return blocks
}

function condMatchesSet(cond, sectionSet) {
  const ids = [...cond.matchAll(/active\s*===\s*'([^']+)'/g)].map((x) => x[1])
  if (!ids.length) return false
  return ids.every((id) => sectionSet.has(id))
}

function patchScriptForSection(name, sectionSet) {
  let s = scriptBody
  s = s.replace(
    /const route = useRoute\(\)\s*const TITLE_MAP[\s\S]*?const embedPieceIssue[\s\S]*?\)\s*/,
    `const props = defineProps<{ section: string }>()
const active = computed(() => props.section)
const title = computed(() => PRODUCTION_TITLE_MAP[active.value] || '生产管理')
`,
  )
  s = s.replace(
    /import \{ computed, onMounted, reactive, ref, watch \} from 'vue'\nimport \{ useRoute \} from 'vue-router'/,
    `import { computed, onMounted, reactive, ref, watch } from 'vue'`,
  )
  s = s.replace(
    /import \{ useCarrierCodeLabel \} from '\.\.\/\.\.\/composables\/useCarrierCodeLabel'/,
    `import { useCarrierCodeLabel } from '../../../composables/useCarrierCodeLabel'
import { FilterBar, ListPageLayout, JsonFallback } from '../../../components/layout'
import { PRODUCTION_TITLE_MAP } from './hubMeta'
import {
  statusTagType,
  docStatusLabel,
  shiftStatusLabel,
  shiftStatusTagType,
  traceStepStatusLabel,
  traceStepStatusType,
} from './hubDocHelpers'
import './productionSectionStyles.css'
import type { HubRow as Row } from './hubMeta'`,
  )
  s = s.replace(/type Row = Record<string, unknown>\n\n/, '')
  s = s.replace(
    /function statusTagType[\s\S]*?function docStatusLabel[\s\S]*?return map\[s\] \|\| s \|\| '—'\n\}/,
    '',
  )
  s = s.replace(/function shiftStatusLabel[\s\S]*?function shiftStatusTagType[\s\S]*?\}\n/, '')
  s = s.replace(/function traceStepStatusLabel[\s\S]*?function traceStepStatusType[\s\S]*?\}\n/, '')

  if (name !== 'ShopFloor') {
    s = s.replace(/const isTaskDetail[\s\S]*?function itemProgress[\s\S]*?\}\n\n/, '')
    s = s.replace(/const taskKeyword[\s\S]*?const workbenchDisplay[\s\S]*?\)\n\n/, '')
    s = s.replace(/const shiftKeyword[\s\S]*?function shiftRowClass[\s\S]*?\}\n\n/, '')
    s = s.replace(/const wipProductId[\s\S]*?const traceProdBusy[\s\S]*?\n\n/, '')
    s = s.replace(/function traceStepStatusLabel[\s\S]*?\n\}\n/g, '')
  }

  if (name === 'MasterData') {
    s = s.replace(/const shiftForm[\s\S]*?const shiftDrawer = ref\(false\)\n\n/, '')
    s = s.replace(/const shiftMembers[\s\S]*?const shiftOpen[\s\S]*?\)\n\n/, '')
    s = s.replace(/const taskKeyword[\s\S]*?const canCreateDispatch[\s\S]*?\)\n\n/, '')
    s = s.replace(/const taskForm[\s\S]*?const dispatchForm[\s\S]*?\n/, '')
    s = s.replace(/const reqForm[\s\S]*?const stationFlowFilter[\s\S]*?\}\)\n\n/, 'const processForm')
    // botched - need careful approach
  }

  s = s.replace(/if \(embedRoutings\.value \|\| embedPieceIssue\.value\) return\n\s*/, '')
  s = s.replace(/watch\(active, \(\) => \{/, 'watch(() => props.section, () => {')

  return s
}

const blocks = extractSectionTemplates(templateBody)
console.log('blocks found', blocks.length, blocks.map((b) => b.cond.slice(0, 40)))

for (const [name, set] of Object.entries(SECTIONS)) {
  const kept = blocks.filter((b) => condMatchesSet(b.cond, set))
  if (!kept.length) {
    console.warn('no blocks for', name)
    continue
  }
  const inner = kept
    .map((b) => {
      let cond = b.cond.replace(/\bactive\b/g, 'section')
      return `    <template v-if="${cond}">\n${b.content}    </template>`
    })
    .join('\n')

  let extras = ''
  if (name === 'ShopFloor') {
    extras = templateBody.match(/<el-drawer\s+[\s\S]*?v-model="taskDetailDrawer"[\s\S]*?<\/el-drawer>/)?.[0] || ''
    extras = extras ? `\n${extras}\n` : ''
  }
  if (name === 'MasterData') {
    extras =
      (templateBody.match(/<el-dialog v-model="processDlg"[\s\S]*?<\/el-dialog>/)?.[0] || '') +
      '\n' +
      (templateBody.match(/<el-dialog v-model="processEditDlg"[\s\S]*?<\/el-dialog>/)?.[0] || '')
  }
  if (name === 'Materials') {
    extras =
      '\n    <JsonFallback v-if="detail" title="MRP 运算结果" :data="detail" class="mb" />\n'
  }

  const tpl = `<template>
  <div class="production-section" v-loading="loading">
${inner}
${extras}
  </div>
</template>
`

  const script = patchScriptForSection(name, set)
  const out = `<script setup lang="ts">\n${script}\n</script>\n\n${tpl}`
  const file = path.join(outDir, `${name}Section.vue`)
  fs.writeFileSync(file, out)
  console.log('wrote', file, 'blocks', kept.length)
}