<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import QRCode from 'qrcode'
import { empTypeBadgeColor, empTypeLabel, systemApi } from '@erp/shared'
import { downloadBadgeJpgs } from './badgeJpg'

/** 市面最常见挂绳工牌套内芯：竖式 70×100mm（亚克力/塑料套通用） */
const BADGE_HOLDER_W_MM = 70
const BADGE_HOLDER_H_MM = 100
const PER_PAGE = 4 // A4：2 列 × 2 行

type BadgePrintEmployee = {
  id?: number | string
  name?: unknown
  emp_no?: unknown
  emp_type?: unknown
  job_title?: unknown
  dept_name?: unknown
  badge_code?: unknown
}

const props = withDefaults(
  defineProps<{
    modelValue: boolean
    employees: BadgePrintEmployee[]
    /** 打开后自动调起浏览器打印 */
    autoPrint?: boolean
    /** 单人预览时显示「重新生成」 */
    allowRegenerate?: boolean
  }>(),
  { autoPrint: false, allowRegenerate: false },
)

const emit = defineEmits<{
  'update:modelValue': [boolean]
  printed: []
  regenerate: []
}>()

const companyName = ref('加工厂')
const qrMap = ref<Record<string, string>>({})
const ready = ref(false)
const printing = ref(false)
const downloading = ref(false)

const visible = computed({
  get: () => props.modelValue,
  set: (v: boolean) => emit('update:modelValue', v),
})

/** 预览展示全部传入人员；无码的显示占位，打印时仍只打有码的 */
const cards = computed(() => props.employees)

const printableCards = computed(() =>
  cards.value.filter((e) => String(e.badge_code || '').trim() !== ''),
)

const pages = computed(() => {
  const list = cards.value
  const out: BadgePrintEmployee[][] = []
  for (let i = 0; i < list.length; i += PER_PAGE) {
    out.push(list.slice(i, i + PER_PAGE))
  }
  return out.length ? out : [[]]
})

const isSinglePreview = computed(() => cards.value.length === 1)

function colorOf(empType: unknown) {
  return empTypeBadgeColor(empType)
}

function typeLine(row: BadgePrintEmployee) {
  const t = empTypeLabel(row.emp_type)
  const note = String(row.job_title || '').trim()
  if (!note || note === t) return t
  return `${t} · ${note}`
}

async function loadCompanyName() {
  try {
    const res = await systemApi.settings()
    const data = (res.data || {}) as { list?: Record<string, unknown>[] }
    const row = data.list?.[0] || (res.data as Record<string, unknown>) || {}
    const name = String(row.company_name || '').trim()
    if (name) companyName.value = name
  } catch {
    /* keep default */
  }
}

async function buildQrs() {
  const next: Record<string, string> = {}
  await Promise.all(
    cards.value.map(async (e) => {
      const code = String(e.badge_code || '').trim()
      if (!code) return
      const dark = colorOf(e.emp_type).dark
      const key = `${code}|${dark}`
      try {
        next[key] = await QRCode.toDataURL(code, {
          errorCorrectionLevel: 'M',
          margin: 1,
          width: 480,
          color: { dark, light: '#ffffff' },
        })
      } catch {
        /* ignore */
      }
    }),
  )
  qrMap.value = next
}

function qrSrc(row: BadgePrintEmployee) {
  const code = String(row.badge_code || '').trim()
  const dark = colorOf(row.emp_type).dark
  return qrMap.value[`${code}|${dark}`] || ''
}

async function prepare() {
  ready.value = false
  await loadCompanyName()
  await buildQrs()
  ready.value = true
}

function detachPrintListeners() {
  window.removeEventListener('afterprint', onAfterPrint)
}

function onAfterPrint() {
  detachPrintListeners()
  printing.value = false
  emit('printed')
  // 批量直打：关掉遮罩，避免「预览页 + 打印弹窗」叠两层
  if (props.autoPrint) visible.value = false
}

