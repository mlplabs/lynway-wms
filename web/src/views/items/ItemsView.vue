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
      <n-auto-complete
          v-model:value="filters.q"
          size="small"
          clearable
          style="width: 280px"
          :placeholder="t.items.searchPlaceholder"
          :options="searchSuggestOptions"
          @update:value="onSearchInput"
          @select="onSearchSelect"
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
      />
    </template>
  </SplitPageLayout>
</template>
<script setup>
import { ref, computed, h, onMounted, onBeforeUnmount } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { NAutoComplete, NSelect, NButton, NIcon, NTag, NEllipsis, NTooltip } from 'naive-ui'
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
const searchSuggestions = ref([])
let searchSuggestTimer = null

const searchSuggestOptions = computed(() =>
    searchSuggestions.value.map((item) => ({
      // label: item.sku ? `${item.name} (${item.sku})` : item.name,
      label: item.name,
      value: String(item.id),
      itemName: item.name
    }))
)

const onSearchSelect = async (val) => {
  const found = searchSuggestions.value.find((item) => String(item.id) === String(val))
  const cleanName = found ? found.name : String(val)
  await nextTick()
  filters.value.q = cleanName
}

const onSearchInput = (val) => {
  clearTimeout(searchSuggestTimer)
  const q = (val || '').trim()
  if (!q) {
    searchSuggestions.value = []
    if (filters.value.tag) {
      clearTagFilter()
    }
    return
  }
  searchSuggestTimer = setTimeout(async () => {
    try {
      searchSuggestions.value = await catalogApi.suggestItems(q, 10)
    } catch {
      searchSuggestions.value = []
    }
  }, 200)
}


const clearTagFilter = () => {
  filters.value.tag = null
  const nextQuery = { ...route.query }
  delete nextQuery.tag
  router.replace({ query: nextQuery })
}

const onSearchClear = () => {
  filters.value.q = ''
  searchSuggestions.value = []
  if (filters.value.tag) {
    clearTagFilter()
  }
}

const manufacturerOptions = computed(() =>
    manufacturers.value.map((m) => ({ label: m.name, value: m.id }))
)

const columns = computed(() => [
  {
    title: t.value.items.colSku,
    key: 'sku',
    width: 125,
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
    minWidth: 180,
    ellipsis: { tooltip: true }
  },
  {
    title: t.value.items.colBarcode,
    key: 'barcode',
    width: 145,
    ifShow: () => tableWidth.value >= 680,
    render: (row) =>
        h('span', { class: 'mono', style: row.barcode ? '' : 'color: var(--text-muted)' }, row.barcode || '—')
  },
  {
    title: t.value.items.colManufacturer,
    key: 'manufacturer_name',
    width: 160,
    ifShow: () => !asideOpen.value && tableWidth.value >= 860,
    render: (row) => row.manufacturer_name || '—'
  },
  {
    title: t.value.items.colTags,
    key: 'tags',
    width: 210,
    ifShow: () => !asideOpen.value && tableWidth.value >= 1060,
    render: (row) => {
      const tags = row.tags || []
      if (!tags.length) return h('span', { style: 'color: var(--text-muted)' }, '—')

      const totalChars = tags.join('').length + tags.length * 3
      const isOverflow = totalChars > 22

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
    const res = await catalogApi.getManufacturers({ limit: 200 })
    manufacturers.value = Array.isArray(res?.items) ? res.items : Array.isArray(res) ? res : []
  } catch {
    // Справочник производителей опционален
  }
})

onBeforeUnmount(() => {
  window.removeEventListener('resize', onResize)
  clearTimeout(searchSuggestTimer)
})
</script>
