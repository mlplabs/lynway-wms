<template>
  <aside class="split-aside">
    <div class="aside-head">
      <div style="min-width: 0">
        <div style="display: flex; align-items: center; gap: 6px; font-size: 15px; font-weight: 600">
          <span style="white-space: nowrap; overflow: hidden; text-overflow: ellipsis">
            {{ isNew ? t.printTemplates.newTemplate : form.name || t.printTemplates.editTemplate }}
          </span>
          <span v-if="isDirty" class="dot warning" style="flex-shrink: 0" />
        </div>
        <div v-if="!isNew" class="mono" style="font-size: 12px; color: var(--accent-primary)">
          #{{ form.id }}
        </div>
      </div>

      <n-popconfirm
          v-if="isDirty && !saving && !loading"
          :positive-text="t.printTemplates.closeConfirmPositive"
          :negative-text="t.common.cancel"
          @positive-click="$emit('close')"
      >
        <template #trigger>
          <n-button quaternary circle size="small">
            <template #icon><n-icon><CloseOutline /></n-icon></template>
          </n-button>
        </template>
        {{ t.printTemplates.unsavedCloseConfirm }}
      </n-popconfirm>
      <n-button
          v-else
          quaternary
          circle
          size="small"
          :disabled="saving || loading"
          @click="$emit('close')"
      >
        <template #icon><n-icon><CloseOutline /></n-icon></template>
      </n-button>
    </div>

    <n-spin :show="loading" style="flex: 1; min-height: 0; display: flex; flex-direction: column">
      <n-tabs
          v-model:value="activeTab"
          type="line"
          size="small"
          animated
          :tabs-padding="18"
          style="flex: 1; min-height: 0; display: flex; flex-direction: column"
          pane-style="flex: 1; overflow-y: auto; padding: 14px 18px"
          @update:value="onTabChange"
      >
        <n-tab-pane name="template" :tab="t.printTemplates.tabTemplate">
          <n-form label-placement="top" size="small" @submit.prevent="save">
            <n-form-item :label="t.printTemplates.fieldName">
              <n-input
                  v-model:value="form.name"
                  autofocus
                  :disabled="saving || loading"
              />
            </n-form-item>
            <n-form-item :label="t.printTemplates.fieldType">
              <n-select
                  v-model:value="form.printType"
                  :options="typeOptions"
                  :disabled="!isNew || saving || loading"
                  @update:value="onTypeChange"
              />
            </n-form-item>
            <n-form-item class="json-form-item">
              <template #label>
                <div class="json-label-row">
                  <span>{{ t.printTemplates.fieldBody }}</span>
                  <n-tooltip trigger="hover">
                    <template #trigger>
                      <n-button
                          quaternary
                          circle
                          size="small"
                          :disabled="saving || loading"
                          :aria-label="t.printTemplates.formatBtn"
                          @click="formatBody"
                      >
                        <template #icon><n-icon><CodeSlashOutline /></n-icon></template>
                      </n-button>
                    </template>
                    {{ t.printTemplates.formatBtn }}
                  </n-tooltip>
                </div>
              </template>
              <n-input
                  v-model:value="form.body"
                  type="textarea"
                  class="mono"
                  :autosize="{ minRows: 10, maxRows: 16 }"
                  :disabled="saving || loading"
              />
            </n-form-item>
          </n-form>

          <n-alert
              v-if="validationError"
              type="error"
              :show-icon="true"
              class="validation-alert"
          >
            {{ validationError }}
          </n-alert>
        </n-tab-pane>

        <n-tab-pane name="preview" :tab="t.printTemplates.tabPreview">
          <PrintTemplatePreview
              :preview="preview"
              :loading="previewLoading"
              :stale="previewStale"
              :error="validationError"
              @refresh="refreshPreview"
          />
        </n-tab-pane>
      </n-tabs>
    </n-spin>

    <div class="aside-foot">
      <div v-if="!isNew" class="editor-foot-left">
        <n-popconfirm
            :positive-text="t.printTemplates.deleteBtn"
            :negative-text="t.common.cancel"
            @positive-click="remove"
        >
          <template #trigger>
            <n-button
                size="small"
                type="error"
                secondary
                circle
                :loading="deleting"
                :disabled="saving || loading"
                :title="t.printTemplates.deleteBtn"
                :aria-label="t.printTemplates.deleteBtn"
            >
              <template #icon><n-icon><TrashOutline /></n-icon></template>
            </n-button>
          </template>
          {{ t.printTemplates.deleteConfirm }}
        </n-popconfirm>

        <n-tooltip trigger="hover">
          <template #trigger>
            <n-button
                size="small"
                secondary
                circle
                :disabled="saving || loading"
                :aria-label="t.printTemplates.cloneBtn"
                @click="cloneTemplate"
            >
              <template #icon><n-icon><CopyOutline /></n-icon></template>
            </n-button>
          </template>
          {{ t.printTemplates.cloneBtn }}
        </n-tooltip>
      </div>

      <n-popconfirm
          v-if="isDirty && !saving && !loading"
          :positive-text="t.printTemplates.closeConfirmPositive"
          :negative-text="t.common.cancel"
          @positive-click="$emit('close')"
      >
        <template #trigger>
          <n-button size="small">{{ t.common.cancel }}</n-button>
        </template>
        {{ t.printTemplates.unsavedCloseConfirm }}
      </n-popconfirm>
      <n-button v-else size="small" :disabled="saving || loading" @click="$emit('close')">
        {{ t.common.cancel }}
      </n-button>

      <n-button
          size="small"
          type="primary"
          :loading="saving"
          :disabled="!isDirty || !form.name.trim() || !form.body.trim() || saving || loading"
          @click="save"
      >
        {{ t.common.save }}
      </n-button>
    </div>
  </aside>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import {
  NAlert, NButton, NForm, NFormItem, NIcon, NInput, NPopconfirm,
  NSelect, NSpin, NTabs, NTabPane, NTooltip, useMessage
} from 'naive-ui'
import { CloseOutline, CodeSlashOutline, CopyOutline, TrashOutline } from '@vicons/ionicons5'
import { printTemplatesApi } from '@/api/printTemplates'
import { useI18n } from '@/composables/useI18n'
import PrintTemplatePreview from './PrintTemplatePreview.vue'
import { PRINT_TYPES } from './printTypes'
import { formatStarter } from './starters'

