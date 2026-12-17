<script setup lang="ts">
withDefaults(defineProps<{
  bordered?: boolean
}>(), { bordered: true })
</script>

<template>
  <div class="list-page" :class="{ bordered }">
    <div v-if="$slots.filter" class="list-page__filter">
      <slot name="filter" />
    </div>
    <div class="list-page__table">
      <slot />
    </div>
    <div v-if="$slots.pager" class="list-page__pager">
      <slot name="pager" />
    </div>
  </div>
</template>

<style scoped>
.list-page {
  display: flex;
  flex-direction: column;
  gap: 0;
  min-width: 0;
  background: var(--panel);
  border-radius: var(--radius);
  overflow: hidden;
}
.list-page.bordered {
  border: 1px solid var(--border);
}
.list-page__filter {
  border-bottom: 1px solid var(--border-soft);
}
.list-page__filter :deep(.filter-bar) {
  border: 0;
  border-radius: 0;
}
.list-page__table {
  min-width: 0;
  overflow: auto;
}
.list-page__table :deep(.el-table) {
  --el-table-row-hover-bg-color: var(--accent-soft);
}
.list-page__table :deep(.el-table .el-table__cell) {
  padding-top: 8px;
  padding-bottom: 8px;
}
.list-page__pager {
  display: flex;
  justify-content: flex-end;
  align-items: center;
  min-height: 48px;
  padding: 8px 12px;
  border-top: 1px solid var(--border-soft);
  background: var(--panel);
  position: sticky;
  bottom: 0;
  z-index: 2;
}
</style>
