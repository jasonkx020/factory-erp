<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { PageShell } from '../../components/layout'
import { FIN_HINT } from './financeLabels'
import {
  FINANCE_TITLE_MAP,
  ROLE_LANES_HINT,
  LEDGER_SECTIONS,
  DOCS_SECTIONS,
  SETTLEMENT_SECTIONS,
  COST_SECTIONS,
  OPS_SECTIONS,
  ORDERS_SECTIONS,
} from './sections/hubMeta'
import LedgerSection from './sections/LedgerSection.vue'
import DocsSection from './sections/DocsSection.vue'
import SettlementSection from './sections/SettlementSection.vue'
import CostSection from './sections/CostSection.vue'
import OpsSection from './sections/OpsSection.vue'
import OrdersSection from './sections/OrdersSection.vue'

const route = useRoute()

const active = computed(() => String(route.params.section || 'vouchers'))
const title = computed(() => FINANCE_TITLE_MAP[active.value] || '财务管理')
const hint = computed(() => FIN_HINT[active.value] || '身份与资金配置。')
</script>

<template>
  <PageShell :title="title">
    <template #hint>
      <p class="role-lanes">{{ ROLE_LANES_HINT }}</p>
      <p class="section-hint">{{ hint }}</p>
    </template>
    <LedgerSection v-if="LEDGER_SECTIONS.has(active)" :section="active" />
    <DocsSection v-else-if="DOCS_SECTIONS.has(active)" :section="active" />
    <SettlementSection v-else-if="SETTLEMENT_SECTIONS.has(active)" :section="active" />
    <CostSection v-else-if="COST_SECTIONS.has(active)" :section="active" />
    <OpsSection v-else-if="OPS_SECTIONS.has(active)" :section="active" />
    <OrdersSection v-else-if="ORDERS_SECTIONS.has(active)" :section="active" />
  </PageShell>
</template>

<style scoped>
.role-lanes {
  margin: 0 0 4px;
  font-size: 12px;
  color: #6b7a85;
  line-height: 1.5;
}
.section-hint {
  margin: 0;
  color: var(--muted);
  font-size: 13px;
  line-height: 1.45;
  max-width: 920px;
}
</style>