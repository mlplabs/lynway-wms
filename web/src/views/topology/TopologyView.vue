<template>
  <div class="split-page">
    <!-- Заголовок и панель зон склада -->
    <div class="split-toolbar">
      <div style="display: flex; align-items: center; gap: 10px; flex-wrap: wrap">
        <h1 style="font-size: 20px; font-weight: 700; margin-right: 4px">{{ t.topology.title }}</h1>

        <n-select
            :value="activeZone?.id ?? null"
            size="small"
            filterable
            style="width: 280px"
            :placeholder="t.topology.selectZonePlaceholder"
            :options="zoneSelectOptions"
            :render-label="renderZoneOption"
            @update:value="onZoneSelectChange"
        />

        <n-button size="small" secondary @click="openZoneForm(null)">
          <template #icon><n-icon><AddOutline /></n-icon></template>
          {{ t.topology.addZone }}
        </n-button>
      </div>

      <div v-if="activeZone" style="display: flex; gap: 8px; align-items: center">
        <n-button size="small" secondary @click="openZoneForm(activeZone)">
          <template #icon><n-icon><SettingsOutline /></n-icon></template>
          {{ t.topology.editZone }}
        </n-button>

        <n-button size="small" type="primary" @click="showGenerator = !showGenerator">
          <template #icon><n-icon><GridOutline /></n-icon></template>
          {{ t.topology.generatorTitle }}
        </n-button>
      </div>
    </div>

    <!-- Встроенная форма создания / редактирования зоны -->
    <div v-if="zoneFormOpen" class="surface-card" style="padding: 14px 18px">
      <div style="display: flex; flex-wrap: wrap; gap: 12px; align-items: flex-end">
        <div style="min-width: 220px; flex: 1">
          <div style="font-size: 11px; color: var(--text-secondary); margin-bottom: 4px">{{ t.topology.zoneName }}</div>
          <n-input v-model:value="zoneForm.name" size="small" />
        </div>

        <div style="width: 190px">
          <div style="font-size: 11px; color: var(--text-secondary); margin-bottom: 4px">{{ t.topology.zoneType }}</div>
          <n-select
              v-model:value="zoneForm.type"
              size="small"
              :disabled="Boolean(zoneForm.id)"
              :options="zoneTypeOptions"
          />
        </div>

        <div style="display: flex; align-items: center; gap: 16px; height: 28px">
          <label style="display: inline-flex; align-items: center; gap: 6px; font-size: 13px; cursor: pointer">
            <n-switch v-model:value="zoneForm.allow_carry" size="small" />
            <span>{{ t.topology.allowCarry }}</span>
          </label>
        </div>

        <div style="display: flex; gap: 6px; margin-left: auto">
          <n-button
              v-if="zoneForm.id && !zoneForm.is_system"
              size="small"
              type="error"
              secondary
              @click="deleteZone"
          >
            {{ t.topology.deleteZone }}
          </n-button>
          <n-button size="small" @click="zoneFormOpen = false">{{ t.common.cancel }}</n-button>
          <n-button size="small" type="primary" :loading="savingZone" @click="saveZone">{{ t.common.save }}</n-button>
        </div>
      </div>
    </div>

    <!-- Генератор ячеек (доступен для любой зоны) -->
    <CellGeneratorPanel
        v-if="showGenerator && activeZone"
        :warehouse-id="store.warehouse.id"
        :zone-id="activeZone.id"
        @close="showGenerator = false"
        @done="onCellsGenerated"
        :existing-cells-count="cells.length"
    />

    <!-- Рабочая область ячеек выбранной зоны -->
    <template v-if="activeZone">
      <div style="display: flex; justify-content: space-between; align-items: center; gap: 10px; flex-wrap: wrap">
        <n-input
            v-model:value="cellSearch"
            size="small"
            clearable
            style="width: 260px"
            :placeholder="t.topology.searchCell"
        />

        <div v-if="checkedCellIds.length" style="display: flex; gap: 8px; align-items: center">
          <span class="mono" style="font-size: 12px; color: var(--accent-primary)">
            {{ checkedCellIds.length }}
          </span>
          <n-button size="small" secondary @click="printSelected">
            <template #icon><n-icon><PrintOutline /></n-icon></template>
            {{ t.topology.printSelected }}
          </n-button>
          <n-button size="small" type="error" secondary @click="deleteSelected">
            <template #icon><n-icon><TrashOutline /></n-icon></template>
            {{ t.topology.deleteSelected }}
          </n-button>
        </div>
      </div>

      <div class="split-body">
        <div class="split-main surface-card" style="padding: 0">
          <n-data-table
              v-model:checked-row-keys="checkedCellIds"
              :row-key="(r) => r.id"
              :columns="columns"
              :data="filteredCells"
              :loading="loadingCells"
              :bordered="false"
              flex-height
              style="height: 100%"
              :row-class-name="rowClassName"
              :row-props="rowProps"
          />
        </div>

        <CellDetailsAside
            v-if="activeCell"
            :cell="activeCell"
            @close="activeCell = null"
            @updated="onCellUpdated"
        />
      </div>
    </template>
  </div>
