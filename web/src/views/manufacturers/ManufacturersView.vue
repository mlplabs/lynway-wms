<template>
  <SplitPageLayout
      :title="t.manufacturers.title"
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
          :placeholder="t.manufacturers.searchPlaceholder"
          @clear="filters.q = ''"
      />
    </template>

    <template #actions>
      <n-button type="primary" size="small" @click="openCreate">
        <template #icon><n-icon><AddOutline /></n-icon></template>
        {{ t.manufacturers.addBtn }}
      </n-button>
    </template>

    <template #aside>
      <ManufacturerDetailsAside
          v-if="asideOpen"
          :manufacturer="activeManufacturer"
          :manufacturer-id="activeId"
          @close="closeAside"
          @saved="onSaved"
          @deleted="onDeleted"
      />
    </template>
  </SplitPageLayout>
</template>

<script setup>
import { ref, computed, h, onMounted } from 'vue'
import { NInput, NButton, NIcon } from 'naive-ui'
import { AddOutline } from '@vicons/ionicons5'
import { catalogApi } from '@/api/catalog'
import { useInfiniteCursor } from '@/composables/useInfiniteCursor'
import { useMasterDetail } from '@/composables/useMasterDetail'
import { useI18n } from '@/composables/useI18n'
import SplitPageLayout from '@/components/common/SplitPageLayout.vue'
import ManufacturerDetailsAside from './ManufacturerDetailsAside.vue'

const { t } = useI18n()

const filters = ref({ q: '' })

const { items, loading, hasMore, loadMore, reload } = useInfiniteCursor(
    catalogApi.getManufacturers,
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
  reload
})

const activeManufacturer = computed(() =>
    activeId.value ? items.value.find((m) => m.id === activeId.value) || null : null
)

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
    minWidth: 180,
    ellipsis: { tooltip: true }
  }
])

onMounted(reload)
</script>
