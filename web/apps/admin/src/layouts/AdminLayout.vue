<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  useAuthStore,
  usePermStore,
  portalHomeUrl,
  adminSpecialPath,
  adminModuleForPath,
  isAdminModuleActive,
  buildSidebarGroups,
  isDeliveryOnlineModule,
  isMenuVisibleForPlan,
  OFFLINE_MENU_BADGE,
  moduleOwner,
  moduleOwnerBadge,
  capabilityLabel,
  filterModulesByOwner,
  domainHasOwner,
  capabilityMode,
  setCapabilityMode as persistCapabilityMode,
  type CapabilityMode,
} from '@erp/shared'
import { ElMessage } from 'element-plus'
import NotifyBell from '../components/NotifyBell.vue'
import { useIsCompact, useIsMobile } from '../composables/useMediaQuery'
import { displayModuleTitle, loadCarrierCodeUnit, useCarrierCodeLabel } from '../composables/useCarrierCodeLabel'

const auth = useAuthStore()
const perm = usePermStore()
const route = useRoute()
const router = useRouter()
const portalUrl = portalHomeUrl()
const menuFilter = ref('')
const activeDomain = ref('')
const isMobile = useIsMobile()
const isCompact = useIsCompact()
const sideDrawerOpen = ref(false)
const topMenusEl = ref<HTMLElement | null>(null)
const measureEl = ref<HTMLElement | null>(null)
const menusWidth = ref(0)
const homeWidth = ref(0)
const moreWidth = ref(0)
const domainWidths = ref<number[]>([])

let menusRo: ResizeObserver | null = null

function measureItems() {
  const nav = topMenusEl.value
  const row = measureEl.value
  if (nav) {
    const w = nav.clientWidth
    if (w > 0) menusWidth.value = w
  }
  if (!row) return
  const kids = row.children
  if (kids.length < 2) return
  homeWidth.value = (kids[0] as HTMLElement).offsetWidth
  moreWidth.value = (kids[kids.length - 1] as HTMLElement).offsetWidth
  const dw: number[] = []
  for (let i = 1; i < kids.length - 1; i++) {
    dw.push((kids[i] as HTMLElement).offsetWidth)
  }
  domainWidths.value = dw
}

onMounted(() => {
  void loadCarrierCodeUnit()
  if (auth.accessToken && (!auth.roles.length || !auth.permissions.length)) {
    void auth.fetchMe()
  }
  void nextTick().then(measureItems)
  if (typeof ResizeObserver === 'undefined' || !topMenusEl.value) return
  menusRo = new ResizeObserver(() => {
    measureItems()
  })
  menusRo.observe(topMenusEl.value)
})

onUnmounted(() => {
  menusRo?.disconnect()
  menusRo = null
})

const tenantPlan = computed(() => auth.user?.tenant_plan || 'lean')

const menus = computed(() => {
  const mode = capabilityMode.value
  const plan = tenantPlan.value
  return perm.visibleMenus
    .map((d) => ({
      domain: d.domain,
      modules: filterModulesByOwner(d.modules, mode).filter((m) =>
        isMenuVisibleForPlan(d.domain, m, plan),
      ),
    }))
    .filter((d) => d.modules.length > 0 && domainHasOwner(d.modules, mode))
})

const domainIcons: Record<string, string> = {
  销售管理: '🛒',
  客户管理: '👥',
  采购管理: '📦',
  生产管理: '🏭',
  库存管理: '📒',
  产品管理: '🏷️',
  固定资产管理: '🏗️',
  财务管理: '💰',
  工资管理: '💵',
  人事管理: '👤',
  统计报表: '📊',
  审批管理: '✅',
  系统管理: '⚙️',
  种植管理: '🌱',
}

