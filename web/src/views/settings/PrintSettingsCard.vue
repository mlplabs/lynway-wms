<template>
  <n-spin :show="loading" class="settings-print-spin">
    <div class="settings-print">
      <n-alert v-if="loadError" type="error" :show-icon="true" class="settings-alert">
        <div class="settings-alert-row">
          <span>{{ loadError }}</span>
          <n-button size="tiny" secondary @click="load">{{ t.settings.actions.retry }}</n-button>
        </div>
      </n-alert>

      <template v-else-if="settings">
        <section class="settings-subsection">
          <h3 class="settings-subtitle">{{ t.settings.sections.defaultPrinters }}</h3>
          <div class="settings-fields">
            <div class="setting-type-block">
              <SettingSelectField
                  v-for="kind in printerKinds"
                  :key="kind"
                  :title="defaultPrinterTitle(kind)"
                  :description="defaultPrinterDescription(kind)"
                  :value="draft.printers[kind]"
                  :options="printerKindOptions(kind)"
                  :problem="printerProblem(settings.printers[kind], draft.printers[kind])"
                  :disabled="saving"
                  @update:value="(value) => setKindPrinter(kind, value)"
              />
            </div>
          </div>
        </section>

        <section class="settings-subsection">
          <h3 class="settings-subtitle">{{ t.settings.sections.printTypes }}</h3>
          <div class="settings-fields">
            <div
                v-for="item in settings.print_types"
                :key="item.print_type"
                class="setting-type-block"
            >
              <div class="setting-type-title">{{ printTypeName(item.print_type) }}</div>

              <div class="setting-type-fields">
                <SettingSelectField
                    :title="t.settings.printType.template.title"
                    :description="t.settings.printType.template.description"
                    :value="draft.types[item.print_type]?.template"
                    :options="templateOptions(item.print_type)"
                    :problem="templateProblem(item.template)"
                    :disabled="saving"
                    @update:value="(value) => setTypeTemplate(item.print_type, value)"
                />

                <SettingSelectField
                    :title="t.settings.printType.printer.title"
                    :description="t.settings.printType.printer.description"
                    :value="draft.types[item.print_type]?.printer"
                    :options="printTypePrinterOptions(item.print_type)"
                    :problem="printerProblem(item.printer, draft.types[item.print_type]?.printer)"
                    :disabled="saving"
                    @update:value="(value) => setTypePrinter(item.print_type, value)"
                />
              </div>
            </div>
          </div>
        </section>

        <n-alert v-if="saveError" type="error" :show-icon="true" class="settings-alert">
          {{ saveError }}
        </n-alert>

        <div class="settings-card-actions">
          <n-button
              size="small"
              :disabled="!isDirty || saving || loading"
              @click="resetDraft"
          >
            {{ t.settings.actions.reset }}
          </n-button>
          <n-button
              size="small"
              type="primary"
              :loading="saving"
              :disabled="!isDirty || saving || loading"
              @click="save"
          >
            {{ t.settings.actions.save }}
          </n-button>
        </div>
      </template>
    </div>
  </n-spin>
</template>

<script setup>
import { computed, onMounted, ref, watch } from 'vue'
import { NAlert, NButton, NSpin, useMessage } from 'naive-ui'
import { printSettingsApi } from '@/api/printSettings'
import { useI18n } from '@/composables/useI18n'
import {
  formatNumber,
  isDocumentMediaKind,
  printTypeLabel,
  printTypePrinterKind
} from '@/views/printTemplates/printTypes'
import SettingSelectField from './SettingSelectField.vue'

const props = defineProps({
  printers: { type: Array, default: () => [] },
  templates: { type: Array, default: () => [] }
})

const emit = defineEmits(['dirty-change'])

const { t } = useI18n()
const message = useMessage()

const printerKinds = ['thermal', 'document']

const settings = ref(null)
const savedDraft = ref(emptyDraft())
const draft = ref(emptyDraft())
const loading = ref(false)
const saving = ref(false)
const loadError = ref('')
const saveError = ref('')

function emptyDraft() {
  return { printers: {}, types: {} }
}

function clone(value) {
  return JSON.parse(JSON.stringify(value))
}

function kindPrinterDisplay(own) {
  if (own?.state === 'set' && own.printer_id != null) return `id:${own.printer_id}`
  if (own?.state === 'invalid') return 'state:invalid'
  return 'state:auto'
}

function typePrinterDisplay(own) {
  if (own?.state === 'set' && own.printer_id != null) return `id:${own.printer_id}`
  if (own?.state === 'auto') return 'state:auto'
  if (own?.state === 'invalid') return 'state:invalid'
  return 'state:unset'
}

function templateDisplay(own) {
  if (own?.state === 'set' && own.template_id != null) return `id:${own.template_id}`
  if (own?.state === 'invalid') return 'state:invalid'
  return 'state:disabled'
}

