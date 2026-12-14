<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, reactive, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { hrApi, systemApi } from '@erp/shared'

type Row = Record<string, unknown>
type LngLat = { lng: number; lat: number }
type DlgMode = 'view' | 'edit' | 'create'

const props = withDefaults(
  defineProps<{
    modelValue: boolean
    mode?: DlgMode
    /** 编辑/查看时的围栏 id */
    geofenceId?: number | null
    /** 编辑/查看时的初始行（含 polygon / 字段） */
    initialRow?: Row | null
    /** 从班次侧新建时隐藏「关联班次」，由班次表单勾选 */
    hideShiftLink?: boolean
  }>(),
  {
    mode: 'create',
    geofenceId: null,
    initialRow: null,
    hideShiftLink: false,
  },
)

const emit = defineEmits<{
  'update:modelValue': [v: boolean]
  saved: [payload: { id: number; name: string; created: boolean }]
}>()

const dlgMode = ref<DlgMode>('create')
const editingId = ref<number | null>(null)
const form = reactive<{ name: string; remark: string; enabled: boolean; shift_ids: number[] }>({
  name: '',
  remark: '',
  enabled: true,
  shift_ids: [],
})
const points = ref<LngLat[]>([])
const shiftOptions = ref<Row[]>([])
const amapWebKey = ref('')
const amapSecurity = ref('')
const mapReady = ref(false)
const mapError = ref('')
const saving = ref(false)

const isReadonly = computed(() => dlgMode.value === 'view')
const dlgTitle = computed(() => {
  if (dlgMode.value === 'view') return '查看打卡范围'
  if (dlgMode.value === 'edit') return '编辑打卡范围'
  return '新建打卡范围'
})
const pointCount = computed(() => points.value.length)

const mapHost = ref<HTMLDivElement | null>(null)
let map: any = null
let polygon: any = null
let edgeLine: any = null
let markers: any[] = []
let AMapRef: any = null
let suppressMapClick = false
let cachedUserCenter: [number, number] | null = null
let settingsLoaded = false

async function loadShiftOptions() {
  try {
    const res = await hrApi.shifts()
    shiftOptions.value = ((res.data as { list?: Row[] })?.list) || []
  } catch {
    shiftOptions.value = []
  }
}

function locateBrowser(): Promise<[number, number] | null> {
  if (cachedUserCenter) return Promise.resolve(cachedUserCenter)
  if (!navigator.geolocation) return Promise.resolve(null)
  return new Promise((resolve) => {
    navigator.geolocation.getCurrentPosition(
      (pos) => {
        cachedUserCenter = [pos.coords.longitude, pos.coords.latitude]
        resolve(cachedUserCenter)
      },
      () => resolve(null),
      { enableHighAccuracy: true, timeout: 10000, maximumAge: 120000 },
    )
  })
}

function dist2(a: LngLat, b: LngLat) {
  const dx = a.lng - b.lng
  const dy = a.lat - b.lat
  return dx * dx + dy * dy
}

function orderByShortDistance(pts: LngLat[]): LngLat[] {
  if (pts.length <= 2) return pts.slice()
  const remaining = pts.map((p) => ({ ...p }))
  let startIdx = 0
  for (let i = 1; i < remaining.length; i++) {
    const p = remaining[i]
    const s = remaining[startIdx]
    if (p.lng < s.lng || (p.lng === s.lng && p.lat < s.lat)) startIdx = i
  }
  const ordered: LngLat[] = [remaining.splice(startIdx, 1)[0]]
  while (remaining.length) {
    const cur = ordered[ordered.length - 1]
    let best = 0
    let bestD = Infinity
    for (let i = 0; i < remaining.length; i++) {
      const d = dist2(cur, remaining[i])
      if (d < bestD) {
        bestD = d
        best = i
      }
    }
    ordered.push(remaining.splice(best, 1)[0])
  }
  return ordered
}

function ringPath(pts: LngLat[]): number[][] {
  return orderByShortDistance(pts).map((p) => [p.lng, p.lat])
}

