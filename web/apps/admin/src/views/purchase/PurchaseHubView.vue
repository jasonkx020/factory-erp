<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import SupplierView from './SupplierView.vue'
import FarmerInboundView from './FarmerInboundView.vue'
import WeighVarietyView from './WeighVarietyView.vue'
import TraceBatchView from './TraceBatchView.vue'
import PurchaseDocsSection from './sections/PurchaseDocsSection.vue'
import PurchaseTasksSection from './sections/PurchaseTasksSection.vue'
import PurchaseFlowGraphSection from './sections/PurchaseFlowGraphSection.vue'

const DOC_SECTIONS = new Set([
  'requests',
  'plans',
  'inbounds',
  'qcs',
  'returns',
  'analytics',
  'prices',
])

const FARMER_SECTIONS = new Set(['farmers', 'weigh', 'settlements', 'trace'])

const route = useRoute()

const active = computed(() => String(route.params.section || 'suppliers'))

const isDocsSection = computed(() => DOC_SECTIONS.has(active.value))
const isFarmerSection = computed(() => FARMER_SECTIONS.has(active.value))
</script>

<template>
  <div class="page">
    <SupplierView v-if="active === 'suppliers'" />
    <WeighVarietyView v-else-if="active === 'varieties'" />
    <TraceBatchView v-else-if="active === 'trace-batches'" />
    <FarmerInboundView v-else-if="isFarmerSection" :section="active" />
    <PurchaseTasksSection v-else-if="active === 'tasks'" />
    <PurchaseFlowGraphSection v-else-if="active === 'flow-graphs'" />
    <PurchaseDocsSection v-else-if="isDocsSection" :section="active" />
  </div>
</template>

<style scoped>
.page {
  padding: 16px 20px;
}
</style>