const crumb = computed(() => {
  if (route.path === '/account') return '个人中心'
  const d = route.params.domain as string
  const m = route.params.module as string
  if (d && m) {
    const domain = decodeURIComponent(d)
    const mod = decodeURIComponent(m)
    return `${moduleOwnerBadge(domain, mod)} · ${domain} / ${displayModuleTitle(mod)}`
  }
  const hit = adminModuleForPath(route.path)
  if (hit) {
    return `${moduleOwnerBadge(hit.domain, hit.module)} · ${hit.domain} / ${displayModuleTitle(hit.module)}`
  }
  if (route.path === '/' || route.path === '') return '工作台'
  return activeDomain.value || '工作台'
})

const currentDomain = computed(() => {
  if (activeDomain.value) return activeDomain.value
  const hit = adminModuleForPath(route.path)
  if (hit) return hit.domain
  const d = route.params.domain as string
  if (d) return decodeURIComponent(d)
  return ''
})

const sidebarGroups = computed(() => {
  const domain = currentDomain.value
  if (!domain) return []
  const entry = menus.value.find((x) => x.domain === domain)
  if (!entry) return []
  const q = menuFilter.value.trim()
  const mods = q
    ? entry.modules.filter((m) => m.includes(q))
    : entry.modules
  return buildSidebarGroups(domain, mods, tenantPlan.value)
})

function setCapabilityMode(mode: CapabilityMode) {
  persistCapabilityMode(mode)
  menuFilter.value = ''
  if (mode === 'all') return
  if (!activeDomain.value) return
  const entry = menus.value.find((x) => x.domain === activeDomain.value)
  if (!entry?.modules.length) {
    activeDomain.value = ''
    router.push('/')
    return
  }
  const hit = adminModuleForPath(route.path)
  const mod = hit?.module || (route.params.module ? decodeURIComponent(String(route.params.module)) : '')
  if (mod && moduleOwner(activeDomain.value, mod) !== mode) {
    goModule(activeDomain.value, entry.modules[0])
  }
}

const showSidebar = computed(() => currentDomain.value !== '' && route.path !== '/' && route.path !== '')

const visibleDomainCount = computed(() => {
  const n = menus.value.length
  if (n === 0) return 0
  const w = menusWidth.value
  const widths = domainWidths.value
  // Prefer showing everything until we have a real measurement.
  if (w <= 0 || widths.length !== n) return n
  let labeled = homeWidth.value
  for (const dw of widths) labeled += dw
  if (labeled <= w) return n
  let used = homeWidth.value + moreWidth.value
  let count = 0
  for (const dw of widths) {
    if (used + dw <= w) {
      used += dw
      count++
    } else {
      break
    }
  }
  return count
})

const topDomains = computed(() => {
  const all = menus.value
  const count = visibleDomainCount.value
  if (count >= all.length) return all
  const visible = all.slice(0, count)
  const current = currentDomain.value
  if (!current || visible.some((d) => d.domain === current)) return visible
  const extra = all.find((d) => d.domain === current)
  if (!extra || count < 1) return visible
  return [...visible.slice(0, count - 1), extra]
})

const moreDomains = computed(() => {
  const shown = new Set(topDomains.value.map((d) => d.domain))
  return menus.value.filter((d) => !shown.has(d.domain))
})

watch(
  [menus, isMobile],
  async () => {
    await nextTick()
    measureItems()
  },
)

watch(
  () => route.path,
  (path) => {
    sideDrawerOpen.value = false
    const hit = adminModuleForPath(path)
    if (hit) {
      activeDomain.value = hit.domain
      return
    }
    const d = route.params.domain as string
    if (d) activeDomain.value = decodeURIComponent(d)
    else if (path === '/' || path === '' || path === '/account') activeDomain.value = ''
  },
  { immediate: true },
)

function selectDomain(domain: string) {
  activeDomain.value = domain
  menuFilter.value = ''
  const entry = menus.value.find((x) => x.domain === domain)
  const first = entry?.modules?.[0]
  if (first) goModule(domain, first)
  if (isMobile.value) sideDrawerOpen.value = true
}