const props = defineProps({
  templateId: { type: [Number, String, null], default: null }
})
const emit = defineEmits(['close', 'saved', 'deleted'])

const { t } = useI18n()
const message = useMessage()

const form = ref({
  id: null,
  name: '',
  printType: 'cell.label',
  body: ''
})
const savedSnapshot = ref('')
const cloneDraft = ref(false)
const loading = ref(false)
const saving = ref(false)
const deleting = ref(false)
const activeTab = ref('template')
const validationError = ref('')
const preview = ref(null)
const previewLoading = ref(false)
const previewKey = ref('')

const isNew = computed(() => (!form.value.id && !props.templateId) || cloneDraft.value)

const buildSnapshot = (f) => JSON.stringify({
  name: f.name,
  printType: f.printType,
  body: f.body
})

const isDirty = computed(() => cloneDraft.value || buildSnapshot(form.value) !== savedSnapshot.value)

const typeOptions = computed(() =>
    PRINT_TYPES.map((type) => ({
      label: t.value.printTemplates.types[type.labelKey],
      value: type.value
    }))
)

const currentPreviewKey = computed(() => `${form.value.printType}\n${form.value.body}`)
const previewStale = computed(() =>
    Boolean(preview.value) && previewKey.value !== currentPreviewKey.value
)

const serializeBody = (body) => {
  if (body == null) return ''
  if (typeof body === 'string') return body
  try {
    return JSON.stringify(body, null, 2)
  } catch {
    return String(body)
  }
}

const resetNew = () => {
  cloneDraft.value = false
  form.value = {
    id: null,
    name: '',
    printType: 'cell.label',
    body: formatStarter('cell.label', t.value.printTemplates.starterName)
  }
  savedSnapshot.value = buildSnapshot(form.value)
  validationError.value = ''
  preview.value = null
  previewKey.value = ''
  activeTab.value = 'template'
}