async function doPrint() {
  if (!printableCards.value.length || !ready.value) return
  printing.value = true
  await nextTick()
  // 给浏览器一帧渲染彩色与二维码
  await new Promise((r) => requestAnimationFrame(() => r(null)))
  detachPrintListeners()
  window.addEventListener('afterprint', onAfterPrint)
  window.print()
  // 部分环境 afterprint 较晚或不触发：仅复位按钮态，遮罩留给 afterprint / 用户取消
  setTimeout(() => {
    if (!printing.value) return
    printing.value = false
    emit('printed')
    detachPrintListeners()
  }, 1500)
}

function onRegenerate() {
  emit('regenerate')
}

async function doDownloadJpg() {
  if (!printableCards.value.length || !ready.value || downloading.value) return
  downloading.value = true
  try {
    const n = await downloadBadgeJpgs(printableCards.value, companyName.value)
    ElMessage.success(n === 1 ? '已下载工牌 JPG' : `已下载 ${n} 张工牌 JPG`)
  } catch (e) {
    ElMessage.error(e instanceof Error ? e.message : '下载失败')
  } finally {
    downloading.value = false
  }
}

/** 外部刷新员工数据后可调用：重新拉二维码 */
async function refresh() {
  await prepare()
}

defineExpose({ refresh, doPrint, doDownloadJpg })

watch(
  () => props.modelValue,
  async (open) => {
    if (!open) {
      document.body.classList.remove('badge-printing')
      detachPrintListeners()
      printing.value = false
      return
    }
    document.body.classList.add('badge-printing')
    await prepare()
    if (props.autoPrint) {
      await nextTick()
      setTimeout(() => void doPrint(), 120)
    }
  },
)

watch(visible, (v) => {
  if (!v) document.body.classList.remove('badge-printing')
})

watch(
  () => props.employees,
  async () => {
    if (props.modelValue) await prepare()
  },
  { deep: true },
)
</script>

<template>
  <Teleport to="body">
    <div
      v-if="visible"
      class="badge-print-root"
      :class="{
        'auto-print-mode': autoPrint,
        'compact-mode': !autoPrint && isSinglePreview,
      }"
      @click.self="visible = false"
    >
      <!-- 批量直打：屏幕只显示轻量提示 -->
      <div v-if="autoPrint" class="auto-print-hint no-print">
        <p>{{ ready ? '正在打开系统打印…' : `正在生成工牌（${printableCards.length} 张）…` }}</p>
        <button type="button" class="btn ghost" @click="visible = false">取消</button>
      </div>

      <div
        v-show="!autoPrint"
        class="dialog-panel no-print-shell"
        :class="{ compact: isSinglePreview }"
        @click.stop
      >
        <div class="screen-toolbar no-print">
          <div class="toolbar-left">
            <strong>
              {{ isSinglePreview ? '工牌预览' : '工牌直打' }} · {{ BADGE_HOLDER_W_MM }}×{{ BADGE_HOLDER_H_MM }}mm
            </strong>
            <span class="muted">
              <template v-if="isSinglePreview">
                {{ companyName }} · 竖式工牌套内芯
              </template>
              <template v-else>
                适配市面竖式工牌套内芯 · {{ companyName }} · {{ printableCards.length }}/{{ cards.length }} 张可打 · A4 每页 4 张
              </template>
            </span>
          </div>
          <div class="toolbar-right">
            <button type="button" class="btn ghost" @click="visible = false">关闭</button>
            <button
              v-if="allowRegenerate && isSinglePreview"
              type="button"
              class="btn warn"
              @click="onRegenerate"
            >
              重新生成
            </button>
            <button
              type="button"
              class="btn"
              :disabled="!ready || !printableCards.length || downloading"
              @click="doDownloadJpg"
            >
              {{ downloading ? '下载中…' : isSinglePreview ? '下载 JPG' : '下载全部 JPG' }}
            </button>
            <button
              type="button"
              class="btn primary"
              :disabled="!ready || !printableCards.length"
              @click="doPrint"
            >
              {{ printing ? '正在打开打印…' : isSinglePreview ? '打印' : '直接打印' }}
            </button>
          </div>
        </div>

        <div v-if="!ready" class="loading no-print">正在生成工牌…</div>
      </div>

      <div
        v-if="ready"
        class="print-sheet"
        :class="{ 'single-preview': isSinglePreview, 'screen-hidden': autoPrint }"
      >
        <div v-if="!cards.length" class="empty no-print">没有员工可预览</div>

        <section
          v-for="(pageCards, pIdx) in pages"
          :key="'p' + pIdx"
          class="a4-page"
          :class="{ 'a4-page-single': isSinglePreview }"
        >
          <div
            v-for="(emp, idx) in pageCards"
            :key="String(emp.id || emp.badge_code) + '-' + pIdx + '-' + idx"
            class="badge-slot"
          >
            <div class="crop tl" /><div class="crop tr" /><div class="crop bl" /><div class="crop br" />
            <article
              class="badge-card"
              :style="{
                '--accent': colorOf(emp.emp_type).border,
                '--accent-bg': colorOf(emp.emp_type).labelBg,
              }"
            >
              <header class="badge-head">
                <div class="factory">{{ companyName }}</div>
                <div class="head-sub">员工工牌</div>
              </header>

              <div class="badge-body">
                <div class="name">{{ emp.name || '—' }}</div>
                <div class="type-pill">{{ typeLine(emp) }}</div>

                <div class="meta-grid">
                  <div class="meta">
                    <span class="k">工号</span>
                    <span class="v">{{ emp.emp_no || '—' }}</span>
                  </div>
                  <div class="meta">
                    <span class="k">部门</span>
                    <span class="v">{{ emp.dept_name || '—' }}</span>
                  </div>
                </div>

                <template v-if="String(emp.badge_code || '').trim()">
                  <div class="qr-wrap">
                    <img v-if="qrSrc(emp)" :src="qrSrc(emp)" alt="badge qr" class="qr" />
                  </div>
                  <div class="code">{{ emp.badge_code }}</div>
                  <div class="hint">过站 / 领料扫此码</div>
                </template>
                <div v-else class="no-code no-print">
                  <p>尚未生成工牌码</p>
                  <p class="hint">请点击上方「重新生成」</p>
                </div>
              </div>

              <footer class="badge-foot">
                <span>人事监制</span>
                <span>遗失即报</span>
              </footer>
            </article>
          </div>
          <div
            v-for="n in isSinglePreview ? 0 : Math.max(0, PER_PAGE - pageCards.length)"
            :key="'pad-' + pIdx + '-' + n"
            class="badge-slot empty-slot"
            aria-hidden="true"
          />
        </section>
      </div>
    </div>
  </Teleport>