function goHome() {
  activeDomain.value = ''
  menuFilter.value = ''
  sideDrawerOpen.value = false
  router.push('/')
}

function goModule(domain: string, module: string) {
  activeDomain.value = domain
  if (!isMenuVisibleForPlan(domain, module, tenantPlan.value)) {
    ElMessage.warning(`${module} 不在当前套餐（${tenantPlan.value}）范围内`)
    return
  }
  const special = adminSpecialPath(domain, module)
  if (special) {
    router.push(special)
    return
  }
  router.push(`/m/${encodeURIComponent(domain)}/${encodeURIComponent(module)}`)
}

function moduleOffline(domain: string, module: string) {
  // lean 已在 menus 中过滤；full 下对未开放项仍可提示
  return tenantPlan.value === 'full' && !isDeliveryOnlineModule(domain, module, 'full')
}

function ownerBadge(domain: string, module: string) {
  return moduleOwnerBadge(domain, module)
}

function ownerClass(domain: string, module: string) {
  return moduleOwner(domain, module) === 'mes' ? 'owner-badge mes' : 'owner-badge erp'
}

function moduleActive(domain: string, module: string) {
  const rd = route.params.domain ? decodeURIComponent(String(route.params.domain)) : undefined
  const rm = route.params.module ? decodeURIComponent(String(route.params.module)) : undefined
  return isAdminModuleActive(domain, module, route.path, rd, rm)
}

function domainActive(domain: string) {
  return currentDomain.value === domain
}

function logout() {
  auth.logout()
  router.replace('/login')
}

const userLabel = computed(() => auth.user?.name || auth.user?.login_name || '用户')

function onUserCommand(cmd: string) {
  if (cmd === 'account') {
    router.push('/account')
    return
  }
  if (cmd === 'portal') {
    window.location.href = portalUrl
    return
  }
  if (cmd === 'logout') logout()
}

function openSideDrawer() {
  if (!showSidebar.value) {
    ElMessage.info('请先选择业务域')
    return
  }
  sideDrawerOpen.value = true
}
</script>