const applyTemplate = (tpl) => {
  cloneDraft.value = false
  form.value = {
    id: tpl.id,
    name: tpl.name || '',
    printType: tpl.print_type || 'cell.label',
    body: serializeBody(tpl.body)
  }
  savedSnapshot.value = buildSnapshot(form.value)
  validationError.value = ''
  preview.value = null
  previewKey.value = ''
  activeTab.value = 'template'
}

const refreshPreview = async () => {
  if (previewLoading.value || loading.value) return
  let parsed
  try {
    parsed = JSON.parse(form.value.body)
  } catch (err) {
    validationError.value = `${t.value.printTemplates.invalidJson}: ${err.message}`
    return
  }

  const key = currentPreviewKey.value
  previewLoading.value = true
  validationError.value = ''
  try {
    const res = await printTemplatesApi.preview(form.value.printType, parsed)
    preview.value = res
    previewKey.value = key
  } catch (err) {
    validationError.value = err.message
  } finally {
    previewLoading.value = false
  }
}

const loadTemplate = async (id) => {
  loading.value = true
  try {
    const tpl = await printTemplatesApi.get(id)
    applyTemplate(tpl)
    loading.value = false
    refreshPreview()
  } catch (err) {
    message.error(err.message)
    emit('close')
  } finally {
    loading.value = false
  }
}

resetNew()

watch(
    () => props.templateId,
    (id) => {
      if (!id) {
        resetNew()
        return
      }
      if (Number(form.value.id) === Number(id)) return
      loadTemplate(id)
    },
    { immediate: true }
)

const onTypeChange = (value) => {
  if (!isNew.value) return
  form.value.body = formatStarter(value, t.value.printTemplates.starterName)
  validationError.value = ''
  preview.value = null
  previewKey.value = ''
}

const onTabChange = (name) => {
  if (name === 'preview' && (previewStale.value || !preview.value)) {
    refreshPreview()
  }
}

const formatBody = () => {
  try {
    const parsed = JSON.parse(form.value.body)
    form.value.body = JSON.stringify(parsed, null, 2)
    validationError.value = ''
  } catch (err) {
    validationError.value = `${t.value.printTemplates.invalidJson}: ${err.message}`
  }
}

const cloneTemplate = () => {
  if (isNew.value) return
  const baseName = form.value.name.trim() || t.value.printTemplates.newTemplate
  cloneDraft.value = true
  form.value = {
    id: null,
    name: `${baseName}${t.value.printTemplates.cloneSuffix}`,
    printType: form.value.printType,
    body: form.value.body
  }
  validationError.value = ''
  activeTab.value = 'template'
}

const save = async () => {
  const name = form.value.name.trim()
  if (!name) {
    message.warning(t.value.printTemplates.nameRequired)
    return
  }

  let body
  try {
    body = JSON.parse(form.value.body)
  } catch (err) {
    validationError.value = `${t.value.printTemplates.invalidJson}: ${err.message}`
    activeTab.value = 'template'
    return
  }

  const wasNew = isNew.value
  const payload = {
    name,
    print_type: form.value.printType,
    body
  }

  saving.value = true
  validationError.value = ''
  try {
    const saved = wasNew
        ? await printTemplatesApi.create(payload)
        : await printTemplatesApi.update(form.value.id, payload)

    form.value.id = saved.id
    form.value.name = name
    form.value.printType = saved.print_type || form.value.printType
    cloneDraft.value = false
    savedSnapshot.value = buildSnapshot(form.value)

    message.success(wasNew ? t.value.printTemplates.created : t.value.printTemplates.saved)
    emit('saved', saved)
    refreshPreview()
  } catch (err) {
    validationError.value = err.message
    message.error(err.message)
  } finally {
    saving.value = false
  }
}

const remove = async () => {
  deleting.value = true
  try {
    await printTemplatesApi.remove(form.value.id)
    message.success(t.value.printTemplates.deleted)
    emit('deleted', form.value.id)
  } catch (err) {
    message.error(err.message)
  } finally {
    deleting.value = false
  }
}

</script>

<style scoped>
.editor-foot-left {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-right: auto;
  flex-shrink: 0;
}

.json-form-item :deep(.n-form-item-label) {
  width: 100%;
}

.json-label-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  width: 100%;
}

.validation-alert {
  margin-top: 12px;
  white-space: pre-wrap;
  font-size: 12px;
}
</style>