</template>

<style scoped>
.badge-print-root {
  position: fixed;
  inset: 0;
  z-index: 4000;
  background: #dfe6ec;
  overflow: auto;
}
.badge-print-root.auto-print-mode {
  background: rgba(20, 30, 40, 0.35);
  overflow: hidden;
}
/* 单人预览：居中小弹窗，不再铺满整屏 */
.badge-print-root.compact-mode {
  background: rgba(15, 25, 35, 0.45);
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 0;
  padding: 20px 16px;
  overflow: auto;
}
.dialog-panel.compact {
  width: min(340px, calc(100vw - 32px));
  flex-shrink: 0;
  background: #fff;
  border-radius: 12px 12px 0 0;
  box-shadow: 0 18px 48px rgba(10, 20, 30, 0.28);
  overflow: hidden;
}
.compact-mode .print-sheet.single-preview {
  width: min(340px, calc(100vw - 32px));
  margin: 0;
  padding: 12px 16px 18px;
  background: #eef2f5;
  border-radius: 0 0 12px 12px;
  box-shadow: 0 18px 48px rgba(10, 20, 30, 0.28);
}
.compact-mode .a4-page-single {
  width: auto;
  min-height: auto;
  padding: 0;
  background: transparent;
  box-shadow: none;
  grid-template-columns: 70mm;
  grid-template-rows: 100mm;
  justify-content: center;
  align-content: center;
}
.compact-mode .screen-toolbar {
  position: static;
  flex-wrap: wrap;
  border-bottom: 1px solid #e8eef2;
}
.compact-mode .loading {
  padding: 28px 16px;
}
.auto-print-hint {
  position: absolute;
  inset: 0;
  z-index: 3;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 12px;
  color: #fff;
  font-size: 15px;
  text-shadow: 0 1px 2px rgba(0, 0, 0, 0.35);
}
.auto-print-hint .btn.ghost {
  background: rgba(255, 255, 255, 0.92);
}
/* 屏幕隐藏大预览，打印时仍输出（勿用 display:none） */
@media screen {
  .print-sheet.screen-hidden {
    position: absolute;
    left: -100vw;
    top: 0;
    width: 210mm;
    opacity: 0;
    pointer-events: none;
  }
}
.screen-toolbar {
  position: sticky;
  top: 0;
  z-index: 2;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 12px 16px;
  background: #fff;
  border-bottom: 1px solid #d5dde3;
}
.toolbar-left { display: flex; flex-direction: column; gap: 2px; }
.toolbar-left strong { font-size: 15px; }
.muted { color: #6b7a85; font-size: 12px; }
.toolbar-right { display: flex; gap: 8px; }
.btn {
  border: 1px solid #c5d0d8;
  background: #fff;
  border-radius: 8px;
  padding: 8px 14px;
  font-size: 13px;
  cursor: pointer;
}
.btn.primary {
  background: #1b7a4e;
  border-color: #1b7a4e;
  color: #fff;
  font-weight: 600;
}
.btn.warn {
  background: #fff7f0;
  border-color: #e8a06a;
  color: #c45c12;
}
.btn:disabled { opacity: 0.5; cursor: not-allowed; }
.no-code {
  margin-top: auto;
  padding: 8mm 2mm;
  color: #8a9aa3;
  font-size: 9pt;
}
.single-preview .a4-page-single {
  min-height: auto;
  padding: 24px;
  grid-template-columns: 70mm;
  grid-template-rows: 100mm;
  justify-content: center;
  align-content: center;
}
.loading, .empty {
  text-align: center;
  padding: 48px 16px;
  color: #5c6b75;
}

.print-sheet {
  padding: 16px;
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 16px;
}

/* 屏幕预览：一张 A4 */
.a4-page {
  width: 210mm;
  min-height: 297mm;
  box-sizing: border-box;
  padding: 18mm 25mm;
  background: #fff;
  box-shadow: 0 10px 32px rgba(20, 40, 60, 0.14);
  display: grid;
  grid-template-columns: 70mm 70mm;
  grid-template-rows: 100mm 100mm;
  gap: 16mm 20mm;
  justify-content: center;
  align-content: center;
}

.badge-slot {
  position: relative;
  width: 70mm;
  height: 100mm;
}
.empty-slot {
  visibility: hidden;
}

/* 裁切角标 */
.crop {
  position: absolute;
  width: 3mm;
  height: 3mm;
  border-color: #888;
  border-style: solid;
  z-index: 2;
  pointer-events: none;
}
.crop.tl { top: -0.4mm; left: -0.4mm; border-width: 0.4mm 0 0 0.4mm; }
.crop.tr { top: -0.4mm; right: -0.4mm; border-width: 0.4mm 0.4mm 0 0; }
.crop.bl { bottom: -0.4mm; left: -0.4mm; border-width: 0 0 0.4mm 0.4mm; }
.crop.br { bottom: -0.4mm; right: -0.4mm; border-width: 0 0.4mm 0.4mm 0; }

.badge-card {
  --accent: #1b7a4e;
  --accent-bg: #eef6f1;
  box-sizing: border-box;
  width: 70mm;
  height: 100mm;
  overflow: hidden;
  display: flex;
  flex-direction: column;
  background: #fff;
  border: 0.3mm solid #cfd8de;
  page-break-inside: avoid;
  break-inside: avoid;
}

.badge-head {
  background: var(--accent);
  color: #fff;
  padding: 2.2mm 2.5mm 2mm;
  text-align: center;
  flex-shrink: 0;
}
.factory {
  font-size: 10pt;
  font-weight: 800;
  letter-spacing: 0.02em;
  line-height: 1.2;
  max-height: 2.4em;
  overflow: hidden;
}
.head-sub {
  margin-top: 0.6mm;
  font-size: 6pt;
  opacity: 0.9;
  letter-spacing: 0.14em;
}

.badge-body {
  flex: 1;
  min-height: 0;
  padding: 2mm 3mm 1.2mm;
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
  gap: 0;
}
.name {
  font-size: 14pt;
  font-weight: 800;
  color: #1f2a33;
  line-height: 1.1;
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.type-pill {
  margin-top: 1.2mm;
  padding: 0.5mm 2.5mm;
  border-radius: 999px;
  border: 0.3mm solid var(--accent);
  background: var(--accent-bg);
  color: var(--accent);
  font-size: 7pt;
  font-weight: 700;
  max-width: 100%;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.meta-grid {
  width: 100%;
  margin-top: 1.6mm;
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 1.2mm;
  flex-shrink: 0;
}
.meta {
  background: #f4f7f9;
  border-radius: 1mm;
  padding: 0.8mm 1.5mm;
  text-align: left;
}
.meta .k {
  display: block;
  font-size: 5.5pt;
  color: #8a9aa3;
  line-height: 1.1;
}
.meta .v {
  display: block;
  margin-top: 0.2mm;
  font-size: 7.5pt;
  font-weight: 700;
  color: #1f2a33;
  word-break: break-all;
  line-height: 1.15;
  max-height: 2.3em;
  overflow: hidden;
}
.qr-wrap {
  margin-top: auto;
  margin-bottom: 0.4mm;
  padding: 1.2mm;
  border: 0.45mm solid var(--accent);
  border-radius: 2mm;
  background: var(--accent-bg);
  flex-shrink: 0;
}
.qr {
  width: 38mm;
  height: 38mm;
  display: block;
  background: #fff;
}
.code {
  margin-top: 1mm;
  font-size: 7.5pt;
  font-weight: 700;
  letter-spacing: 0.02em;
  word-break: break-all;
  line-height: 1.15;
  max-width: 100%;
  flex-shrink: 0;
}
.hint {
  margin-top: 0.3mm;
  font-size: 5.5pt;
  color: #6b7a85;
  flex-shrink: 0;
}
.badge-foot {
  display: flex;
  justify-content: space-between;
  padding: 1.1mm 2.5mm;
  border-top: 0.3mm solid #e8eef2;
  font-size: 5.5pt;
  color: #6b7a85;
  background: #fafbfc;
  flex-shrink: 0;
}

@media print {
  .no-print,
  .no-print-shell,
  .dialog-panel { display: none !important; }

  .badge-print-root,
  .badge-print-root.compact-mode,
  .badge-print-root.auto-print-mode {
    position: static !important;
    inset: auto !important;
    display: block !important;
    background: #fff !important;
    overflow: visible !important;
    z-index: auto !important;
    padding: 0 !important;
  }
  .print-sheet,
  .print-sheet.single-preview {
    padding: 0 !important;
    gap: 0 !important;
    width: auto !important;
    margin: 0 !important;
    background: #fff !important;
    border-radius: 0 !important;
    box-shadow: none !important;
  }
  .print-sheet.screen-hidden {
    position: static !important;
    left: auto !important;
    width: auto !important;
    opacity: 1 !important;
    pointer-events: auto !important;
  }
  .a4-page-single {
    width: 210mm !important;
    height: 297mm !important;
    min-height: 297mm !important;
    padding: 18mm 25mm !important;
    background: #fff !important;
    box-shadow: none !important;
  }
  .a4-page {
    width: 210mm;
    height: 297mm;
    min-height: 297mm;
    margin: 0;
    padding: 18mm 25mm;
    box-shadow: none !important;
    page-break-after: always;
    break-after: page;
  }
  .a4-page:last-child {
    page-break-after: auto;
    break-after: auto;
  }
  .badge-card {
    border-color: #bbb;
    -webkit-print-color-adjust: exact !important;
    print-color-adjust: exact !important;
  }
  .badge-head,
  .type-pill,
  .qr-wrap,
  .meta {
    -webkit-print-color-adjust: exact !important;
    print-color-adjust: exact !important;
  }
}
</style>

<!-- 打印时隐藏页面其余内容，只出工牌 -->
<style>
@media print {
  @page {
    size: A4 portrait;
    margin: 0;
  }
  body.badge-printing > *:not(.badge-print-root) {
    display: none !important;
  }
  body.badge-printing {
    margin: 0 !important;
    background: #fff !important;
  }
}
</style>
