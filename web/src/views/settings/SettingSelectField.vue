<template>
  <div class="setting-field">
    <div class="setting-head">
      <div class="setting-title">{{ title }}</div>
      <div v-if="description" class="setting-description">{{ description }}</div>
    </div>

    <n-select
        class="setting-select"
        size="small"
        :value="value"
        :options="options"
        :disabled="disabled"
        @update:value="(next) => emit('update:value', next)"
    />

    <div
        v-if="problem"
        :class="['setting-problem', `is-${problem.level}`]"
        :title="problem.detail || ''"
    >
      <n-icon size="14"><AlertCircleOutline /></n-icon>
      <span>{{ problem.message }}</span>
    </div>
  </div>
</template>

<script setup>
import { NIcon, NSelect } from 'naive-ui'
import { AlertCircleOutline } from '@vicons/ionicons5'

defineProps({
  title: { type: String, required: true },
  description: { type: String, default: '' },
  value: { type: String, default: '' },
  options: { type: Array, default: () => [] },
  problem: { type: Object, default: null },
  disabled: { type: Boolean, default: false }
})

const emit = defineEmits(['update:value'])
</script>

<style scoped>
.setting-field {
  display: flex;
  flex-direction: column;
  gap: 8px;
  min-width: 0;
}

.setting-head {
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.setting-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--text-primary);
}

.setting-description {
  font-size: 12px;
  line-height: 1.4;
  color: var(--text-secondary);
}

.setting-select {
  width: 100%;
  max-width: 420px;
}

.setting-problem {
  display: flex;
  align-items: flex-start;
  gap: 6px;
  font-size: 12px;
  line-height: 1.4;
}

.setting-problem .n-icon {
  flex-shrink: 0;
  margin-top: 2px;
}

.setting-problem.is-warning {
  color: var(--status-warning);
}

.setting-problem.is-danger {
  color: var(--status-danger);
}
</style>
