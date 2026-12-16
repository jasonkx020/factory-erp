<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import {
  useAuthStore,
  usePermStore,
  approvalApi,
  reportApi,
  opsAssistApi,
  adminSpecialPath,
  ERP_HOME_SHORTCUTS,
  MES_HOME_SHORTCUTS,
  ERP_CAPABILITY_LABEL,
  MES_CAPABILITY_LABEL,
  filterModulesByOwner,
  capabilityMode,
  setCapabilityMode,
  isMenuVisibleForPlan,
  buildLeanIACards,
} from '@erp/shared'

type Row = Record<string, unknown>
type KpiDrill = { domain?: string; module?: string; path?: string }
type Kpi = { key: string; title: string; value: unknown; unit?: string; drill?: KpiDrill }
type Shortcut = { domain: string; module: string; title: string; desc: string }

const auth = useAuthStore()
const perm = usePermStore()
const router = useRouter()

const loading = ref(false)
const asOf = ref('')
const bossKpis = ref<Kpi[]>([])
const productionKpis = ref<Kpi[]>([])
const dailyKpis = ref<Kpi[]>([])
const pendingApproval = ref(0)
const opsAlerts = ref<Array<{ code?: string; level?: string; title?: string; hint?: string }>>([])
const opsBrief = ref('')
const opsMetrics = ref<Record<string, unknown>>({})

const greeting = computed(() => {
  const name = auth.user?.name || auth.user?.login_name || '管理员'
  const h = new Date().getHours()
  const slot = h < 12 ? '上午好' : h < 18 ? '下午好' : '晚上好'
  return `${slot}，${name}`
})

const allowed = computed(() => {
  const set = new Set<string>()
  for (const d of perm.visibleMenus) {
    for (const m of d.modules) set.add(`${d.domain}::${m}`)
  }
  return set
})

const tenantPlan = computed(() => auth.user?.tenant_plan || 'lean')

function visibleShortcuts(list: Shortcut[]) {
  const plan = tenantPlan.value
  return list.filter(
    (s) =>
      isMenuVisibleForPlan(s.domain, s.module, plan) &&
      allowed.value.has(`${s.domain}::${s.module}`),
  )
}

const erpShortcuts = computed(() => visibleShortcuts(ERP_HOME_SHORTCUTS))
const mesShortcuts = computed(() => visibleShortcuts(MES_HOME_SHORTCUTS))

const showErpLane = computed(() => capabilityMode.value !== 'mes' && erpShortcuts.value.length > 0)
const showMesLane = computed(() => capabilityMode.value !== 'erp' && mesShortcuts.value.length > 0)

const domainCards = computed(() =>
  perm.visibleMenus
    .map((d) => ({
      domain: d.domain,
      modules: filterModulesByOwner(d.modules, capabilityMode.value).filter((m) =>
        isMenuVisibleForPlan(d.domain, m, tenantPlan.value),
      ),
    }))
    .filter((d) => d.modules.length > 0),
)

const leanIACards = computed(() =>
  tenantPlan.value === 'full' ? [] : buildLeanIACards(domainCards.value),
)

function fmt(v: unknown) {
  if (v == null || v === '') return '—'
  if (typeof v === 'number') return Number.isInteger(v) ? String(v) : v.toFixed(2)
  return String(v)
}

function toKpis(list: Row[] | undefined): Kpi[] {
  return (list || []).map((k) => {
    const drillRaw = k.drill as KpiDrill | undefined
    return {
      key: String(k.key || k.metric || k.title || ''),
      title: String(k.title || k.item || k.metric || k.key || ''),
      value: k.value ?? k.amount,
      unit: k.unit ? String(k.unit) : undefined,
      drill: drillRaw?.path || drillRaw?.domain ? drillRaw : undefined,
    }
  })
}

function toKpisFromSummary(s: Row, labels: Record<string, string>): Kpi[] {
  return Object.entries(labels).map(([key, title]) => ({
    key,
    title,
    value: s[key],
    unit: key.includes('amount') || key.includes('balance') || key.includes('cash') ? '元' : undefined,
  }))
}

