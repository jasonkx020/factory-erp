<script setup lang="ts">
import { PageShell } from '../../../components/layout'
import FlowGraphEditorView from '../../automation/FlowGraphEditorView.vue'
</script>

<template>
  <PageShell
    title="流程编排"
    hint="与工艺流程共用同一套画布。过磅发布后启用岗序；生产工艺发布后编译过站步骤。现场执行仍分开。"
  >
    <FlowGraphEditorView kind-filter="purchase" />
  </PageShell>
</template>