async function loadSettings() {
  if (settingsLoaded && amapWebKey.value) return
  try {
    const res = await systemApi.settings()
    const data = (res.data || {}) as { list?: Record<string, unknown>[] }
    const row = data.list?.[0] || (res.data as Record<string, unknown>) || {}
    amapWebKey.value = String(row.amap_web_key || '').trim()
    amapSecurity.value = String(row.amap_web_security_code || '').trim()
    settingsLoaded = true
  } catch {
    /* ignore */
  }
}

function loadAmapScript(): Promise<any> {
  if ((window as any).AMap) return Promise.resolve((window as any).AMap)
  if (!amapWebKey.value) return Promise.reject(new Error('未配置高德 Web Key'))
  return new Promise((resolve, reject) => {
    if (amapSecurity.value) {
      ;(window as any)._AMapSecurityConfig = { securityJsCode: amapSecurity.value }
    }
    const existing = document.querySelector('script[data-amap-erp]')
    if (existing) {
      existing.addEventListener('load', () => resolve((window as any).AMap))
      existing.addEventListener('error', () => reject(new Error('高德脚本加载失败')))
      return
    }
    const s = document.createElement('script')
    s.dataset.amapErp = '1'
    s.src = `https://webapi.amap.com/maps?v=2.0&key=${encodeURIComponent(amapWebKey.value)}`
    s.async = true
    s.onload = () => resolve((window as any).AMap)
    s.onerror = () => reject(new Error('高德脚本加载失败'))
    document.head.appendChild(s)
  })
}

function clearMarkers() {
  markers.forEach((m) => {
    try {
      map?.remove(m)
    } catch {
      /* ignore */
    }
  })
  markers = []
  if (polygon) {
    try {
      map?.remove(polygon)
    } catch {
      /* ignore */
    }
    polygon = null
  }
  if (edgeLine) {
    try {
      map?.remove(edgeLine)
    } catch {
      /* ignore */
    }
    edgeLine = null
  }
}

function destroyMap() {
  clearMarkers()
  try {
    map?.destroy()
  } catch {
    /* ignore */
  }
  map = null
  mapReady.value = false
}

function applyRingGeometry() {
  if (!map || !AMapRef) return
  const path = ringPath(points.value)
  if (path.length >= 2) {
    const closed = path.length >= 3 ? [...path, path[0]] : path
    if (edgeLine) {
      edgeLine.setPath(closed)
    } else {
      edgeLine = new AMapRef.Polyline({
        path: closed,
        strokeColor: '#1B7A4E',
        strokeWeight: 2,
        strokeOpacity: 0.95,
        zIndex: 50,
      })
      map.add(edgeLine)
    }
  } else if (edgeLine) {
    try {
      map.remove(edgeLine)
    } catch {
      /* ignore */
    }
    edgeLine = null
  }
  if (path.length >= 3) {
    if (polygon) {
      polygon.setPath(path)
    } else {
      polygon = new AMapRef.Polygon({
        path,
        strokeColor: '#1B7A4E',
        strokeWeight: 0,
        fillColor: '#1B7A4E',
        fillOpacity: 0.22,
        zIndex: 40,
      })
      map.add(polygon)
    }
  } else if (polygon) {
    try {
      map.remove(polygon)
    } catch {
      /* ignore */
    }
    polygon = null
  }
}

function redrawPolygon() {
  if (!map || !AMapRef) return
  clearMarkers()
  const readonly = isReadonly.value
  points.value.forEach((p, idx) => {
    const m = new AMapRef.Marker({
      position: [p.lng, p.lat],
      title: readonly ? `顶点 ${idx + 1}` : `顶点 ${idx + 1}（可拖动）`,
      label: { content: String(idx + 1), direction: 'top' },
      draggable: !readonly,
      cursor: readonly ? 'default' : 'move',
      zIndex: 120,
    })
    if (!readonly) {
      m.on('dragstart', () => {
        suppressMapClick = true
      })
      m.on('dragging', (e: any) => {
        const ll = e?.lnglat || m.getPosition()
        if (!ll) return
        const lng = typeof ll.getLng === 'function' ? ll.getLng() : ll.lng
        const lat = typeof ll.getLat === 'function' ? ll.getLat() : ll.lat
        if (!Number.isFinite(lng) || !Number.isFinite(lat)) return
        const next = points.value.slice()
        next[idx] = { lng, lat }
        points.value = next
        applyRingGeometry()
      })
      m.on('dragend', (e: any) => {
        const ll = e?.lnglat || m.getPosition()
        if (ll) {
          const lng = typeof ll.getLng === 'function' ? ll.getLng() : ll.lng
          const lat = typeof ll.getLat === 'function' ? ll.getLat() : ll.lat
          if (Number.isFinite(lng) && Number.isFinite(lat)) {
            const next = points.value.slice()
            next[idx] = { lng, lat }
            points.value = next
          }
        }
        applyRingGeometry()
        window.setTimeout(() => {
          suppressMapClick = false
        }, 80)
      })
    }
    map.add(m)
    markers.push(m)
  })
  applyRingGeometry()
}