async function loadDashboard() {
  loading.value = true
  try {
    const today = new Date().toISOString().slice(0, 10)
    const [bossRes, prodRes, dailyRes, apprRes, healthRes, alertRes, briefRes] = await Promise.allSettled([
      reportApi.boss(),
      reportApi.production(),
      reportApi.daily(today),
      approvalApi.tasks(),
      opsAssistApi.health(),
      opsAssistApi.alerts(),
      opsAssistApi.dailyBrief(),
    ])
    if (healthRes.status === 'fulfilled' && healthRes.value.code === 1) {
      opsMetrics.value = (healthRes.value.data as { metrics?: Record<string, unknown> })?.metrics || {}
    }
    if (alertRes.status === 'fulfilled' && alertRes.value.code === 1) {
      opsAlerts.value = ((alertRes.value.data as { alerts?: typeof opsAlerts.value })?.alerts) || []
    }
    if (briefRes.status === 'fulfilled' && briefRes.value.code === 1) {
      opsBrief.value = String((briefRes.value.data as { summary?: string })?.summary || '')
    }

    if (bossRes.status === 'fulfilled' && bossRes.value.code === 1) {
      const data = (bossRes.value.data as Row) || {}
      bossKpis.value = toKpis((data.kpis as Row[]) || (data.list as Row[]))
      asOf.value = String(data.as_of || '')
    } else {
      bossKpis.value = []
    }

    if (prodRes.status === 'fulfilled' && prodRes.value.code === 1) {
      const data = (prodRes.value.data as Row) || {}
      productionKpis.value = toKpis(data.list as Row[])
      if (!asOf.value) asOf.value = String(data.as_of || '')
    } else {
      productionKpis.value = []
    }

    if (dailyRes.status === 'fulfilled' && dailyRes.value.code === 1) {
      const data = (dailyRes.value.data as Row) || {}
      const s = (data.summary as Row) || ((data.list as Row[]) || [])[0] || {}
      dailyKpis.value = toKpisFromSummary(s, {
        sales_amount: '今日销售额',
        sales_orders: '今日销售单',
        report_works: '今日报工单',
        report_qty: '今日报工量',
        stock_in: '今日入库',
        stock_out: '今日出库',
      })
    } else {
      dailyKpis.value = []
    }

    if (apprRes.status === 'fulfilled' && apprRes.value.code === 1) {
      pendingApproval.value = ((apprRes.value.data as { list?: unknown[] })?.list || []).length
    } else {
      pendingApproval.value = 0
    }
  } finally {
    loading.value = false
  }
}

function open(domain: string, module: string) {
  const special = adminSpecialPath(domain, module)
  if (special) {
    router.push(special)
    return
  }
  router.push(`/m/${encodeURIComponent(domain)}/${encodeURIComponent(module)}`)
}

function goReport(section: string) {
  router.push(`/report/hub/${section}`)
}

function openKpi(k: Kpi) {
  if (k.drill?.path) {
    router.push(k.drill.path)
    return
  }
  if (k.drill?.domain && k.drill?.module) {
    open(k.drill.domain, k.drill.module)
    return
  }
  goReport('boss')
}

function openLeanGroup(g: { domains: string[]; modules: Array<{ domain: string; module: string }> }) {
  const first = g.modules[0]
  if (first) open(first.domain, first.module)
}

function enterCapability(mode: 'erp' | 'mes', fallback?: Shortcut) {
  setCapabilityMode(mode)
  if (fallback) {
    open(fallback.domain, fallback.module)
  }
}

onMounted(loadDashboard)
</script>

