<template>
  <div class="split-page">
    <div class="split-toolbar">
      <div style="display: flex; align-items: center; gap: 10px; flex-wrap: wrap">
        <h1 style="font-size: 20px; font-weight: 700; margin-right: 8px">{{ t.items.title }}</h1>

        <n-input
            v-model:value="filters.q"
            size="small"
            clearable
            style="width: 280px"
            :placeholder="t.items.searchPlaceholder"
        />

        <n-select
            v-model:value="filters.manufacturer_id"
            size="small"
            clearable
            filterable
            style="width: 200px"
            :placeholder="t.items.allManufacturers"
            :options="manufacturerOptions"
        />

        <button
            type="button"
            :class="['filter-toggle-btn', { active: filters.in_stock_only }]"
            @click="filters.in_stock_only = !filters.in_stock_only"
        >
          <n-icon size="14"><CubeOutline /></n-icon>
          <span>{{ t.items.inStockOnly }}</span>
        </button>

      </div>

      <n-button type="primary" size="small" @click="openCreate">
        <template #icon><n-icon><AddOutline /></n-icon></template>
        {{ t.items.addBtn }}
      </n-button>
    </div>

    <div class="split-body">
      <div class="split-main surface-card" style="padding: 0">
        <n-data-table
            :columns="columns"
            :data="items"
            :loading="loading"
            :bordered="false"
            flex-height
            style="height: 100%"
            :row-class-name="rowClassName"
            :row-props="rowProps"
            @scroll="onTableScroll"
        />
      </div>

      <ItemDetailsAside
          v-if="asideOpen"
          :item-id="activeItemId"
          :initial-manufacturers="manufacturers"
          @close="closeAside"
          @saved="onItemSaved"
      />
    </div>
  </div>
</template>

<script setup>
import { ref, computed, h, onMounted, onBeforeUnmount, watch } from 'vue'
import { useRoute } from 'vue-router'
import { NInput, NSelect, NButton, NIcon, NDataTable, NTag } from 'naive-ui'
import { AddOutline, CubeOutline } from '@vicons/ionicons5'
import { catalogApi } from '@/api/catalog'
import { useInfiniteCursor } from '@/composables/useInfiniteCursor'
import { useI18n } from '@/composables/useI18n'
import ItemDetailsAside from './ItemDetailsAside.vue'
import { useTableKeyboard } from '@/composables/useTableKeyboard'

const route = useRoute()
const { t } = useI18n()

const filters = ref({
  q: '',
  manufacturer_id: null,
  in_stock_only: false
})

const { items, loading, hasMore, loadMore, reload } = useInfiniteCursor(
    catalogApi.getItems,
    filters,
    50
)

const manufacturers = ref([])
const asideOpen = ref(false)
const activeItemId = ref(null)

const manufacturerOptions = computed(() =>
    manufacturers.value.map((m) => ({ label: m.name, value: m.id }))
)

const onTableScroll = (e) => {
  const el = e.target
  if (!el || !hasMore.value) return
  if (el.scrollHeight - el.scrollTop - el.clientHeight < 120) {
    loadMore()
  }
}

const columns = computed(() => [
  {
    title: t.value.items.colSku,
    key: 'sku',
    width: 130,
    render: (row) =>
        h('span', { class: 'mono', style: 'color: var(--accent-primary); font-weight: 600' }, row.sku || '—')
  },
  { title: t.value.items.colName, key: 'name', ellipsis: { tooltip: true } },
  {
    title: t.value.items.colBarcode,
    key: 'barcode',
    width: 150,
    render: (row) =>
        h('span', { class: 'mono', style: row.barcode ? '' : 'color: var(--text-muted)' }, row.barcode || '—')
  },
  {
    title: t.value.items.colManufacturer,
    key: 'manufacturer_name',
    width: 160,
    ifShow: () => !asideOpen.value,
    render: (row) => row.manufacturer_name || '—'
  },
  {
    title: t.value.items.colTags,
    key: 'tags',
    width: 210,
    ifShow: () => !asideOpen.value,
    render: (row) =>
        h(
            'div',
            { style: 'display: flex; gap: 4px; flex-wrap: wrap' },
            (row.tags || []).map((tag) => h(NTag, { size: 'tiny' }, () => tag))
        )
  }
])

const rowClassName = (row) => (asideOpen.value && activeItemId.value === row.id ? 'row-selected' : '')

const rowProps = (row) => ({
  style: 'cursor: pointer',
  onClick: () => {
    activeItemId.value = row.id
    asideOpen.value = true
  }
})

const openCreate = () => {
  activeItemId.value = null
  asideOpen.value = true
}

const closeAside = () => {
  asideOpen.value = false
  activeItemId.value = null
}

const onItemSaved = (saved) => {
  if (saved?.id) activeItemId.value = saved.id
  reload()
}

watch(
    () => route.query.focus,
    (focusId) => {
      if (focusId) {
        activeItemId.value = Number(focusId) || focusId
        asideOpen.value = true
      }
    },
    { immediate: true }
)

useTableKeyboard({
  items,
  activeId: activeItemId,
  hasMore,
  loadMore,
  onSelect: (row) => {
    activeItemId.value = row.id
    asideOpen.value = true
  },
  onClose: closeAside
})

onMounted(async () => {
  reload()
  try {
    const res = await catalogApi.getManufacturers({ limit: 200 })
    manufacturers.value = Array.isArray(res?.items) ? res.items : Array.isArray(res) ? res : []
  } catch {
    // Справочник производителей опционален
  }
})

</script>