function buildDraft(data) {
  const res = emptyDraft()
  for (const kind of printerKinds) {
    res.printers[kind] = kindPrinterDisplay(data?.printers?.[kind]?.own)
  }
  for (const item of data?.print_types || []) {
    res.types[item.print_type] = {
      template: templateDisplay(item.template?.own),
      printer: typePrinterDisplay(item.printer?.own)
    }
  }
  return res
}

function parseKindPrinterValue(value) {
  if (value === 'state:auto') return { state: 'auto' }
  const id = parseId(value)
  if (id) return { state: 'set', printer_id: id }
  return null
}

function parseTypePrinterValue(value) {
  if (value === 'state:unset') return { state: 'unset' }
  if (value === 'state:auto') return { state: 'auto' }
  const id = parseId(value)
  if (id) return { state: 'set', printer_id: id }
  return null
}

function parseTemplateValue(value) {
  if (value === 'state:disabled') return { state: 'disabled' }
  const id = parseId(value)
  if (id) return { state: 'set', template_id: id }
  return null
}

function parseId(value) {
  if (typeof value !== 'string' || !value.startsWith('id:')) return null
  const id = Number(value.slice(3))
  return Number.isInteger(id) && id > 0 ? id : null
}

function buildPatch() {
  const patch = {}
  const printers = {}
  for (const kind of printerKinds) {
    const cur = draft.value.printers[kind]
    if (cur !== savedDraft.value.printers[kind]) {
      const op = parseKindPrinterValue(cur)
      if (op) printers[kind] = op
    }
  }
  if (Object.keys(printers).length) patch.printers = printers

  const types = {}
  for (const printType of Object.keys(draft.value.types)) {
    const cur = draft.value.types[printType]
    const old = savedDraft.value.types[printType] || {}
    const entry = {}
    if (cur.template !== old.template) {
      const op = parseTemplateValue(cur.template)
      if (op) entry.template = op
    }
    if (cur.printer !== old.printer) {
      const op = parseTypePrinterValue(cur.printer)
      if (op) entry.printer = op
    }
    if (Object.keys(entry).length) types[printType] = entry
  }
  if (Object.keys(types).length) patch.print_types = types
  return patch
}

const isDirty = computed(() =>
    JSON.stringify(draft.value) !== JSON.stringify(savedDraft.value)
)

watch(isDirty, (value) => emit('dirty-change', value), { immediate: true })

function applySettings(data) {
  settings.value = data
  savedDraft.value = buildDraft(data)
  draft.value = clone(savedDraft.value)
}

async function load() {
  loading.value = true
  loadError.value = ''
  saveError.value = ''
  try {
    const data = await printSettingsApi.getBase()
    applySettings(data)
  } catch (err) {
    settings.value = null
    loadError.value = err?.message || t.value.settings.loadError
  } finally {
    loading.value = false
  }
}

onMounted(load)

function resetDraft() {
  draft.value = clone(savedDraft.value)
  saveError.value = ''
}

function discard() {
  resetDraft()
}

defineExpose({ discard, save })

async function save() {
  if (saving.value) return false
  if (!isDirty.value) return true
  const patch = buildPatch()
  if (!Object.keys(patch).length) return true
  saving.value = true
  saveError.value = ''
  try {
    const data = await printSettingsApi.updateBase(patch)
    applySettings(data)
    message.success(t.value.settings.saved)
    return true
  } catch (err) {
    saveError.value = err?.message || t.value.settings.saveError
    message.error(saveError.value)
    return false
  } finally {
    saving.value = false
  }
}

function setKindPrinter(kind, value) {
  draft.value.printers[kind] = value
}

function setTypeTemplate(printType, value) {
  if (!draft.value.types[printType]) draft.value.types[printType] = {}
  draft.value.types[printType].template = value
}

function setTypePrinter(printType, value) {
  if (!draft.value.types[printType]) draft.value.types[printType] = {}
  draft.value.types[printType].printer = value
}

function defaultPrinterTitle(kind) {
  return t.value.settings.defaultPrinters[kind]?.title || kind
}

function defaultPrinterDescription(kind) {
  return t.value.settings.defaultPrinters[kind]?.description || ''
}

function printTypeName(printType) {
  return printTypeLabel(printType, t.value.printTemplates.types)
}

function printersForKind(kind) {
  return props.printers.filter((printer) => !printer.type || printer.type === kind)
}

function printerLabel(printer) {
  const name = printer.name || `#${printer.id}`
  return printer.is_online ? name : `${name}${t.value.settings.options.offlineSuffix}`
}

function invalidOption() {
  return { label: t.value.settings.options.invalid, value: 'state:invalid', disabled: true }
}

function ensurePrinterOption(options, value) {
  if (typeof value !== 'string' || !value.startsWith('id:')) return options
  if (options.some((opt) => opt.value === value)) return options
  const id = parseId(value)
  const printer = props.printers.find((item) => item.id === id)
  return [
    ...options,
    {
      label: printer
          ? printerLabel(printer)
          : t.value.settings.options.missingPrinter.replace('{id}', String(id)),
      value
    }
  ]
}

