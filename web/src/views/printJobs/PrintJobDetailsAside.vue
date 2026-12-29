<template>
  <aside class="split-aside">
    <div class="aside-head">
      <div style="min-width: 0">
        <div style="font-size: 15px; font-weight: 600; white-space: nowrap; overflow: hidden; text-overflow: ellipsis">
          {{ t.printJobs.detailsTitle }}
        </div>
        <div v-if="jobId != null" class="mono" style="font-size: 12px; color: var(--accent-primary)">
          #{{ jobId }}
        </div>
      </div>

      <n-button quaternary circle size="small" @click="$emit('close')">
        <template #icon><n-icon><CloseOutline /></n-icon></template>
      </n-button>
    </div>

    <div class="aside-body">
      <n-form label-placement="top" size="small">
        <n-form-item :label="t.printJobs.fieldId">
          <n-input :value="job ? String(job.id) : ''" readonly class="mono" />
        </n-form-item>
        <n-form-item :label="t.printJobs.fieldPrinter">
          <n-input :value="printerLabel" readonly />
        </n-form-item>
        <n-form-item :label="t.printJobs.fieldPrinterType">
          <n-input :value="printerTypeLabel" readonly />
        </n-form-item>
        <n-form-item :label="t.printJobs.fieldStatus">
          <n-input :value="statusLabel" readonly />
        </n-form-item>
        <n-form-item :label="t.printJobs.fieldCreatedBy">
          <n-input :value="createdByLabel" readonly />
        </n-form-item>
        <n-form-item :label="t.printJobs.fieldCreatedAt">
          <n-input :value="formatDate(job?.created_at)" readonly class="mono" />
        </n-form-item>
        <n-form-item :label="t.printJobs.fieldErrorText">
          <n-input
              :value="job?.error_text || ''"
              type="textarea"
              :autosize="{ minRows: 3, maxRows: 10 }"
              readonly
          />
        </n-form-item>
      </n-form>
    </div>

    <div class="aside-foot" style="justify-content: flex-end">
      <n-button size="small" @click="$emit('close')">{{ t.printJobs.close }}</n-button>
    </div>
  </aside>
</template>

<script setup>
import { computed } from 'vue'
import { NButton, NIcon, NForm, NFormItem, NInput } from 'naive-ui'
import { CloseOutline } from '@vicons/ionicons5'
import { useI18n } from '@/composables/useI18n'

const props = defineProps({
  job: Object,
  jobId: [Number, String, null]
})
defineEmits(['close'])

const { t } = useI18n()

const printerLabel = computed(() => {
  const job = props.job
  if (!job) return ''
  if (job.printer_name) return job.printer_name
  if (job.printer_id != null) return `#${job.printer_id}`
  return '—'
})

const printerTypeLabel = computed(() => {
  const value = props.job?.printer_type
  if (value === 'thermal') return t.value.printJobs.typeThermal
  if (value === 'document') return t.value.printJobs.typeDocument
  if (!value) return '—'
  return String(value)
})

const statusLabel = computed(() => {
  const value = props.job?.status
  switch (value) {
    case 0:
      return t.value.printJobs.statusPending
    case 1:
      return t.value.printJobs.statusProcessing
    case 11:
      return t.value.printJobs.statusSuccess
    case 12:
      return t.value.printJobs.statusError
    default:
      return value == null ? '—' : String(value)
  }
})

const createdByLabel = computed(() => {
  const job = props.job
  if (!job) return ''
  if (job.created_by_name) return job.created_by_name
  if (job.created_by != null) return `#${job.created_by}`
  return t.value.printJobs.system
})

const formatDate = (value) => {
  if (!value) return '—'
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) return String(value)
  return d.toLocaleString()
}
</script>
