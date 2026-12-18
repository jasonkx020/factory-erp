<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import PieceIssueView from './PieceIssueView.vue'
import RoutingView from '../automation/RoutingView.vue'
import { PageShell } from '../../components/layout'
import {
  PRODUCTION_TITLE_MAP,
  DEFAULT_HUB_HINT,
  CUSTOM_HEAD_SECTIONS,
  SHOP_FLOOR_SECTIONS,
  MASTER_DATA_SECTIONS,
  MATERIALS_SECTIONS,
  QUALITY_SECTIONS,
  OUTSOURCE_SECTIONS,
  MISC_SECTIONS,
} from './sections/hubMeta'
import ShopFloorSection from './sections/ShopFloorSection.vue'
import MasterDataSection from './sections/MasterDataSection.vue'
import MaterialsSection from './sections/MaterialsSection.vue'
import QualitySection from './sections/QualitySection.vue'
import OutsourceSection from './sections/OutsourceSection.vue'
import MiscSection from './sections/MiscSection.vue'

const route = useRoute()

const active = computed(() => String(route.params.section || 'processes'))
const title = computed(() => PRODUCTION_TITLE_MAP[active.value] || '生产管理')
const useCustomHead = computed(() => CUSTOM_HEAD_SECTIONS.has(active.value))
const embedRoutings = computed(() => active.value === 'routings')
const embedPieceIssue = computed(() => active.value === 'piece-issue')
</script>

<template>
  <div>
    <RoutingView v-if="embedRoutings" />
    <PieceIssueView v-else-if="embedPieceIssue" />

    <template v-else>
      <PageShell
        v-if="!useCustomHead"
        :title="title"
        :hint="DEFAULT_HUB_HINT"
      />

      <ShopFloorSection v-if="SHOP_FLOOR_SECTIONS.has(active)" :section="active" />
      <MasterDataSection v-else-if="MASTER_DATA_SECTIONS.has(active)" :section="active" />
      <MaterialsSection v-else-if="MATERIALS_SECTIONS.has(active)" :section="active" />
      <QualitySection v-else-if="QUALITY_SECTIONS.has(active)" :section="active" />
      <OutsourceSection v-else-if="OUTSOURCE_SECTIONS.has(active)" :section="active" />
      <MiscSection v-else-if="MISC_SECTIONS.has(active)" :section="active" />
    </template>
  </div>
</template>