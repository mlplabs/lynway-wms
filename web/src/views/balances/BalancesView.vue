<template>
  <SplitPageLayout
      :title="t.balances?.title || 'Остатки'"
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
          :placeholder="t.balances?.searchPlaceholder || 'Товар, SKU, ячейка, тара, партия или серия...'"
          @clear="filters.q = ''"
      />
      <!-- Место для будущих фильтров: Склад, Зона, Только в наличии и т.д. -->
    </template>

    <template #aside>
      <BalanceDetailsAside
          v-if="asideOpen"
          :balance="activeBalance"
          :balance-id="activeId"
          @close="closeAside"
      />
    </template>
  </SplitPageLayout>
</template>

<script setup>
import { ref, computed, h, onMounted } from 'vue'
import { NInput, NTag } from 'naive-ui'
import { balancesApi } from '@/api/balances'
import { useInfiniteCursor } from '@/composables/useInfiniteCursor'
import { useMasterDetail } from '@/composables/useMasterDetail'
import { useI18n } from '@/composables/useI18n'
import SplitPageLayout from '@/components/common/SplitPageLayout.vue'
import BalanceDetailsAside from './BalanceDetailsAside.vue'

const { t } = useI18n()

const filters = ref({
  q: '',
  warehouse_id: null,
  zone_id: null
})

const { items, loading, hasMore, loadMore, reload } = useInfiniteCursor(
    balancesApi.getBalances,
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

const activeBalance = computed(() =>
    activeId.value ? items.value.find((row) => row.id === activeId.value) || null : null
)

const columns = computed(() => [
  {
    title: t.value.balances?.colItem || 'Номенклатура',
    key: 'item_name',
    minWidth: 220,
    ellipsis: { tooltip: true },
    render: (row) => row.item_name || row.item?.name || '—'
  },
  {
    title: t.value.balances?.colLocation || 'Локация',
    key: 'location',
    minWidth: 180,
    render: (row) => {
      const parts = [row.warehouse_name, row.zone_name, row.cell_name].filter(Boolean)
      return parts.length ? parts.join(' / ') : '—'
    }
  },
  {
    title: t.value.balances?.colContainer || 'Тара',
    key: 'container_name',
    width: 150,
    render: (row) =>
        row.container_name
            ? h(NTag, { size: 'small', bordered: false }, () => row.container_name)
            : h('span', { style: 'color: var(--text-muted)' }, '—')
  },
  {
    title: t.value.balances?.colLot || 'Партия',
    key: 'lot_name',
    width: 150,
    ellipsis: { tooltip: true },
    render: (row) => row.lot_name
        ? h('span', { class: 'mono' }, row.lot_name)
        : h('span', { style: 'color: var(--text-muted)' }, '—')
  },
  {
    title: t.value.balances?.colSerial || 'Серия',
    key: 'serial_name',
    width: 150,
    ellipsis: { tooltip: true },
    render: (row) => row.serial_name
        ? h('span', { class: 'mono' }, row.serial_name)
        : h('span', { style: 'color: var(--text-muted)' }, '—')
  },
  {
    title: t.value.balances?.colQty || 'Количество',
    key: 'quantity',
    width: 120,
    align: 'right',
    render: (row) => h('span', { class: 'mono', style: 'font-weight: 600' }, row.quantity ?? 0)
  }
])

onMounted(reload)
</script>