<template>
  <div v-loading="loading" class="dashboard">
    <header class="dash-head">
      <div>
        <h2 class="title">工作台</h2>
        <p class="greeting">{{ greeting }}</p>
        <p class="lead">小厂闭环：过磅 → 过站 → 入库 → 计件 → 发薪 → 基本账；顶栏可切换 ERP / MES。</p>
        <p v-if="asOf" class="as-of">数据截止：{{ asOf }} · 套餐 {{ tenantPlan }}</p>
      </div>
      <div class="head-actions">
        <el-button @click="goReport('boss')">老板驾驶舱</el-button>
        <el-button @click="goReport('production-board')">生产看板</el-button>
        <el-button :loading="loading" @click="loadDashboard">刷新</el-button>
      </div>
    </header>

    <section v-if="opsBrief || opsAlerts.length" class="ops-assist">
      <h3 class="ops-title">运营助手（只读建议）</h3>
      <p v-if="opsBrief" class="ops-brief">{{ opsBrief }}</p>
      <ul v-if="opsAlerts.length" class="ops-alerts">
        <li v-for="(a, i) in opsAlerts" :key="a.code || i" :class="a.level || 'info'">
          <strong>{{ a.title }}</strong>
          <span v-if="a.hint"> — {{ a.hint }}</span>
        </li>
      </ul>
      <p v-if="Object.keys(opsMetrics).length" class="ops-metrics">
        待入库 {{ opsMetrics.pending_inbound ?? '—' }} ·
        未闭环过磅 {{ opsMetrics.open_weigh_tickets ?? '—' }} ·
        今日日结 {{ opsMetrics.piecework_day_today ?? '—' }} ·
        待同步发薪 {{ opsMetrics.unsynced_piecework ?? '—' }}
      </p>
    </section>

    <section class="cap-lanes">
      <article v-if="showErpLane" class="cap-lane erp">
        <header class="lane-head">
          <div>
            <span class="lane-badge erp">ERP</span>
            <h3 class="lane-title">{{ ERP_CAPABILITY_LABEL }}</h3>
            <p class="lane-desc">订单、结算、计划、财务与审批——工厂经营侧能力</p>
          </div>
          <el-button type="primary" plain @click="enterCapability('erp', erpShortcuts[0])">进入 ERP</el-button>
        </header>
        <div class="lane-grid">
          <button
            v-for="s in erpShortcuts"
            :key="'e-' + s.module"
            type="button"
            class="lane-card"
            @click="open(s.domain, s.module)"
          >
            <span class="lane-card-title">{{ s.title }}</span>
            <span class="lane-card-desc">{{ s.desc }}</span>
          </button>
        </div>
      </article>

      <article v-if="showMesLane" class="cap-lane mes">
        <header class="lane-head">
          <div>
            <span class="lane-badge mes">MES</span>
            <h3 class="lane-title">{{ MES_CAPABILITY_LABEL }}</h3>
            <p class="lane-desc">过磅、工艺、过站、板码与质检——车间现场侧能力</p>
          </div>
          <el-button type="success" plain @click="enterCapability('mes', mesShortcuts[0])">进入 MES</el-button>
        </header>
        <div class="lane-grid">
          <button
            v-for="s in mesShortcuts"
            :key="'m-' + s.module"
            type="button"
            class="lane-card"
            @click="open(s.domain, s.module)"
          >
            <span class="lane-card-title">{{ s.title }}</span>
            <span class="lane-card-desc">{{ s.desc }}</span>
          </button>
        </div>
      </article>
    </section>

    <section v-if="capabilityMode !== 'mes'" class="section">
      <h3 class="section-title">经营指标（点击下钻）</h3>
      <el-row v-if="bossKpis.length" :gutter="12">
        <el-col v-for="k in bossKpis" :key="k.key" :xs="12" :sm="12" :md="6">
          <el-card shadow="never" class="kpi-card kpi-click" @click="openKpi(k)">
            <div class="kpi-label">{{ k.title }}</div>
            <div class="kpi-value">
              {{ fmt(k.value) }}<span v-if="k.unit" class="kpi-unit">{{ k.unit }}</span>
            </div>
            <div v-if="k.drill?.module" class="kpi-drill">→ {{ k.drill.module }}</div>
          </el-card>
        </el-col>
      </el-row>
      <el-empty v-else description="暂无经营指标（请确认报表权限或演示数据）" :image-size="64" />
    </section>

    <section v-if="capabilityMode !== 'erp'" class="section">
      <h3 class="section-title">生产运行</h3>
      <el-row v-if="productionKpis.length" :gutter="12">
        <el-col v-for="k in productionKpis" :key="k.key" :xs="12" :sm="8" :md="6" :lg="4">
          <el-card shadow="never" class="kpi-card kpi-card-prod">
            <div class="kpi-label">{{ k.title }}</div>
            <div class="kpi-value">{{ fmt(k.value) }}</div>
          </el-card>
        </el-col>
      </el-row>
      <el-empty v-else description="暂无生产指标" :image-size="64" />
    </section>

    <section v-if="dailyKpis.length && capabilityMode === 'all'" class="section">
      <h3 class="section-title">今日业务</h3>
      <el-row :gutter="12">
        <el-col v-for="k in dailyKpis" :key="k.key" :xs="12" :sm="8" :md="6" :lg="4">
          <el-card shadow="never" class="kpi-card kpi-card-daily">
            <div class="kpi-label">{{ k.title }}</div>
            <div class="kpi-value">
              {{ fmt(k.value) }}<span v-if="k.unit" class="kpi-unit">{{ k.unit }}</span>
            </div>
          </el-card>
        </el-col>
      </el-row>
    </section>

    <el-row :gutter="12" class="section">
      <el-col :xs="24" :md="12">
        <el-card shadow="never">
          <template #header>待办与快捷入口</template>
          <div class="quick-grid">
            <div class="quick-item click" @click="open('审批中心', '审批任务')">
              <span class="quick-label">审批待办</span>
              <span class="quick-value">{{ pendingApproval }}</span>
            </div>
            <div class="quick-item click" @click="goReport('daily')">
              <span class="quick-label">日统计报表</span>
              <span class="quick-value link">查看</span>
            </div>
            <div class="quick-item click" @click="goReport('live')">
              <span class="quick-label">生产实况</span>
              <span class="quick-value link">查看</span>
            </div>
            <div class="quick-item click" @click="open('系统管理', '业务闭环')">
              <span class="quick-label">业务闭环演示</span>
              <span class="quick-value link">进入</span>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :xs="24" :md="12">
        <el-card shadow="never">
          <template #header>权限中心</template>
          <div class="quick-actions">
            <el-button type="primary" @click="open('人事管理', '角色管理')">角色管理</el-button>
            <el-button @click="open('系统管理', '自定义权限')">自定义权限</el-button>
            <el-button @click="open('系统管理', '自定义菜单')">自定义菜单</el-button>
            <el-button @click="open('系统管理', '登录控制')">登录控制</el-button>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <section v-if="leanIACards.length" class="section">
      <h3 class="section-title">精简五组</h3>
      <div class="domain-grid">
        <div
          v-for="g in leanIACards"
          :key="g.title"
          class="domain-card click"
          @click="openLeanGroup(g)"
        >
          <div class="domain-name">{{ g.title }}</div>
          <div class="domain-meta">{{ g.hint }} · {{ g.count }} 项</div>
        </div>
      </div>
    </section>

    <section v-else class="section">
      <h3 class="section-title">功能模块</h3>
      <div class="domain-grid">
        <div
          v-for="d in domainCards"
          :key="d.domain"
          class="domain-card click"
          @click="open(d.domain, d.modules[0])"
        >
          <div class="domain-name">{{ d.domain }}</div>
          <div class="domain-meta">{{ d.modules.length }} 个模块</div>
        </div>
      </div>
    </section>
  </div>
