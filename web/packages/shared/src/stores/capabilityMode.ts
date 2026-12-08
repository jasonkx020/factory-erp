import { ref, watch } from 'vue'
import type { CapabilityMode } from '../constants/menuOwner'

export const CAPABILITY_MODE_KEY = 'admin_capability_mode'

function readMode(): CapabilityMode {
  if (typeof localStorage === 'undefined') return 'all'
  const v = localStorage.getItem(CAPABILITY_MODE_KEY) as CapabilityMode | null
  return v === 'erp' || v === 'mes' || v === 'all' ? v : 'all'
}

/** Admin 经营/现场能力视图（跨布局与工作台共享） */
export const capabilityMode = ref<CapabilityMode>(readMode())

watch(capabilityMode, (mode) => {
  if (typeof localStorage === 'undefined') return
  localStorage.setItem(CAPABILITY_MODE_KEY, mode)
})

export function setCapabilityMode(mode: CapabilityMode) {
  capabilityMode.value = mode
}