<template>
  <div class="admin-shell" :class="{ 'is-mobile': isMobile, 'is-compact': isCompact }">
    <header class="top-nav">
      <button
        v-if="isMobile"
        type="button"
        class="menu-toggle"
        title="菜单"
        aria-label="打开侧栏菜单"
        @click="openSideDrawer"
      >
        ☰
      </button>

      <button type="button" class="brand" @click="goHome" title="工作台">
        <img class="brand-logo" src="/logo.png" alt="" width="28" height="28" />
        <span v-if="!isMobile" class="brand-text">{{ capabilityMode === 'mes' ? '现场 MES' : capabilityMode === 'erp' ? '经营 ERP' : '加工厂' }}</span>
        <span v-if="!isMobile" class="brand-mark" :class="capabilityMode">{{ capabilityMode === 'mes' ? 'MES' : capabilityMode === 'erp' ? 'ERP' : '全部' }}</span>
      </button>

      <nav ref="topMenusEl" class="top-menus">
        <div ref="measureEl" class="top-menus-measure" aria-hidden="true">
          <button type="button" tabindex="-1" class="top-item">
            <span class="ico">🏠</span>
            <span class="lbl">工作台</span>
          </button>
          <button v-for="d in menus" :key="'m-' + d.domain" type="button" tabindex="-1" class="top-item">
            <span class="ico">{{ domainIcons[d.domain] || '📁' }}</span>
            <span class="lbl">{{ d.domain.replace(/管理$/, '') }}</span>
          </button>
          <button type="button" tabindex="-1" class="top-item more-item">
            <span class="ico">⋯</span>
            <span class="lbl">更多</span>
          </button>
        </div>
        <button
          type="button"
          class="top-item"
          :class="{ active: !currentDomain && (route.path === '/' || route.path === '') }"
          @click="goHome"
        >
          <span class="ico">🏠</span>
          <span class="lbl">工作台</span>
        </button>
        <button
          v-for="d in topDomains"
          :key="d.domain"
          type="button"
          class="top-item"
          :class="{ active: domainActive(d.domain) }"
          :title="d.domain"
          @click="selectDomain(d.domain)"
        >
          <span class="ico">{{ domainIcons[d.domain] || '📁' }}</span>
          <span class="lbl">{{ d.domain.replace(/管理$/, '') }}</span>
        </button>
        <el-dropdown
          v-if="moreDomains.length"
          trigger="click"
          placement="bottom-end"
          teleported
          popper-class="admin-more-domains-popper"
          class="more-dropdown"
          @command="selectDomain"
        >
          <button
            type="button"
            class="top-item more-item"
            :class="{ active: moreDomains.some((d) => domainActive(d.domain)) }"
            title="更多业务域"
          >
            <span class="ico">⋯</span>
            <span class="lbl">更多</span>
          </button>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item
                v-for="d in moreDomains"
                :key="d.domain"
                :command="d.domain"
                :class="{ 'is-overflow-active': domainActive(d.domain) }"
              >
                <span class="more-opt">
                  <span class="more-opt-ico">{{ domainIcons[d.domain] || '📁' }}</span>
                  <span>{{ d.domain }}</span>
                </span>
              </el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </nav>

      <div class="top-right">
        <div class="cap-switch" role="group" aria-label="能力模式">
          <button type="button" class="cap-btn" :class="{ on: capabilityMode === 'all' }" title="显示全部菜单" @click="setCapabilityMode('all')">全部</button>
          <button type="button" class="cap-btn erp" :class="{ on: capabilityMode === 'erp' }" title="仅经营 · ERP" @click="setCapabilityMode('erp')">ERP</button>
          <button type="button" class="cap-btn mes" :class="{ on: capabilityMode === 'mes' }" title="仅现场 · MES" @click="setCapabilityMode('mes')">MES</button>
        </div>
        <a v-if="!isMobile" class="portal-link" :href="portalUrl" title="返回入口">
          <span class="portal-ico" aria-hidden="true">⌂</span>
          <span v-if="!isCompact" class="portal-text">入口</span>
        </a>
        <NotifyBell />
        <el-dropdown trigger="click" @command="onUserCommand">
          <button type="button" class="user-trigger" :title="userLabel">
            <span class="user-name">{{ userLabel }}</span>
            <span class="user-caret">▾</span>
          </button>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item command="account">个人中心</el-dropdown-item>
              <el-dropdown-item v-if="isMobile || isCompact" command="portal">返回入口</el-dropdown-item>
              <el-dropdown-item command="logout" divided>退出登录</el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>
      </div>
    </header>

    <div class="body">
      <!-- Desktop fixed sidebar -->
      <aside v-if="showSidebar && !isMobile" class="side-nav">
        <div class="side-head">
          <div class="side-domain">
            {{ currentDomain }}
            <span v-if="capabilityMode !== 'all'" class="side-cap" :class="capabilityMode">{{ capabilityLabel(capabilityMode) }}</span>
          </div>
          <el-input
            v-model="menuFilter"
            clearable
            size="small"
            placeholder="搜索菜单…"
            class="side-search"
          />
        </div>
        <nav class="side-groups">
          <div v-for="g in sidebarGroups" :key="g.title" class="side-group">
            <div class="group-title">{{ g.title }}</div>
            <a
              v-for="m in g.modules"
              :key="m"
              href="#"
              class="side-link"
              :class="{
                active: moduleActive(currentDomain, m),
                iam: perm.isIamModule(m),
                offline: moduleOffline(currentDomain, m),
              }"
              @click.prevent="goModule(currentDomain, m)"
            >
              <span class="side-link-text">{{ displayModuleTitle(m) }}</span>
              <span class="side-badges">
                <span :class="ownerClass(currentDomain, m)">{{ ownerBadge(currentDomain, m) }}</span>
                <span v-if="moduleOffline(currentDomain, m)" class="offline-badge">{{ OFFLINE_MENU_BADGE }}</span>
              </span>
            </a>
          </div>
          <div v-if="!sidebarGroups.length" class="side-empty">无匹配菜单</div>
        </nav>
      </aside>

      <div class="main">
        <div class="crumb-bar">
          <span class="crumb">{{ crumb }}</span>
        </div>
        <main class="content" :class="{ 'full-width': !showSidebar || isMobile }">
          <router-view />
        </main>
      </div>
    </div>

    <!-- Mobile side menu drawer -->
    <el-drawer
      v-model="sideDrawerOpen"
      direction="ltr"
      size="280px"
      :with-header="true"
      title="功能菜单"
      class="side-drawer"
    >
      <div class="side-head drawer-head">
        <div class="side-domain">
          {{ currentDomain || '未选择业务域' }}
          <span v-if="capabilityMode !== 'all'" class="side-cap" :class="capabilityMode">{{ capabilityLabel(capabilityMode) }}</span>
        </div>
        <el-input
          v-if="showSidebar"
          v-model="menuFilter"
          clearable
          size="small"
          placeholder="搜索菜单…"
          class="side-search"
        />
      </div>
      <nav v-if="showSidebar" class="side-groups drawer-groups">
        <div v-for="g in sidebarGroups" :key="g.title" class="side-group">
          <div class="group-title">{{ g.title }}</div>
          <a
            v-for="m in g.modules"
            :key="m"
            href="#"
            class="side-link"
            :class="{
              active: moduleActive(currentDomain, m),
              iam: perm.isIamModule(m),
              offline: moduleOffline(currentDomain, m),
            }"
            @click.prevent="goModule(currentDomain, m)"
          >
            <span class="side-link-text">{{ displayModuleTitle(m) }}</span>
            <span class="side-badges">
              <span :class="ownerClass(currentDomain, m)">{{ ownerBadge(currentDomain, m) }}</span>
              <span v-if="moduleOffline(currentDomain, m)" class="offline-badge">{{ OFFLINE_MENU_BADGE }}</span>
            </span>
          </a>
        </div>
        <div v-if="!sidebarGroups.length" class="side-empty">无匹配菜单</div>
      </nav>
      <div v-else class="side-empty">请先从顶部选择业务域</div>
    </el-drawer>
  </div>
