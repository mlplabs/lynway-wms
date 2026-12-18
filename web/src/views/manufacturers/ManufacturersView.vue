<template>
  <div class="split-page">
    <div class="split-toolbar">
      <div style="display: flex; align-items: center; gap: 10px; flex-wrap: wrap">
        <h1 style="font-size: 20px; font-weight: 700; margin-right: 8px">{{ t.manufacturers.title }}</h1>

        <n-input
            v-model:value="filters.q"
            size="small"
            clearable
            style="width: 280px"
            :placeholder="t.manufacturers.searchPlaceholder"
        />
      </div>

      <n-button type="primary" size="small" @click="openCreate">
        <template #icon><n-icon><AddOutline /></n-icon></template>
        {{ t.manufacturers.addBtn }}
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

      <ManufacturerDetailsAside
          v-if="asideOpen"
          :manufacturer="activeItem"
          @close="closeAside"
          @saved="onSaved"
      />
    </div>
  </div>
</template>

<script setup>
import { ref, computed, h, onMounted } from 'vue'
import { NInput, NButton, NIcon, NDataTable } from 'naive-ui'
import { AddOutline } from '@vicons/ionicons5'
import { catalogApi } from '@/api/catalog'
import { useInfiniteCursor } from '@/composables/useInfiniteCursor'
import { useTableKeyboard } from '@/composables/useTableKeyboard'
import { useI18n } from '@/composables/useI18n'
import ManufacturerDetailsAside from './ManufacturerDetailsAside.vue'

const { t } = useI18n()

const filters = ref({ q: '' })

const { items, loading, hasMore, loadMore, reload } = useInfiniteCursor(
    catalogApi.getManufacturers,
    filters,
    50
)

const asideOpen = ref(false)
const activeItem = ref(null)
const activeId = computed(() => (asideOpen.value ? activeItem.value?.id ?? null : null))

const onTableScroll = (e) => {
  const el = e.target
  if (!el || !hasMore.value) return
  if (el.scrollHeight - el.scrollTop - el.clientHeight < 120) {
    loadMore()
  }
}

const columns = computed(() => [
  {
    title: t.value.manufacturers.colId,
    key: 'id',
    width: 90,
    render: (row) => h('span', { class: 'mono', style: 'color: var(--text-muted)' }, row.id)
  },
  {
    title: t.value.manufacturers.colName,
    key: 'name',
    ellipsis: { tooltip: true }
  }
])

const rowClassName = (row) => (asideOpen.value && activeItem.value?.id === row.id ? 'row-selected' : '')

const rowProps = (row) => ({
  style: 'cursor: pointer',
  onClick: () => {
    activeItem.value = row
    asideOpen.value = true
  }
})

const openCreate = () => {
  activeItem.value = null
  asideOpen.value = true
}

const closeAside = () => {
  asideOpen.value = false
  activeItem.value = null
}

const onSaved = (saved) => {
  if (saved) activeItem.value = saved
  reload()
}

useTableKeyboard({
  items,
  activeId,
  hasMore,
  loadMore,
  onSelect: (row) => {
    activeItem.value = row
    asideOpen.value = true
  },
  onClose: closeAside
})

onMounted(reload)
</script>
