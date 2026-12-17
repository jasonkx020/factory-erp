<script setup lang="ts">
withDefaults(defineProps<{
  title?: string
  hint?: string
  dense?: boolean
}>(), {
  title: '',
  hint: '',
  dense: false,
})
</script>

<template>
  <div class="page-shell" :class="{ dense }">
    <header v-if="title || hint || $slots.actions || $slots.title" class="page-shell__head">
      <div class="page-shell__titles">
        <slot name="title">
          <h2 v-if="title" class="page-shell__title">{{ title }}</h2>
        </slot>
        <slot name="hint">
          <p v-if="hint" class="page-shell__hint">{{ hint }}</p>
        </slot>
      </div>
      <div v-if="$slots.actions" class="page-shell__actions">
        <slot name="actions" />
      </div>
    </header>
    <div class="page-shell__body">
      <slot />
    </div>
  </div>
</template>

<style scoped>
.page-shell {
  display: flex;
  flex-direction: column;
  gap: 12px;
  min-width: 0;
}
.page-shell.dense {
  gap: 8px;
}
.page-shell__head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 16px;
  flex-wrap: wrap;
}
.page-shell__titles {
  min-width: 0;
  flex: 1;
}
.page-shell__title {
  margin: 0 0 4px;
  font-size: 18px;
  font-weight: 650;
  color: var(--text);
  line-height: 1.3;
}
.page-shell__hint {
  margin: 0;
  color: var(--muted);
  font-size: 13px;
  line-height: 1.45;
  max-width: 920px;
}
.page-shell__actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
  flex-shrink: 0;
}
.page-shell__body {
  min-width: 0;
}
</style>