</template>


<script setup>
import { ref, computed, h, watch } from 'vue'
import { NButton, NIcon, NInput, NSelect, NSwitch, NDataTable, NTag, useMessage } from 'naive-ui'
import { AddOutline, SettingsOutline, GridOutline, PrintOutline, TrashOutline } from '@vicons/ionicons5'
import { topologyApi } from '@/api/topology'
import { api } from '@/api/client'
import { useAppStore } from '@/stores/app'
import { useTableKeyboard } from '@/composables/useTableKeyboard'
import { useI18n } from '@/composables/useI18n'
import CellGeneratorPanel from './CellGeneratorPanel.vue'
import CellDetailsAside from './CellDetailsAside.vue'

const store = useAppStore()
const { t } = useI18n()
const message = useMessage()

const UNIQUE_ZONE_TYPES = ['RECEIVING', 'DISPATCH', 'QUARANTINE']
const ALL_ZONE_TYPES = ['STORAGE', 'RECEIVING', 'DISPATCH', 'QUARANTINE']

const getZoneTypeLabel = (type) => t.value.topology.zoneTypes?.[type] || type

const zones = ref([])
const activeZone = ref(null)
const zoneFormOpen = ref(false)
const savingZone = ref(false)
const zoneForm = ref({ id: null, name: '', type: 'STORAGE', has_cells: true, allow_carry: true, is_system: false })

const cells = ref([])
const loadingCells = ref(false)
const cellSearch = ref('')
const checkedCellIds = ref([])
const activeCell = ref(null)
const showGenerator = ref(false)

const activeCellId = computed(() => activeCell.value?.id ?? null)

// Опции селекта зон в шапке
const zoneSelectOptions = computed(() =>
    zones.value.map((z) => ({
      label: z.name,
      value: z.id,
      type: z.type
    }))
)

const renderZoneOption = (option) =>
    h(
        'div',
        { style: 'display: flex; align-items: center; justify-content: space-between; gap: 8px; width: 100%' },
        [
          h('span', { style: 'overflow: hidden; text-overflow: ellipsis; white-space: nowrap' }, option.label),
          h('span', { class: 'type-pill', style: 'font-size: 10px' }, getZoneTypeLabel(option.type))
        ]
    )

const onZoneSelectChange = async (zoneId) => {
  const found = zones.value.find((z) => z.id === zoneId)
  if (found) await selectZone(found)
}

// Опции типов зон с блокировкой уже существующих уникальных типов
const zoneTypeOptions = computed(() =>
    ALL_ZONE_TYPES.map((type) => {
      const alreadyExists =
          UNIQUE_ZONE_TYPES.includes(type) &&
          zones.value.some((z) => z.type === type && z.id !== zoneForm.value.id)
      return {
        label: getZoneTypeLabel(type),
        value: type,
        disabled: type === 'QUARANTINE' || alreadyExists
      }
    })
)

const loadZones = async () => {
  if (!store.warehouse.id) return
  try {
    const res = await topologyApi.getZones(store.warehouse.id)
    zones.value = Array.isArray(res) ? res : []
    if (zones.value.length && (!activeZone.value || !zones.value.some((z) => z.id === activeZone.value.id))) {
      await selectZone(zones.value[0])
    }
  } catch (err) {
    message.error(err.message)
  }
}

const selectZone = async (zone) => {
  activeZone.value = zone
  activeCell.value = null
  checkedCellIds.value = []
  showGenerator.value = false
  await loadCells(zone.id)
}

const loadCells = async (zoneId) => {
  loadingCells.value = true
  try {
    const res = await topologyApi.getCells(zoneId)
    cells.value = Array.isArray(res) ? res : []
  } catch (err) {
    message.error(err.message)
  } finally {
    loadingCells.value = false
  }
}

watch(() => store.warehouse.id, loadZones, { immediate: true })