async function ensureMap() {
  mapError.value = ''
  if (!amapWebKey.value) {
    mapError.value = '请先在「系统管理 → 基础设置」填写高德 Web Key'
    mapReady.value = false
    return
  }
  try {
    AMapRef = await loadAmapScript()
    await nextTick()
    if (!mapHost.value) return
    destroyMap()
    let center: [number, number]
    const needLocate = points.value.length === 0
    if (points.value.length > 0) {
      center = [
        points.value.reduce((s, p) => s + p.lng, 0) / points.value.length,
        points.value.reduce((s, p) => s + p.lat, 0) / points.value.length,
      ]
    } else {
      center = cachedUserCenter || [108.366543, 22.817002]
    }
    map = new AMapRef.Map(mapHost.value, {
      zoom: 16,
      center,
      viewMode: '2D',
    })
    map.on('click', (e: any) => {
      if (isReadonly.value || suppressMapClick) return
      const lng = e.lnglat.getLng()
      const lat = e.lnglat.getLat()
      points.value = [...points.value, { lng, lat }]
      redrawPolygon()
    })
    mapReady.value = true
    redrawPolygon()
    if (needLocate && dlgMode.value === 'create') {
      void locateBrowser().then((ll) => {
        if (!ll || !map || points.value.length > 0) return
        try {
          map.setCenter(ll)
        } catch {
          /* ignore */
        }
      })
    }
  } catch (e) {
    mapError.value = e instanceof Error ? e.message : '地图初始化失败'
    mapReady.value = false
  }
}

function undoPoint() {
  if (isReadonly.value || !points.value.length) return
  points.value = points.value.slice(0, -1)
  redrawPolygon()
}

function clearPoints() {
  if (isReadonly.value) return
  points.value = []
  redrawPolygon()
}

function loadPolygonFromRow(row: Row | null | undefined) {
  if (!row) {
    points.value = []
    return
  }
  const poly = row.polygon as LngLat[] | undefined
  if (Array.isArray(poly) && poly.length) {
    points.value = poly
      .map((p) => ({ lng: Number((p as any).lng ?? (p as any)[0]), lat: Number((p as any).lat ?? (p as any)[1]) }))
      .filter((p) => Number.isFinite(p.lng) && Number.isFinite(p.lat))
    if (points.value.length > 1) {
      const a = points.value[0]
      const b = points.value[points.value.length - 1]
      if (a.lng === b.lng && a.lat === b.lat) points.value = points.value.slice(0, -1)
    }
  } else {
    points.value = []
  }
}

function rowShiftIds(row: Row | null | undefined): number[] {
  if (!row || !Array.isArray(row.shift_ids)) return []
  return (row.shift_ids as unknown[]).map((x) => Number(x)).filter((x) => x > 0)
}

async function resetFromProps() {
  dlgMode.value = props.mode || 'create'
  editingId.value = props.geofenceId ?? null
  const row = props.initialRow
  if (dlgMode.value === 'create') {
    Object.assign(form, { name: '', remark: '', enabled: true, shift_ids: [] as number[] })
    points.value = []
  } else {
    Object.assign(form, {
      name: String(row?.name || ''),
      remark: String(row?.remark || ''),
      enabled: row ? row.enabled !== false && row.enabled !== 0 : true,
      shift_ids: rowShiftIds(row),
    })
    loadPolygonFromRow(row)
  }
  if (!props.hideShiftLink) void loadShiftOptions()
  await loadSettings()
  void locateBrowser()
  await nextTick()
  await ensureMap()
}

