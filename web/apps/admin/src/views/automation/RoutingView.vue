<script setup lang="ts">
import FlowGraphEditorView from './FlowGraphEditorView.vue'
</script>

<template>
  <div class="page">
    <h2>流程编排</h2>
    <p class="sub">与过磅流程共用同一套画布。生产工艺发布后编译为过站步骤；过磅流程发布后启用岗序。现场执行仍分开。</p>
    <FlowGraphEditorView kind-filter="production" />
  </div>
</template>

<style scoped>
.page { padding: 0 4px; }
.sub { color: #64748b; font-size: 13px; margin: 0 0 12px; }
</style>