// Управление зоной
const openZoneForm = (z) => {
  if (z) {
    zoneForm.value = { ...z }
  } else {
    zoneForm.value = { id: null, name: '', type: 'STORAGE', has_cells: true, allow_carry: true, is_system: false }
  }
  zoneFormOpen.value = true
}

const saveZone = async () => {
  if (!zoneForm.value.name.trim()) return
  savingZone.value = true
  try {
    if (zoneForm.value.id) {
      const updated = await topologyApi.updateZone(zoneForm.value.id, {
        name: zoneForm.value.name.trim(),
        has_cells: zoneForm.value.has_cells,
        allow_carry: zoneForm.value.allow_carry
      })
      await loadZones()
      if (updated) activeZone.value = updated
    } else {
      const created = await topologyApi.createZone({
        warehouse_id: store.warehouse.id,
        name: zoneForm.value.name.trim(),
        type: zoneForm.value.type,
        has_cells: zoneForm.value.has_cells,
        allow_carry: zoneForm.value.allow_carry,
        is_system: zoneForm.value.type === 'QUARANTINE'
      })
      await loadZones()
      if (created) await selectZone(created)
    }
    zoneFormOpen.value = false
  } catch (err) {
    message.error(err.message)
  } finally {
    savingZone.value = false
  }
}

const deleteZone = async () => {
  if (!zoneForm.value.id) return
  try {
    await topologyApi.deleteZone(zoneForm.value.id)
    zoneFormOpen.value = false
    activeZone.value = null
    await loadZones()
  } catch (err) {
    message.error(err.message)
  }
}

// Таблица ячеек
const filteredCells = computed(() => {
  const q = cellSearch.value.trim().toLowerCase()
  return q ? cells.value.filter((c) => c.name.toLowerCase().includes(q)) : cells.value
})

const columns = computed(() => [
  { type: 'selection' },
  {
    title: t.value.topology.colCode,
    key: 'name',
    render: (row) => h('span', { class: 'mono', style: 'color: var(--accent-primary); font-weight: 600' }, row.name)
  },
  {
    title: t.value.topology.colCoords,
    key: 'coords',
    width: 170,
    ifShow: () => !activeCell.value,
    render: (row) =>
        h('span', { class: 'mono', style: 'font-size: 12px; color: var(--text-secondary)' },
            `${row.section_id}-${row.passage_id}-${row.rack_id}-${row.floor}-${row.number}`)
  },
  {
    title: t.value.topology.colFlags,
    key: 'flags',
    width: 240,
    render: (row) => {
      const tags = []
      if (row.not_allowed_in) tags.push(h(NTag, { size: 'tiny', type: 'warning' }, () => t.value.topology.flagNoIn))
      if (row.not_allowed_out) tags.push(h(NTag, { size: 'tiny', type: 'warning' }, () => t.value.topology.flagNoOut))
      if (row.is_service) tags.push(h(NTag, { size: 'tiny' }, () => t.value.topology.flagService))
      return h('div', { style: 'display: flex; gap: 4px; flex-wrap: wrap' }, tags)
    }
  }
])

const rowClassName = (row) => (activeCell.value?.id === row.id ? 'row-selected' : '')
const rowProps = (row) => ({
  style: 'cursor: pointer',
  onClick: () => { activeCell.value = row }
})

const onCellsGenerated = async () => {
  showGenerator.value = false
  if (activeZone.value) {
    await loadCells(activeZone.value.id)
    await loadZones()
  }
}

const onCellUpdated = (updated) => {
  const idx = cells.value.findIndex((c) => c.id === updated.id)
  if (idx !== -1) cells.value[idx] = { ...cells.value[idx], ...updated }
  activeCell.value = { ...activeCell.value, ...updated }
}

const deleteSelected = async () => {
  try {
    await topologyApi.batchDeleteCells(checkedCellIds.value)
    checkedCellIds.value = []
    if (activeZone.value) await loadCells(activeZone.value.id)
  } catch (err) {
    message.error(err.message)
  }
}

const printSelected = async () => {
  const printerId = store.workstation.thermalPrinterId
  if (!printerId) {
    message.warning(t.value.items.noPrinter)
    return
  }
  try {
    await api.post('/print/jobs', {
      printer_id: printerId,
      entity_type: 'cell',
      entity_ids: checkedCellIds.value
    })
    message.success(t.value.items.printQueued)
  } catch (err) {
    message.error(err.message)
  }
}

useTableKeyboard({
  items: filteredCells,
  activeId: activeCellId,
  onSelect: (row) => { activeCell.value = row },
  onClose: () => { activeCell.value = null }
})
</script>
