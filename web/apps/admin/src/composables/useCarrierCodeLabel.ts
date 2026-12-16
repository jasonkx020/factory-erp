import { computed, ref } from 'vue'
import { systemApi } from '@erp/shared'

export type CarrierCodeUnit = 'board'

export type CarrierCodeLabels = {
  unit: CarrierCodeUnit
  codeLabel: string
  short: string
  manageTitle: string
  splitVerb: string
}

const unitRef = ref<CarrierCodeUnit>('board')
let loadPromise: Promise<void> | null = null

export function resolveCarrierLabels(_unit?: string | null | undefined): CarrierCodeLabels {
  return {
    unit: 'board',
    codeLabel: '板码',
    short: '板',
    manageTitle: '板码管理',
    splitVerb: '分板',
  }
}

export function setCarrierCodeUnit(_unit?: string | null | undefined) {
  unitRef.value = 'board'
}

export async function loadCarrierCodeUnit(force = false): Promise<CarrierCodeUnit> {
  if (!force && loadPromise) {
    await loadPromise
    return unitRef.value
  }
  loadPromise = (async () => {
    try {
      await systemApi.settings()
    } catch {
      /* keep default board */
    }
    unitRef.value = 'board'
  })()
  await loadPromise
  return unitRef.value
}

/** Permission / menu module key. */
export const CARRIER_MODULE_KEY = '板码管理'

export function displayModuleTitle(moduleName: string): string {
  if (moduleName === CARRIER_MODULE_KEY || moduleName === '箱码管理') {
    return '板码管理'
  }
  return moduleName
}

export function useCarrierCodeLabel() {
  const labels = computed(() => resolveCarrierLabels(unitRef.value))
  const codeLabel = computed(() => labels.value.codeLabel)
  const short = computed(() => labels.value.short)
  const manageTitle = computed(() => labels.value.manageTitle)
  const splitVerb = computed(() => labels.value.splitVerb)
  const unit = computed(() => labels.value.unit)

  return {
    unit,
    codeLabel,
    short,
    manageTitle,
    splitVerb,
    unitRef,
    load: loadCarrierCodeUnit,
    ensureLoaded: loadCarrierCodeUnit,
  }
}
