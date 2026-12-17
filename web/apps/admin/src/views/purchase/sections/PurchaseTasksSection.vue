<script setup lang="ts">
import { PageShell } from '../../../components/layout'
import PurchaseTaskPanel from '../components/PurchaseTaskPanel.vue'
</script>

<template>
  <PageShell
    title="采购任务管理"
    hint="ERP 下发今日采购目标；现场在 App「采购·任务」认领执行；过磅仍走收货主路径。"
  >
    <PurchaseTaskPanel />
  </PageShell>
</template>