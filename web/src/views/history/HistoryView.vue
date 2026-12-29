<template>
  <SplitPageLayout
      :title="t.history?.title || 'Журнал движений'"
      :columns="columns"
      :data="items"
      :loading="loading"
      :has-more="hasMore"
      :row-class-name="rowClassName"
      :row-props="rowProps"
      @load-more="loadMore"
  >
    <template #filters>
      <n-input
          v-model:value="filters.q"
          size="small"
          clearable
          style="width: 280px"
          :placeholder="t.history?.searchPlaceholder || 'Товар, SKU, ячейка, тара, партия, серия или row_id...'"
          @clear="filters.q = ''"
      />
      <!-- Задел под отборы: cell_id, item_id, container_id, direction ('in' | 'out'), row_id -->
    </template>

    <template #aside>
      <HistoryDetailsAside
          v-if="asideOpen"
          :entry="activeEntry"
          :entry-id="activeId"
          @filter-row-id="filters.row_id = $event"
          @close="closeAside"
      />
    </template>
  </SplitPageLayout>
</template>

<script setup>
import { ref, computed, h, onMounted } from 'vue'
import { NInput, NTag } from 'naive-ui'
import { historyApi } from '@/api/history'
import { useInfiniteCursor } from '@/composables/useInfiniteCursor'
import { useMasterDetail } from '@/composables/useMasterDetail'
import { useI18n } from '@/composables/useI18n'
import SplitPageLayout from '@/components/common/SplitPageLayout.vue'
import HistoryDetailsAside from './HistoryDetailsAside.vue'

const { t } = useI18n()

const filters = ref({
  q: '',
  direction: null,
  row_id: '',
  warehouse_id: null,
  zone_id: null,
  cell_id: null,
  container_id: null,
  item_id: null
})

const { items, loading, hasMore, loadMore, reload } = useInfiniteCursor(
    historyApi.getHistory,
    filters,
    50
)

const {
  asideOpen,
  activeId,
  closeAside,
  rowClassName,
  rowProps
} = useMasterDetail({
  items,
  filters,
  hasMore,
  loadMore,
  reload
})

const activeEntry = computed(() =>
    activeId.value ? items.value.find((row) => row.id === activeId.value) || null : null
)

const formatDate = (val) => {
  if (!val) return '—'
  return new Date(val).toLocaleString('ru-RU', {
    day: '2-digit',
    month: '2-digit',
    year: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit'
  })
}

const columns = computed(() => [
  {
    title: t.value.history?.colDate || 'Время',
    key: 'created_at',
    width: 155,
    render: (row) => h('span', { class: 'mono', style: 'color: var(--text-muted)' }, formatDate(row.created_at))
  },
  {
    title: t.value.history?.colLocation || 'Локация',
    key: 'location',
    minWidth: 200,
    ellipsis: { tooltip: true },
    render: (row) => [row.warehouse_name, row.zone_name, row.cell_name].filter(Boolean).join(' / ') || '—'
  },
  {
    title: t.value.history?.colEntity || 'Номенклатура / Тара',
    key: 'entity',
    minWidth: 210,
    ellipsis: { tooltip: true },
    render: (row) => {
      if (row.item_name) return row.item_name
      if (row.container_name) {
        return h(NTag, { size: 'small', bordered: false }, () => row.container_name)
      }
      return '—'
    }
  },
  {
    title: t.value.history?.colContainer || 'Тара',
    key: 'container_name',
    width: 150,
    ellipsis: { tooltip: true },
    render: (row) => {
      if (!row.item_id || !row.container_name) {
        return h('span', { style: 'color: var(--text-muted)' }, '—')
      }
      return h(NTag, { size: 'small', bordered: false, type: 'info' }, () => row.container_name)
    }
  },
  {
    title: t.value.history?.colLot || 'Партия',
    key: 'lot_name',
    width: 150,
    ellipsis: { tooltip: true },
    render: (row) => row.lot_name
        ? h('span', { class: 'mono' }, row.lot_name)
        : h('span', { style: 'color: var(--text-muted)' }, '—')
  },
  {
    title: t.value.history?.colSerial || 'Серия',
    key: 'serial_name',
    width: 150,
    ellipsis: { tooltip: true },
    render: (row) => row.serial_name
        ? h('span', { class: 'mono' }, row.serial_name)
        : h('span', { style: 'color: var(--text-muted)' }, '—')
  },
  {
    title: t.value.history?.colQty || 'Движение',
    key: 'quantity',
    width: 110,
    align: 'right',
    render: (row) => {
      const qty = row.quantity ?? 0
      const sign = qty > 0 ? '+' : ''
      const color = qty > 0 ? 'var(--success-color, #18a058)' : 'var(--error-color, #d03050)'
      return h('span', { class: 'mono', style: `font-weight: 600; color: ${color}` }, `${sign}${qty}`)
    }
  },
  {
    title: t.value.history?.colUser || 'Исполнитель',
    key: 'user_name',
    width: 150,
    ellipsis: { tooltip: true },
    render: (row) => row.user_name || 'Система'
  }
])

onMounted(reload)
</script>
