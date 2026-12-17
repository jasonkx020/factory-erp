<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { PageShell } from '../../components/layout'
import WarehouseInboundView from '../warehouse/WarehouseInboundView.vue'
import StockLedgerView from './StockLedgerView.vue'
import BoxCodesView from './BoxCodesView.vue'
import { useCarrierCodeLabel } from '../../composables/useCarrierCodeLabel'
import {
  INVENTORY_TITLE_MAP,
  DEFAULT_HUB_HINT,
  QUERY_SECTIONS,
  STOCKTAKE_SECTIONS,
  MOVEMENT_SECTIONS,
  QC_ALERT_SECTIONS,
  PAYABLE_SECTIONS,
} from './sections/hubMeta'
import QuerySection from './sections/QuerySection.vue'
import StocktakeSection from './sections/StocktakeSection.vue'
import MovementSection from './sections/MovementSection.vue'
import QcAlertSection from './sections/QcAlertSection.vue'
import PayableSection from './sections/PayableSection.vue'

const route = useRoute()

const { manageTitle, ensureLoaded: ensureCarrierLabel } = useCarrierCodeLabel()

const active = computed(() => String(route.params.section || 'balances'))
const title = computed(() => {
  if (active.value === 'boxes') return manageTitle.value
  return INVENTORY_TITLE_MAP[active.value] || '库存管理'
})
const embedInbound = computed(() => active.value === 'inbound')
const embedLedger = computed(() => active.value === 'ledger')
const embedBoxes = computed(() => active.value === 'boxes')

onMounted(() => ensureCarrierLabel())
</script>

<template>
  <div class="page">
    <WarehouseInboundView v-if="embedInbound" />
    <StockLedgerView v-else-if="embedLedger" />
    <BoxCodesView v-else-if="embedBoxes" />

    <template v-else>
      <PageShell :title="title" :hint="DEFAULT_HUB_HINT" />
      <QuerySection v-if="QUERY_SECTIONS.has(active)" :section="active" />
      <StocktakeSection v-else-if="STOCKTAKE_SECTIONS.has(active)" :section="active" />
      <MovementSection v-else-if="MOVEMENT_SECTIONS.has(active)" :section="active" />
      <QcAlertSection v-else-if="QC_ALERT_SECTIONS.has(active)" :section="active" />
      <PayableSection v-else-if="PAYABLE_SECTIONS.has(active)" :section="active" />
    </template>
  </div>
</template>

<style scoped>
.page {
  padding: 16px 20px;
}
</style>