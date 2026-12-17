<script setup lang="ts">
defineProps<{
  loading?: boolean
  stats: { label: string; value: string; ok?: boolean; warn?: boolean }[]
  showFarmerSettle?: boolean
  farmerPending?: number
}>()

const emit = defineEmits<{
  refresh: []
  farmerSettle: []
}>()

const keyword = defineModel<string>('keyword', { default: '' })
</script>

<template>
  <div class="finance-section" v-loading="loading">
    <div class="stats">
      <div v-for="s in stats" :key="s.label" class="stat" :class="{ ok: s.ok, warn: s.warn }">
        <div class="label">{{ s.label }}</div>
        <div class="value">{{ s.value }}</div>
      </div>
    </div>
    <slot name="before-list" />
    <slot name="default" :keyword="keyword" />
  </div>
</template>