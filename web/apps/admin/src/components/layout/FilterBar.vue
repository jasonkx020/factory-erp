<script setup lang="ts">
withDefaults(defineProps<{
  /** 筛选项换行时是否压缩间距 */
  dense?: boolean
}>(), { dense: false })
</script>

<template>
  <div class="filter-bar" :class="{ dense }">
    <div class="filter-bar__filters">
      <slot />
    </div>
    <div v-if="$slots.actions" class="filter-bar__actions">
      <slot name="actions" />
    </div>
  </div>
</template>

<style scoped>
.filter-bar {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px 16px;
  flex-wrap: wrap;
  min-height: var(--toolbar-h);
  padding: 10px 12px;
  background: var(--panel);
  border: 1px solid var(--border);
  border-radius: var(--radius);
}
.filter-bar.dense {
  min-height: 40px;
  padding: 8px 10px;
}
.filter-bar__filters {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: var(--filter-gap);
  flex: 1;
  min-width: 0;
}
.filter-bar__filters :deep(.el-form-item) {
  margin-bottom: 0;
  margin-right: 0;
}
.filter-bar__actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
  flex-shrink: 0;
}
</style>