</template>

<style scoped>
.admin-shell {
  display: flex;
  flex-direction: column;
  height: 100vh;
  overflow: hidden;
  background: var(--shell-page-bg);
}

.top-nav {
  height: var(--top-nav-h);
  flex-shrink: 0;
  display: flex;
  align-items: stretch;
  background: var(--shell-top);
  color: var(--shell-top-text);
  z-index: 20;
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.25);
}
.menu-toggle {
  width: 44px;
  flex-shrink: 0;
  border: 0;
  background: var(--shell-top-deep);
  color: #fff;
  font-size: 20px;
  cursor: pointer;
}
.brand {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 0 14px;
  border: 0;
  background: var(--shell-top-deep);
  color: #fff;
  cursor: pointer;
  flex-shrink: 0;
}
.brand-logo {
  width: 28px;
  height: 28px;
  border-radius: 6px;
  object-fit: contain;
  background: #fff;
  flex-shrink: 0;
}
.brand-mark {
  background: var(--shell-accent);
  color: #fff;
  font-size: 11px;
  font-weight: 700;
  padding: 3px 6px;
  border-radius: 3px;
  letter-spacing: 0.5px;
}
.brand-mark.erp {
  background: var(--shell-erp);
}
.brand-mark.mes {
  background: var(--shell-mes);
}
.brand-mark.all {
  background: var(--shell-accent);
}
.brand-text {
  font-size: 13px;
  font-weight: 600;
  white-space: nowrap;
}
.cap-switch {
  display: inline-flex;
  align-items: center;
  padding: 2px;
  border-radius: 6px;
  background: rgba(0, 0, 0, 0.22);
  border: 1px solid rgba(255, 255, 255, 0.08);
}
.cap-btn {
  border: 0;
  background: transparent;
  color: var(--shell-top-muted);
  font-size: 11px;
  font-weight: 600;
  line-height: 1;
  padding: 6px 8px;
  border-radius: 4px;
  cursor: pointer;
  white-space: nowrap;
}
.cap-btn:hover {
  color: #fff;
}
.cap-btn.on {
  background: rgba(255, 255, 255, 0.14);
  color: #fff;
}
.cap-btn.erp.on {
  background: var(--shell-erp);
}
.cap-btn.mes.on {
  background: var(--shell-mes);
}
.top-menus {
  flex: 1;
  display: flex;
  align-items: stretch;
  overflow: hidden;
  min-width: 0;
  position: relative;
}
.top-menus-measure {
  position: absolute;
  left: 0;
  top: 0;
  display: flex;
  align-items: stretch;
  height: var(--top-nav-h);
  visibility: hidden;
  pointer-events: none;
  z-index: -1;
}
.top-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 2px;
  min-width: 64px;
  padding: 4px 10px;
  border: 0;
  background: transparent;
  color: #bdc3c7;
  cursor: pointer;
  flex-shrink: 0;
  border-bottom: 3px solid transparent;
  transition: background 0.15s, color 0.15s;
}
.top-item:hover {
  background: rgba(255, 255, 255, 0.06);
  color: #fff;
}
.top-item.active {
  background: rgba(113, 75, 103, 0.45);
  color: #fff;
  border-bottom-color: #c39bd3;
}
.top-item .ico {
  font-size: 16px;
  line-height: 1;
}
.top-item .lbl {
  font-size: 11px;
  line-height: 1.2;
  white-space: nowrap;
  max-width: 72px;
  overflow: hidden;
  text-overflow: ellipsis;
}
.more-dropdown {
  display: flex;
  align-items: stretch;
  flex-shrink: 0;
  height: 100%;
}
.more-dropdown :deep(.el-tooltip__trigger) {
  display: flex;
  align-items: stretch;
  height: 100%;
}
.top-right {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 0 14px;
  flex-shrink: 0;
  position: relative;
  z-index: 2;
  background: var(--shell-top);
  border-left: 1px solid rgba(255, 255, 255, 0.08);
}
.portal-link {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  color: var(--shell-top-muted);
  font-size: 12px;
  text-decoration: none;
  white-space: nowrap;
}
.portal-ico {
  font-size: 14px;
  line-height: 1;
}
.portal-link:hover {
  color: #fff;
}
.user-trigger {
  display: flex;
  align-items: center;
  gap: 4px;
  max-width: 140px;
  padding: 4px 2px 4px 6px;
  border: 0;
  background: transparent;
  color: #d5dbdb;
  cursor: pointer;
}
.user-trigger:hover {
  color: #fff;
}
.user-name {
  font-size: 12px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.user-caret {
  font-size: 10px;
  opacity: 0.7;
  flex-shrink: 0;
}

.body {
  flex: 1;
  display: flex;
  min-height: 0;
}
.side-nav {
  width: var(--side-nav-w);
  flex-shrink: 0;
  background: var(--shell-side);
  border-right: 1px solid var(--shell-side-border);
  display: flex;
  flex-direction: column;
  overflow: hidden;
}
.side-head {
  padding: 12px 12px 8px;
  border-bottom: 1px solid #e9ecef;
  flex-shrink: 0;
}
.drawer-head {
  padding: 0 0 12px;
  border-bottom: 1px solid #e9ecef;
  margin-bottom: 8px;
}
.side-domain {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  font-size: 14px;
  font-weight: 700;
  color: #2c3e50;
  margin-bottom: 8px;
}
.side-cap {
  font-size: 10px;
  font-weight: 600;
  line-height: 1;
  padding: 3px 6px;
  border-radius: 3px;
}
.side-cap.erp {
  background: #e8eef8;
  color: #3d5a80;
}
.side-cap.mes {
  background: #e6f4ea;
  color: #1e7a3c;
}
.side-search :deep(.el-input__wrapper) {
  background: #fff;
}
.side-groups {
  flex: 1;
  overflow: auto;
  padding: 8px 0 20px;
}
.drawer-groups {
  padding: 0;
}
.side-group {
  margin-bottom: 6px;
}
.group-title {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 10px 14px 4px;
  font-size: 13px;
  font-weight: 700;
  color: #343a40;
}
.group-title::before {
  content: '';
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: var(--shell-accent);
  flex-shrink: 0;
}
.side-link {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  padding: 6px 14px 6px 26px;
  color: var(--muted);
  text-decoration: none;
  font-size: 13px;
  border-radius: 0;
  line-height: 1.4;
}
.side-link.offline {
  color: #8a969e;
}
.side-link-text {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.side-badges {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  flex-shrink: 0;
}
.owner-badge,
.offline-badge {
  flex-shrink: 0;
  font-size: 10px;
  line-height: 1;
  padding: 2px 4px;
  border-radius: 2px;
}
.owner-badge.erp {
  background: #e8eef8;
  color: #3d5a80;
}
.owner-badge.mes {
  background: #e6f4ea;
  color: #1e7a3c;
}
.offline-badge {
  background: #e8ebef;
  color: #6b7780;
}
.side-link.active .owner-badge,
.side-link.active .offline-badge {
  background: rgba(255, 255, 255, 0.25);
  color: #fff;
}
.side-link:hover {
  background: #eef1f4;
  color: #1a252f;
}
.side-link.active {
  background: var(--shell-accent);
  color: #fff;
  font-weight: 500;
}
.side-link.iam:not(.active) {
  color: #9a7b2f;
}
.side-empty {
  padding: 24px 14px;
  color: #98a2a8;
  font-size: 13px;
  text-align: center;
}

.main {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-width: 0;
  background: var(--bg);
}
.crumb-bar {
  height: var(--crumb-h);
  flex-shrink: 0;
  display: flex;
  align-items: center;
  padding: 0 20px;
  background: #fff;
  border-bottom: 1px solid #e2e8ec;
}
.crumb {
  font-size: 13px;
  color: var(--muted);
}
.content {
  flex: 1;
  overflow: auto;
  padding: var(--page-pad-compact);
}
.content.full-width {
  padding: var(--page-pad);
}

@media (max-width: 1100px) {
  .user-trigger {
    max-width: 88px;
  }
  .cap-btn {
    padding: 6px 6px;
  }
}

@media (max-width: 768px) {
  .top-item .lbl {
    display: none;
  }
  .top-item {
    min-width: 44px;
    padding: 4px 6px;
  }
  .top-right {
    gap: 6px;
    padding: 0 8px;
  }
  .user-trigger {
    max-width: 72px;
  }
  .brand {
    padding: 0 10px;
  }
  .cap-switch {
    padding: 1px;
  }
  .cap-btn {
    font-size: 10px;
    padding: 5px 5px;
  }
  .crumb-bar {
    height: 36px;
    padding: 0 10px;
  }
}
</style>

<style>
.admin-more-domains-popper .more-opt {
  display: inline-flex;
  align-items: center;
  gap: 8px;
}
.admin-more-domains-popper .more-opt-ico {
  font-size: 15px;
  line-height: 1;
}
.admin-more-domains-popper .is-overflow-active {
  color: var(--shell-accent);
  font-weight: 600;
  background: var(--shell-accent-soft);
}
</style>
