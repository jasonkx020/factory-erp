<script setup lang="ts">
import { PageShell } from '../../../components/layout'
import FlowGraphEditorView from '../../automation/FlowGraphEditorView.vue'
</script>

<template>
  <PageShell
    title="过磅流程编排"
    hint="配置入厂/入库过磅岗序；运行时按图推送下一角色待办。"
  >
    <FlowGraphEditorView kind-filter="purchase" />
  </PageShell>
</template>