<script setup lang="ts">
import { computed } from 'vue'

const props = withDefaults(defineProps<{
  modelValue: boolean
  title?: string
  size?: 'md' | 'lg' | 'xl' | string
  withFooter?: boolean
}>(), {
  title: '',
  size: 'lg',
  withFooter: true,
})

const emit = defineEmits<{
  'update:modelValue': [boolean]
}>()

const visible = computed({
  get: () => props.modelValue,
  set: (v) => emit('update:modelValue', v),
})

const drawerSize = computed(() => {
  if (props.size === 'md') return 'var(--drawer-md)'
  if (props.size === 'lg') return 'var(--drawer-lg)'
  if (props.size === 'xl') return 'var(--drawer-xl)'
  return props.size
})
</script>

<template>
  <el-drawer
    v-model="visible"
    :title="title"
    :size="drawerSize"
    direction="rtl"
    append-to-body
    destroy-on-close
    class="entity-detail-drawer"
  >
    <div v-if="$slots.toolbar" class="entity-drawer__toolbar">
      <slot name="toolbar" />
    </div>
    <div class="entity-drawer__body">
      <slot />
    </div>
    <template v-if="withFooter && ($slots.footer)" #footer>
      <div class="entity-drawer__footer">
        <slot name="footer" />
      </div>
    </template>
  </el-drawer>
</template>

<style scoped>
.entity-drawer__toolbar {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
  margin-bottom: 12px;
  padding-bottom: 10px;
  border-bottom: 1px solid var(--border-soft);
}
.entity-drawer__body {
  min-height: 120px;
}
.entity-drawer__footer {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  flex-wrap: wrap;
}
</style>