watch(
  () => props.modelValue,
  async (open) => {
    if (open) {
      await resetFromProps()
    } else {
      destroyMap()
    }
  },
)

function close() {
  emit('update:modelValue', false)
}

async function save() {
  if (isReadonly.value) return
  if (!form.name.trim()) return ElMessage.warning('请填写名称')
  if (points.value.length < 3) return ElMessage.warning('请至少点击地图 3 个点构成多边形')
  const creating = dlgMode.value === 'create' || !editingId.value
  const body: Record<string, unknown> = {
    name: form.name.trim(),
    remark: form.remark,
    enabled: form.enabled,
    polygon: orderByShortDistance(points.value).map((p) => [p.lng, p.lat]),
  }
  if (!props.hideShiftLink) {
    body.shift_ids = form.shift_ids || []
  }
  saving.value = true
  try {
    const res = editingId.value
      ? await hrApi.updateGeofence(editingId.value, body)
      : await hrApi.createGeofence(body)
    if (res.code !== 1) return ElMessage.error(res.msg || '保存失败')
    const id = creating
      ? Number((res.data as { id?: number } | undefined)?.id || 0)
      : Number(editingId.value || 0)
    ElMessage.success('已保存')
    emit('saved', { id, name: form.name.trim(), created: creating })
    close()
  } finally {
    saving.value = false
  }
}

onBeforeUnmount(() => {
  destroyMap()
})
</script>

<template>
  <el-dialog
    :model-value="modelValue"
    :title="dlgTitle"
    width="860px"
    append-to-body
    destroy-on-close
    :close-on-click-modal="false"
    @update:model-value="emit('update:modelValue', $event)"
    @closed="destroyMap"
  >
    <el-form label-width="80px">
      <el-form-item label="名称" required>
        <el-input v-model="form.name" placeholder="如：一号厂区 / 大门" :disabled="isReadonly" />
      </el-form-item>
      <el-form-item label="启用">
        <el-switch v-model="form.enabled" :disabled="isReadonly" />
      </el-form-item>
      <el-form-item label="备注">
        <el-input v-model="form.remark" :disabled="isReadonly" />
      </el-form-item>
      <el-form-item v-if="!hideShiftLink" label="关联班次">
        <el-select
          v-model="form.shift_ids"
          multiple
          clearable
          filterable
          :disabled="isReadonly"
          placeholder="选择关联班次（可多选）"
          style="width:100%"
        >
          <el-option
            v-for="s in shiftOptions"
            :key="String(s.id)"
            :label="`${s.name}（${s.code || s.id}）`"
            :value="Number(s.id)"
          />
        </el-select>
      </el-form-item>
      <el-form-item label="地图">
        <div v-if="!isReadonly" class="map-toolbar">
          <span class="hint">点击加点（≥3）；按住顶点可拖到新位置；连线按短距离自动成环；地图不自动缩放</span>
          <el-button size="small" @click="undoPoint" :disabled="!pointCount">撤销一点</el-button>
          <el-button size="small" @click="clearPoints" :disabled="!pointCount">清空</el-button>
          <span class="hint">已选 {{ pointCount }} 点</span>
        </div>
        <div v-else class="map-toolbar">
          <span class="hint">只读预览 · {{ pointCount }} 个顶点 · 地图不自动缩放</span>
        </div>
        <el-alert v-if="mapError" type="error" :title="mapError" :closable="false" class="mb" />
        <div ref="mapHost" class="map-host" />
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="close">{{ isReadonly ? '关闭' : '取消' }}</el-button>
      <el-button v-if="!isReadonly" type="primary" :loading="saving" @click="save">保存</el-button>
    </template>
  </el-dialog>
</template>

<style scoped>
.map-toolbar { display: flex; flex-wrap: wrap; gap: 8px; align-items: center; margin-bottom: 8px; width: 100%; }
.hint { font-size: 12px; color: #6b7a85; }
.mb { margin-bottom: 12px; }
.map-host {
  width: 100%;
  height: 420px;
  border: 1px solid #d5dde3;
  border-radius: 8px;
  overflow: hidden;
  background: #eef2f5;
}
</style>