function printerKindOptions(kind) {
  const options = [
    { label: t.value.settings.options.autoPrinter, value: 'state:auto' },
    ...printersForKind(kind).map((printer) => ({
      label: printerLabel(printer),
      value: `id:${printer.id}`
    }))
  ]
  const current = draft.value.printers?.[kind]
  if (current === 'state:invalid') options.push(invalidOption())
  return ensurePrinterOption(options, current)
}

function printTypePrinterOptions(printType) {
  const kind = printTypePrinterKind(printType)
  const fallbackLabel = kind === 'document'
      ? t.value.settings.options.sameAsDocumentPrinter
      : t.value.settings.options.sameAsLabelPrinter
  const options = [
    { label: fallbackLabel, value: 'state:unset' },
    { label: t.value.settings.options.autoTypePrinter, value: 'state:auto' },
    ...printersForKind(kind).map((printer) => ({
      label: printerLabel(printer),
      value: `id:${printer.id}`
    }))
  ]
  const current = draft.value.types?.[printType]?.printer
  if (current === 'state:invalid') options.push(invalidOption())
  return ensurePrinterOption(options, current)
}

function templatesForType(printType) {
  return props.templates.filter((tpl) => !tpl.print_type || tpl.print_type === printType)
}

function templateLabel(tpl) {
  const kind = isDocumentMediaKind(tpl.media_kind)
      ? t.value.printTemplates.mediaDocument
      : t.value.printTemplates.mediaLabel
  const media = `${kind} ${formatNumber(tpl.width_mm)} × ${formatNumber(tpl.height_mm)} ${t.value.printTemplates.unitMm}`
  return `${tpl.name} · ${media}`
}

function ensureTemplateOption(options, value) {
  if (typeof value !== 'string' || !value.startsWith('id:')) return options
  if (options.some((opt) => opt.value === value)) return options
  const id = parseId(value)
  const tpl = props.templates.find((item) => item.id === id)
  return [
    ...options,
    {
      label: tpl
          ? templateLabel(tpl)
          : t.value.settings.options.missingTemplate.replace('{id}', String(id)),
      value
    }
  ]
}

function templateOptions(printType) {
  const options = [
    { label: t.value.settings.options.noTemplate, value: 'state:disabled' },
    ...templatesForType(printType).map((tpl) => ({
      label: templateLabel(tpl),
      value: `id:${tpl.id}`
    }))
  ]
  const current = draft.value.types?.[printType]?.template
  if (current === 'state:invalid') options.push(invalidOption())
  return ensureTemplateOption(options, current)
}

function printerProblem(entry, selected) {
  if (!selected || (selected !== 'state:invalid' && !selected.startsWith('id:'))) return null
  const status = entry?.status
  if (!status || status === 'ok' || status === 'need_media' || status === 'mismatch') return null
  const message = t.value.settings.statuses.printer[status]
  if (!message) return null
  return {
    message,
    level: status === 'unavailable' ? 'warning' : 'danger',
    detail: entry?.reason || ''
  }
}

function templateProblem(entry) {
  const status = entry?.status
  if (!status || status === 'ok' || status === 'disabled') return null
  const message = t.value.settings.statuses.template[status]
  if (!message) return null
  return {
    message,
    level: status === 'need_template' ? 'warning' : 'danger',
    detail: entry?.reason || ''
  }
}
</script>

<style scoped>
.settings-print {
  display: flex;
  flex-direction: column;
  gap: 24px;
}

.settings-alert {
  white-space: pre-wrap;
}

.settings-alert-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex-wrap: wrap;
}

.settings-subsection {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.settings-subtitle {
  margin: 0;
  font-size: 14px;
  font-weight: 600;
  color: var(--text-primary);
}

.settings-fields {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.setting-type-block {
  display: flex;
  flex-direction: column;
  gap: 16px;
  min-width: 0;
  padding: 16px;
  border: 1px solid var(--border-subtle);
  border-radius: 8px;
  background: var(--bg-app);
}

.setting-type-title {
  font-size: 14px;
  font-weight: 600;
  color: var(--text-primary);
}

.setting-type-fields {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  column-gap: 24px;
  row-gap: 8px;
}

.setting-type-fields > .setting-field {
  display: grid;
  grid-row: 1 / span 3;
  grid-template-rows: subgrid;
  row-gap: 8px;
}

.setting-type-block > .setting-field + .setting-field {
  padding-top: 16px;
  border-top: 1px solid var(--border-subtle);
}

@media (max-width: 820px) {
  .setting-type-fields {
    grid-template-columns: 1fr;
    row-gap: 16px;
  }

  .setting-type-fields > .setting-field {
    display: flex;
    grid-row: auto;
    grid-template-rows: none;
    gap: 8px;
  }

  .setting-type-fields > .setting-field + .setting-field {
    padding-top: 16px;
    border-top: 1px solid var(--border-subtle);
  }
}

.settings-card-actions {
  display: flex;
  justify-content: flex-end;
  align-items: center;
  gap: 8px;
  padding-top: 16px;
  border-top: 1px solid var(--border-subtle);
}
</style>
