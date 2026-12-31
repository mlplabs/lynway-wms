<template>
  <div class="template-preview">
    <div class="preview-toolbar">
      <div v-if="preview" class="preview-meta">
        <n-tag size="small" :bordered="false">
          {{ mediaLabel }}
        </n-tag>
        <span class="mono preview-size">
          {{ formatNumber(preview.width_mm) }} × {{ formatNumber(preview.height_mm) }} {{ t.printTemplates.unitMm }}
        </span>
      </div>
      <div v-else />
      <n-button size="small" secondary :loading="loading" :disabled="loading" @click="$emit('refresh')">
        <template #icon><n-icon><RefreshOutline /></n-icon></template>
        {{ t.printTemplates.refreshPreview }}
      </n-button>
    </div>

    <n-alert v-if="stale && preview && !loading" type="warning" :show-icon="true" class="preview-alert">
      {{ t.printTemplates.previewStale }}
    </n-alert>

    <n-alert v-if="error" type="error" :show-icon="true" class="preview-alert validation-alert">
      {{ error }}
    </n-alert>

    <div class="preview-stage">
      <n-spin :show="loading">
        <img
            v-if="previewSrc"
            :src="previewSrc"
            :alt="t.printTemplates.previewAlt"
            class="preview-image"
        />
        <div v-else class="preview-empty">
          {{ loading ? t.printTemplates.previewLoading : t.printTemplates.previewEmpty }}
        </div>
      </n-spin>
    </div>
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { NAlert, NButton, NIcon, NSpin, NTag } from 'naive-ui'
import { RefreshOutline } from '@vicons/ionicons5'
import { useI18n } from '@/composables/useI18n'
import { formatNumber, isDocumentMediaKind } from './printTypes'

const props = defineProps({
  preview: { type: Object, default: null },
  loading: { type: Boolean, default: false },
  stale: { type: Boolean, default: false },
  error: { type: String, default: '' }
})

defineEmits(['refresh'])

const { t } = useI18n()

const mediaLabel = computed(() => {
  if (!props.preview) return ''
  return isDocumentMediaKind(props.preview.media_kind)
      ? t.value.printTemplates.mediaDocument
      : t.value.printTemplates.mediaLabel
})

const previewSrc = computed(() => {
  if (!props.preview?.svg) return ''
  return `data:image/svg+xml;charset=utf-8,${encodeURIComponent(props.preview.svg)}`
})
</script>

<style scoped>
.template-preview {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.preview-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
  flex-wrap: wrap;
}

.preview-meta {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}

.preview-size {
  font-size: 12px;
  color: var(--text-secondary);
  white-space: nowrap;
}

.preview-alert {
  white-space: pre-wrap;
}

.validation-alert {
  font-size: 12px;
}

.preview-stage {
  min-height: 220px;
  padding: 16px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--bg-app);
  border: 1px solid var(--border-subtle);
  border-radius: 6px;
}

.preview-stage :deep(.n-spin-container),
.preview-stage :deep(.n-spin-content) {
  width: 100%;
}

.preview-stage :deep(.n-spin-content) {
  display: flex;
  align-items: center;
  justify-content: center;
}

.preview-image {
  display: block;
  max-width: 100%;
  height: auto;
  border-radius: 2px;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.18);
}

.preview-empty {
  padding: 24px 8px;
  text-align: center;
  font-size: 13px;
  color: var(--text-muted);
}
</style>
