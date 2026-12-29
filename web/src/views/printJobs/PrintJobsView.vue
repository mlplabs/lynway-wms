<template>
  <SplitPageLayout
      :title="t.printJobs.title"
      :columns="columns"
      :data="items"
      :loading="loading"
      :row-class-name="rowClassName"
      :row-props="rowProps"
  >
    <template #aside>
      <PrintJobDetailsAside
          v-if="asideOpen"
          :job="activeJob"
          :job-id="activeId"
          @close="closeAside"
      />
    </template>
  </SplitPageLayout>
</template>

<script setup>
import { ref, computed, h, onMounted } from 'vue'
import { NTag, useMessage } from 'naive-ui'
import { printJobsApi } from '@/api/printJobs'
import { useI18n } from '@/composables/useI18n'
import { useMasterDetail } from '@/composables/useMasterDetail'
import SplitPageLayout from '@/components/common/SplitPageLayout.vue'
import PrintJobDetailsAside from './PrintJobDetailsAside.vue'

const { t } = useI18n()
const message = useMessage()

const items = ref([])
const loading = ref(false)

const formatPrinter = (row) => {
  if (row.printer_name) return row.printer_name
  if (row.printer_id != null) return `#${row.printer_id}`
  return '—'
}

const formatPrinterType = (value) => {
  if (value === 'thermal') return t.value.printJobs.typeThermal
  if (value === 'document') return t.value.printJobs.typeDocument
  if (!value) return '—'
  return String(value)
}

const statusMeta = (value) => {
  switch (value) {
    case 0:
      return { label: t.value.printJobs.statusPending, type: 'default' }
    case 1:
      return { label: t.value.printJobs.statusProcessing, type: 'info' }
    case 11:
      return { label: t.value.printJobs.statusSuccess, type: 'success' }
    case 12:
      return { label: t.value.printJobs.statusError, type: 'error' }
    default:
      return { label: value == null ? '—' : String(value), type: 'default' }
  }
}

async function reload() {
  loading.value = true
  try {
    const res = await printJobsApi.list()
    items.value = Array.isArray(res) ? res : []
  } catch (err) {
    message.error(err.message)
  } finally {
    loading.value = false
  }
}

const {
  asideOpen,
  activeId,
  closeAside,
  rowClassName,
  rowProps
} = useMasterDetail({
  items,
  reload
})

const activeJob = computed(() =>
    activeId.value ? items.value.find((row) => row.id === activeId.value) || null : null
)

const columns = computed(() => [
  {
    title: t.value.printJobs.colId,
    key: 'id',
    width: 90,
    render: (row) => h('span', { class: 'mono' }, row.id)
  },
  {
    title: t.value.printJobs.colPrinter,
    key: 'printer_name',
    minWidth: 200,
    ellipsis: { tooltip: true },
    render: (row) => formatPrinter(row)
  },
  {
    title: t.value.printJobs.colPrinterType,
    key: 'printer_type',
    width: 210,
    render: (row) => formatPrinterType(row.printer_type)
  },
  {
    title: t.value.printJobs.colStatus,
    key: 'status',
    width: 200,
    render: (row) => {
      const meta = statusMeta(row.status)
      return h(
          NTag,
          { size: 'small', type: meta.type, bordered: false },
          { default: () => meta.label }
      )
    }
  }
])

onMounted(reload)
</script>
