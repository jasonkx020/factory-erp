<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{
  data?: unknown
  title?: string
  maxHeight?: string
}>()

const text = computed(() => {
  try {
    return JSON.stringify(props.data ?? null, null, 2)
  } catch {
    return String(props.data)
  }
})
</script>

<template>
  <div class="json-fallback">
    <div v-if="title" class="json-fallback__title">{{ title }}</div>
    <pre class="json-fallback__pre" :style="{ maxHeight: maxHeight || '420px' }">{{ text }}</pre>
  </div>
</template>

<style scoped>
.json-fallback {
  border: 1px dashed var(--border);
  border-radius: var(--radius);
  background: #f6f8fa;
  overflow: hidden;
}
.json-fallback__title {
  padding: 8px 12px;
  font-size: 12px;
  font-weight: 600;
  color: var(--muted);
  border-bottom: 1px solid var(--border-soft);
  background: #eef1f4;
}
.json-fallback__pre {
  margin: 0;
  padding: 12px;
  overflow: auto;
  font-size: 12px;
  line-height: 1.45;
  color: var(--text);
}
</style>