</template>

<style scoped>
.dashboard {
  padding: 4px 2px 24px;
}
.dash-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 20px;
  flex-wrap: wrap;
}
.title {
  margin: 0 0 4px;
  font-size: 22px;
  font-weight: 600;
  color: #1a2b34;
}
.greeting {
  margin: 0;
  font-size: 14px;
  color: #5c6b75;
}
.lead {
  margin: 6px 0 0;
  font-size: 13px;
  color: #6b7c86;
}
.as-of {
  margin: 4px 0 0;
  font-size: 12px;
  color: #8a9aa3;
}
.ops-assist {
  margin-bottom: 16px;
  padding: 14px 16px;
  border-radius: 10px;
  background: #f4f8f7;
  border: 1px solid #d5e6e2;
}
.ops-title {
  margin: 0 0 8px;
  font-size: 15px;
  color: #1a2b34;
}
.ops-brief {
  margin: 0 0 8px;
  font-size: 13px;
  color: #3d4f57;
  line-height: 1.5;
}
.ops-alerts {
  margin: 0 0 8px;
  padding-left: 18px;
  font-size: 13px;
  color: #3d4f57;
}
.ops-alerts .warn { color: #b45309; }
.ops-metrics {
  margin: 0;
  font-size: 12px;
  color: #6b7c86;
}
.head-actions {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}
.cap-lanes {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
  margin-bottom: 22px;
}
.cap-lanes:has(> .cap-lane:only-child) {
  grid-template-columns: 1fr;
}
.cap-lane {
  padding: 16px;
  border-radius: 10px;
  border: 1px solid #e2e8ec;
  background: #fff;
}
.cap-lane.erp {
  border-color: #cfdced;
  background: linear-gradient(180deg, #f7fafc 0%, #fff 48%);
}
.cap-lane.mes {
  border-color: #cde8d6;
  background: linear-gradient(180deg, #f5fbf7 0%, #fff 48%);
}
.lane-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 12px;
}
.lane-badge {
  display: inline-block;
  font-size: 11px;
  font-weight: 700;
  letter-spacing: 0.4px;
  padding: 3px 7px;
  border-radius: 3px;
  margin-bottom: 6px;
}
.lane-badge.erp {
  background: #e8eef8;
  color: #3d5a80;
}
.lane-badge.mes {
  background: #e6f4ea;
  color: #1e7a3c;
}
.lane-title {
  margin: 0;
  font-size: 16px;
  font-weight: 700;
  color: #24353f;
}
.lane-desc {
  margin: 4px 0 0;
  font-size: 12px;
  color: #7a8a94;
}
.lane-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(132px, 1fr));
  gap: 8px;
}
.lane-card {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 4px;
  padding: 10px 12px;
  border: 1px solid #e6edf2;
  border-radius: 8px;
  background: rgba(255, 255, 255, 0.9);
  text-align: left;
  cursor: pointer;
}
.lane-card:hover {
  border-color: #0d7a6f;
}
.cap-lane.erp .lane-card:hover {
  border-color: #3d5a80;
}
.cap-lane.mes .lane-card:hover {
  border-color: #1e7a3c;
}
.lane-card-title {
  font-size: 13px;
  font-weight: 600;
  color: #2c3e50;
}
.lane-card-desc {
  font-size: 11px;
  color: #8a9aa3;
  line-height: 1.35;
}
.section {
  margin-bottom: 20px;
}
.section-title {
  margin: 0 0 10px;
  font-size: 15px;
  font-weight: 600;
  color: #334;
}
.kpi-card {
  margin-bottom: 12px;
  border: 1px solid #e8eef2;
  background: linear-gradient(180deg, #fff 0%, #fafcfd 100%);
}
.kpi-card-prod {
  border-color: #d4e8f7;
}
.kpi-card-daily {
  border-color: #e8f5e9;
}
.kpi-label {
  color: #8a9aa3;
  font-size: 12px;
}
.kpi-value {
  margin-top: 8px;
  font-size: 24px;
  font-weight: 600;
  color: #0d7a6f;
  line-height: 1.2;
}
.kpi-click {
  cursor: pointer;
}
.kpi-click:hover {
  border-color: #0d7a6f;
}
.kpi-drill {
  margin-top: 6px;
  font-size: 12px;
  color: #6b7c85;
}
.kpi-unit {
  margin-left: 4px;
  font-size: 13px;
  font-weight: 400;
  color: #8a9aa3;
}
.quick-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 10px;
}
.quick-item {
  padding: 12px 14px;
  border: 1px solid #e8eef2;
  border-radius: 8px;
  background: #fafcfd;
}
.quick-item.click {
  cursor: pointer;
}
.quick-item.click:hover {
  border-color: #0d7a6f;
}
.quick-label {
  display: block;
  font-size: 12px;
  color: #8a9aa3;
}
.quick-value {
  display: block;
  margin-top: 4px;
  font-size: 20px;
  font-weight: 600;
  color: #0d7a6f;
}
.quick-value.link {
  font-size: 14px;
}
.quick-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}
.domain-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(140px, 1fr));
  gap: 10px;
}
.domain-card {
  padding: 12px 14px;
  border: 1px solid #d5dde3;
  border-radius: 8px;
  background: #fff;
}
.domain-card.click {
  cursor: pointer;
}
.domain-card.click:hover {
  border-color: #0d7a6f;
}
.domain-name {
  font-weight: 600;
  font-size: 14px;
  color: #334;
}
.domain-meta {
  margin-top: 4px;
  font-size: 12px;
  color: #8a9aa3;
}
@media (max-width: 900px) {
  .cap-lanes {
    grid-template-columns: 1fr;
  }
}
@media (max-width: 768px) {
  .kpi-value {
    font-size: 20px;
  }
  .quick-grid {
    grid-template-columns: 1fr;
  }
  .lane-head {
    flex-direction: column;
  }
}
</style>
