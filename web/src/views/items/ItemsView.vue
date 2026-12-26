<template>
  <SplitPageLayout
      :title="t.items.title"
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
          :placeholder="t.items.searchPlaceholder"
          @clear="onSearchClear"
      />

      <n-select
          v-model:value="filters.manufacturer_id"
          size="small"
          clearable
          filterable
          remote
          :loading="loadingManufacturers"
          style="width: 200px"
          :placeholder="t.items.allManufacturers"
          :options="manufacturerOptions"
          @search="onManufacturerSearch"
          @update:show="onManufacturerDropdownToggle"
      />

      <button
          type="button"
          :class="['filter-toggle-btn', { active: filters.in_stock_only }]"
          @click="filters.in_stock_only = !filters.in_stock_only"
      >
        <n-icon size="14"><CubeOutline /></n-icon>
        <span>{{ t.items.inStockOnly }}</span>
      </button>

      <n-tag
          v-if="filters.tag"
          size="small"
          closable
          type="warning"
          @close="clearTagFilter"
      >
        #{{ filters.tag }}
      </n-tag>
    </template>

    <template #actions>
      <n-button type="primary" size="small" @click="openCreate">
        <template #icon><n-icon><AddOutline /></n-icon></template>
        {{ t.items.addBtn }}
      </n-button>
    </template>

    <template #aside>
      <ItemDetailsAside
          v-if="asideOpen"
          :item-id="activeId"
          :initial-manufacturers="manufacturers"
          @close="closeAside"
          @saved="onSaved"
          @deleted="onDeleted"
      />
    </template>
  </SplitPageLayout>
</template>

<script setup>
import { ref, computed, h, onMounted, onBeforeUnmount } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { NInput, NSelect, NButton, NIcon, NTag, NEllipsis, NTooltip } from 'naive-ui'
import { AddOutline, CubeOutline } from '@vicons/ionicons5'
import { catalogApi } from '@/api/catalog'
import { useInfiniteCursor } from '@/composables/useInfiniteCursor'
import { useMasterDetail } from '@/composables/useMasterDetail'
import { useI18n } from '@/composables/useI18n'
import SplitPageLayout from '@/components/common/SplitPageLayout.vue'
import ItemDetailsAside from './ItemDetailsAside.vue'

const route = useRoute()
const router = useRouter()
const { t } = useI18n()

const windowWidth = ref(window.innerWidth)
const onResize = () => {
  windowWidth.value = window.innerWidth
}

const filters = ref({
  q: '',
  tag: null,
  manufacturer_id: null,
  in_stock_only: false
})

const resetFilters = () => {
  filters.value.tag = null
  filters.value.manufacturer_id = null
  filters.value.in_stock_only = false
}

const { items, loading, hasMore, loadMore, reload } = useInfiniteCursor(
    catalogApi.getItems,
    filters,
    50
)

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
  filters,
  hasMore,
  loadMore,
  reload,
  resetFilters,
  onRouteQuery: (query) => {
    const nextTag = query.tag ? String(query.tag) : null
    if (filters.value.tag !== nextTag) {
      filters.value.tag = nextTag
    }
  }
})

const tableWidth = computed(() =>
    asideOpen.value && windowWidth.value > 900
        ? windowWidth.value - 460
        : windowWidth.value
)

const manufacturers = ref([])
const loadingManufacturers = ref(false)
let mfgSearchTimer = null

const manufacturerOptions = computed(() =>
    manufacturers.value.map((m) => ({ label: m.name, value: m.id }))
)

const onManufacturerSearch = (query) => {
  clearTimeout(mfgSearchTimer)
  const q = (query || '').trim()
  mfgSearchTimer = setTimeout(async () => {
    loadingManufacturers.value = true
    try {
      const res = q
          ? await catalogApi.suggestManufacturers(q, 20)
          : await catalogApi.getManufacturers({ l: 50 })
      manufacturers.value = Array.isArray(res?.items) ? res.items : Array.isArray(res) ? res : []
    } catch {
      // Игнорируем ошибку подгрузки справочника
    } finally {
      loadingManufacturers.value = false
    }
  }, 200)
}

const onManufacturerDropdownToggle = (show) => {
  if (!show) {
    const selectedId = filters.value.manufacturer_id
    const selectedObj = selectedId
        ? manufacturers.value.find((m) => m.id === selectedId)
        : null

    onManufacturerSearch('')

    if (selectedObj) {
      manufacturers.value = [selectedObj]
    }
  }
}

const clearTagFilter = () => {
  filters.value.tag = null
  const nextQuery = { ...route.query }
  delete nextQuery.tag
  router.replace({ query: nextQuery })
}

const onSearchClear = () => {
  filters.value.q = ''
  if (filters.value.tag) {
    clearTagFilter()
  }
}

const columns = computed(() => [
  {
    title: t.value.items.colSku,
    key: 'sku',
    width: 155,
    render: (row) => {
      if (!row.sku) return h('span', { class: 'mono', style: 'color: var(--text-muted)' }, '—')
      return h(
          NEllipsis,
          { class: 'mono', style: 'color: var(--accent-primary); font-weight: 600; max-width: 100%' },
          { default: () => row.sku }
      )
    }
  },
  {
    title: t.value.items.colName,
    key: 'name',
    minWidth: 240,
    ellipsis: { tooltip: true }
  },
  {
    title: t.value.items.colBarcode,
    key: 'barcode',
    width: 150,
    ifShow: () => tableWidth.value >= 680,
    render: (row) =>
        h('span', { class: 'mono', style: row.barcode ? '' : 'color: var(--text-muted)' }, row.barcode || '—')
  },
  {
    title: t.value.items.colManufacturer,
    key: 'manufacturer_name',
    width: 175,
    ellipsis: { tooltip: true },
    ifShow: () => !asideOpen.value && tableWidth.value >= 860,
    render: (row) => row.manufacturer_name || '—'
  },
  {
    title: t.value.items.colTags,
    key: 'tags',
    width: tableWidth.value >= 1360 ? 290 : 210,
    ifShow: () => !asideOpen.value && tableWidth.value >= 1060,
    render: (row) => {
      const tags = row.tags || []
      if (!tags.length) return h('span', { style: 'color: var(--text-muted)' }, '—')

      const maxChars = tableWidth.value >= 1360 ? 34 : 22
      const totalChars = tags.join('').length + tags.length * 3
      const isOverflow = totalChars > maxChars

      const content = h(
          'div',
          { class: ['table-tags-wrap', { 'has-overflow': isOverflow }] },
          tags.map((tag) => h(NTag, { size: 'tiny' }, () => tag))
      )

      if (!isOverflow) return content

      return h(
          NTooltip,
          { placement: 'top' },
          {
            trigger: () => content,
            default: () => tags.join(', ')
          }
      )
    }
  }
])


onMounted(async () => {
  window.addEventListener('resize', onResize)
  reload()
  try {
    const res = await catalogApi.getManufacturers({ l: 50 })
    manufacturers.value = Array.isArray(res?.items) ? res.items : Array.isArray(res) ? res : []
  } catch {
    // Справочник производителей опционален
  }
})

onBeforeUnmount(() => {
  window.removeEventListener('resize', onResize)
  clearTimeout(mfgSearchTimer)
})
</script>
