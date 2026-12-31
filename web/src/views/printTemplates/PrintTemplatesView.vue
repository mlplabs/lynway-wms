<template>
  <SplitPageLayout
      class="print-templates-page"
      :title="t.printTemplates.title"
      :columns="columns"
      :data="filteredItems"
      :loading="loading"
      :row-class-name="rowClassName"
      :row-props="rowProps"
  >
    <template #filters>
      <n-input
          v-model:value="filters.q"
          size="small"
          clearable
          style="width: 260px"
          :placeholder="t.printTemplates.searchPlaceholder"
      />
      <n-select
          v-model:value="filters.printType"
          size="small"
          clearable
          style="width: 200px"
          :placeholder="t.printTemplates.allTypes"
          :options="typeOptions"
      />
    </template>

    <template #actions>
      <n-button type="primary" size="small" @click="openCreate">
        <template #icon><n-icon><AddOutline /></n-icon></template>
        {{ t.printTemplates.addBtn }}
      </n-button>
    </template>

    <template #aside>
      <PrintTemplateEditor
          v-if="asideOpen"
          :template-id="activeId"
          @close="closeAside"
          @saved="onSaved"
          @deleted="onDeleted"
      />
    </template>
  </SplitPageLayout>
</template>

<script setup>
import { ref, computed, h, onMounted } from 'vue'
import { NButton, NIcon, NInput, NSelect, NTag, useMessage } from 'naive-ui'
import { AddOutline } from '@vicons/ionicons5'
import { printTemplatesApi } from '@/api/printTemplates'
import { useI18n } from '@/composables/useI18n'
import { useMasterDetail } from '@/composables/useMasterDetail'
import SplitPageLayout from '@/components/common/SplitPageLayout.vue'
import PrintTemplateEditor from './PrintTemplateEditor.vue'
import {
  PRINT_TYPES, formatNumber, isDocumentMediaKind, printTypeLabel
} from './printTypes'

const { t } = useI18n()
const message = useMessage()

const items = ref([])
const loading = ref(false)
const filters = ref({
  q: '',
  printType: null
})

const typeOptions = computed(() =>
    PRINT_TYPES.map((type) => ({
      label: t.value.printTemplates.types[type.labelKey],
      value: type.value
    }))
)

const formatMedia = (row) => {
  const kind = isDocumentMediaKind(row.media_kind)
      ? t.value.printTemplates.mediaDocument
      : t.value.printTemplates.mediaLabel
  return `${kind} ${formatNumber(row.width_mm)} × ${formatNumber(row.height_mm)} ${t.value.printTemplates.unitMm}`
}

const formatDate = (value) => {
  if (!value) return '—'
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) return String(value)
  return d.toLocaleString(undefined, {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit'
  })
}

async function reload() {
  loading.value = true
  try {
    const res = await printTemplatesApi.list()
    items.value = Array.isArray(res) ? res : []
  } catch (err) {
    message.error(err.message)
  } finally {
    loading.value = false
  }
}

const filteredItems = computed(() => {
  const q = filters.value.q.trim().toLowerCase()
  return items.value.filter((row) => {
    if (filters.value.printType && row.print_type !== filters.value.printType) {
      return false
    }
    if (!q) return true
    const typeLabel = printTypeLabel(row.print_type, t.value.printTemplates.types).toLowerCase()
    const media = formatMedia(row).toLowerCase()
    return (row.name || '').toLowerCase().includes(q)
        || typeLabel.includes(q)
        || media.includes(q)
  })
})

const {
  asideOpen,
  activeId,
  openCreate,
  closeAside,
  onSaved,
  onDeleted,
  rowClassName,
  rowProps
} = useMasterDetail({
  items,
  reload
})

const columns = computed(() => [
  {
    title: t.value.printTemplates.colName,
    key: 'name',
    minWidth: 200,
    ellipsis: { tooltip: true }
  },
  {
    title: t.value.printTemplates.colType,
    key: 'print_type',
    width: 165,
    render: (row) => h(
        NTag,
        { size: 'small', bordered: false },
        { default: () => printTypeLabel(row.print_type, t.value.printTemplates.types) }
    )
  },
  {
    title: t.value.printTemplates.colMedia,
    key: 'media_kind',
    minWidth: 190,
    render: (row) => formatMedia(row)
  },
  {
    title: t.value.printTemplates.colUpdatedAt,
    key: 'updated_at',
    width: 160,
    render: (row) => formatDate(row.updated_at)
  }
])

onMounted(reload)
</script>
