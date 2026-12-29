<template>
  <div class="split-page">
    <!-- Заголовок и кнопки управления зоной / генератором -->
    <div class="split-toolbar">
      <div style="display: flex; align-items: center; gap: 10px; flex-wrap: wrap">
        <h1 style="font-size: 20px; font-weight: 700; margin-right: 4px">{{ t.topology.title }}</h1>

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

    <!-- Генератор ячеек -->
    <CellGeneratorPanel
        v-if="showGenerator && activeZone"
        :warehouse-id="store.warehouse.id"
        :zone-id="activeZone.id"
        :existing-cells-count="activeZone.cells_count || 0"
        @close="showGenerator = false"
        @done="onCellsGenerated"
    />

    <!-- Панель фильтра слева и селекта зоны справа -->
    <div style="display: flex; align-items: center; gap: 10px; flex-wrap: wrap">
      <n-input
          v-model:value="cellSearch"
          size="small"
          clearable
          style="width: 260px"
          :placeholder="t.topology.searchCell"
          @update:value="onSearchInput"
      />

      <n-select
          :value="activeZone?.id ?? null"
          size="small"
          filterable
          style="width: 280px;"
          :placeholder="t.topology.selectZonePlaceholder"
          :options="zoneSelectOptions"
          :render-label="renderZoneOption"
          @update:value="onZoneSelectChange"
      />

      <div v-if="checkedCellIds.length" style="display: flex; gap: 8px; align-items: center">
        <span class="mono" style="font-size: 12px; color: var(--accent-primary); font-weight: 600">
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
        <div class="split-main surface-card" style="padding: 12px 16px; overflow-y: auto">
          <n-spin :show="loadingTree || searchingCells">
            <!-- РЕЖИМ 1: Результаты поиска по зоне -->
            <template v-if="cellSearch.trim()">
              <n-data-table
                  :columns="cellColumns"
                  :data="searchResults"
                  :bordered="false"
                  virtual-scroll
                  :max-height="520"
                  :row-key="(row) => row.id"
                  :checked-row-keys="checkedCellIds"
                  :row-class-name="rowClassName"
                  :row-props="rowProps"
                  @update:checked-row-keys="(keys) => (checkedCellIds = keys)"
              />
            </template>

            <!-- РЕЖИМ 2: Дерево Секция -> Проезд -->
            <template v-else>
              <div v-if="!sections.length" style="padding: 32px; text-align: center; color: var(--text-muted); font-size: 13px">
                В зоне пока нет ячеек
              </div>

              <n-collapse
                  v-else
                  :expanded-names="expandedSections"
                  @update:expanded-names="(names) => (expandedSections = names)"
              >
                <n-collapse-item
                    v-for="sec in sections"
                    :key="`s-${sec.section_id}`"
                    :name="`s-${sec.section_id}`"
                >
                  <template #header>
                    <div style="display: flex; align-items: center; gap: 8px">
                      <span class="mono" style="font-size: 14px; font-weight: 600">
                        {{ t.topology.axisSection }} {{ pad2(sec.section_id) }}
                      </span>
                      <span class="mono" style="font-size: 12px; color: var(--text-muted)">
                        ({{ sec.cells_count }})
                      </span>
                      <!-- n-tag v-if="sec.blocked_count" size="tiny" type="warning">
                        блок: {{ sec.blocked_count }}
                      </n-tag -->
                    </div>
                  </template>

                  <!-- Проезды внутри секции (ленивая асинхронная загрузка по клику) -->
                  <n-collapse
                      :expanded-names="expandedPassages"
                      style="padding-left: 14px"
                      @update:expanded-names="onPassagesExpandChange"
                  >
                    <n-collapse-item
                        v-for="pas in sec.passages"
                        :key="passageKey(sec.section_id, pas.passage_id)"
                        :name="passageKey(sec.section_id, pas.passage_id)"
                    >
                      <template #header>
                        <div style="display: flex; align-items: center; gap: 8px">
                          <span class="mono" style="font-size: 13px; color: var(--accent-primary); font-weight: 600">
                            {{ t.topology.axisPassage }} {{ pad2(pas.passage_id) }}
                          </span>
                          <span class="mono" style="font-size: 12px; color: var(--text-muted)">
                            ({{ pas.cells_count }})
                          </span>
                          <!-- n-tag v-if="pas.blocked_count" size="tiny" type="warning">
                            блок: {{ pas.blocked_count }}
                          </n-tag -->
                        </div>
                      </template>

                      <n-spin :show="Boolean(loadingPassageMap[passageKey(sec.section_id, pas.passage_id)])">
                        <n-data-table
                            :columns="cellColumns"
                            :data="getPassageCells(sec.section_id, pas.passage_id)"
                            :bordered="false"
                            size="small"
                            virtual-scroll
                            :max-height="360"
                            :row-key="(row) => row.id"
                            :checked-row-keys="checkedCellIds"
                            :row-class-name="rowClassName"
                            :row-props="rowProps"
                            @update:checked-row-keys="(keys) => (checkedCellIds = keys)"
                        />
                      </n-spin>
                    </n-collapse-item>
                  </n-collapse>
                </n-collapse-item>
              </n-collapse>
            </template>
          </n-spin>
        </div>

        <CellDetailsAside
            v-if="activeCell"
            :cell="activeCell"
            @close="activeCell = null"
            @updated="onCellUpdated"
        />
      </div>
  </div>
</template>

<script setup>
import { ref, computed, h, watch, onBeforeUnmount } from 'vue'
import {
  NButton, NIcon, NInput, NSelect, NSwitch, NDataTable, NTag, NTooltip,
  NCollapse, NCollapseItem, NSpin, useMessage, useThemeVars
} from 'naive-ui'

import {
  AddOutline,
  SettingsOutline,
  GridOutline,
  PrintOutline,
  TrashOutline,
  ArrowDownCircleOutline,
  ArrowUpCircleOutline,
  ConstructOutline
} from '@vicons/ionicons5'
import { topologyApi } from '@/api/topology'
import { api } from '@/api/client'
import { useAppStore } from '@/stores/app'
import { useI18n } from '@/composables/useI18n'
import CellGeneratorPanel from './CellGeneratorPanel.vue'
import CellDetailsAside from './CellDetailsAside.vue'

const store = useAppStore()
const { t } = useI18n()
const message = useMessage()
const themeVars = useThemeVars()

const UNIQUE_ZONE_TYPES = ['RECEIVING', 'DISPATCH', 'QUARANTINE']
const ALL_ZONE_TYPES = ['STORAGE', 'RECEIVING', 'DISPATCH', 'QUARANTINE']
const getZoneTypeLabel = (type) => t.value.topology.zoneTypes?.[type] || type
const pad2 = (n) => String(n).padStart(2, '0')

const zones = ref([])
const activeZone = ref(null)
const zoneFormOpen = ref(false)
const savingZone = ref(false)
const zoneForm = ref({ id: null, name: '', type: 'STORAGE', allow_carry: true, is_system: false })

// Дерево секций и проездов активной зоны
const loadingTree = ref(false)
const sections = ref([])
const expandedSections = ref([])
const expandedPassages = ref([])

// Кэш и статусы ленивой загрузки ячеек по ключу "s-{secId}-p-{pasId}"
const passageCellsMap = ref({})
const loadingPassageMap = ref({})

// Поиск ячеек внутри зоны
const cellSearch = ref('')
const searchingCells = ref(false)
const searchResults = ref([])
let searchTimer = null

// Выделение и карточка ячейки
const checkedCellIds = ref([])
const activeCell = ref(null)
const showGenerator = ref(false)

const passageKey = (secId, pasId) => `s-${secId}-p-${pasId}`

const getPassageCells = (secId, pasId) =>
    passageCellsMap.value[passageKey(secId, pasId)] || []

const parsePassageKey = (key) => {
  const m = /^s-(\d+)-p-(\d+)$/.exec(key)
  if (!m) return null
  return { sectionId: Number(m[1]), passageId: Number(m[2]) }
}

// Селект зон в тулбаре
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

// Загрузка списка зон склада из стора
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

const loadZoneTree = async (zoneId) => {
  if (!store.warehouse.id || !zoneId) return
  loadingTree.value = true
  try {
    const res = await topologyApi.getTopologyTree(store.warehouse.id, zoneId)
    const zoneNode = Array.isArray(res?.zones)
        ? res.zones.find((z) => z.zone_id === zoneId)
        : null
    sections.value = zoneNode?.sections || []
    if (activeZone.value && zoneNode) {
      activeZone.value = { ...activeZone.value, cells_count: zoneNode.cells_count }
    }
  } catch (err) {
    sections.value = []
    message.error(err.message)
  } finally {
    loadingTree.value = false
  }
}


const fetchPassageCells = async (key, force = false) => {
  if (!force && passageCellsMap.value[key]) return
  const parsed = parsePassageKey(key)
  if (!parsed || !store.warehouse.id || !activeZone.value?.id) return

  loadingPassageMap.value = { ...loadingPassageMap.value, [key]: true }
  try {
    const res = await topologyApi.getTopologyCells({
      warehouse_id: store.warehouse.id,
      zone_id: activeZone.value.id,
      section_id: parsed.sectionId,
      passage_id: parsed.passageId
    })
    passageCellsMap.value = {
      ...passageCellsMap.value,
      [key]: Array.isArray(res) ? res : []
    }
  } catch (err) {
    message.error(err.message)
  } finally {
    loadingPassageMap.value = { ...loadingPassageMap.value, [key]: false }
  }
}



const selectZone = async (zone) => {
  activeZone.value = zone
  activeCell.value = null
  checkedCellIds.value = []
  showGenerator.value = false
  cellSearch.value = ''
  searchResults.value = []
  passageCellsMap.value = {}
  expandedSections.value = []
  expandedPassages.value = []
  await loadZoneTree(zone.id)
}


const onPassagesExpandChange = async (names) => {
  expandedPassages.value = names
  for (const key of names) {
    await fetchPassageCells(key)
  }
}

// Асинхронный поиск ячеек по зоне
const onSearchInput = (val) => {
  clearTimeout(searchTimer)
  const q = (val || '').trim()
  if (!q) {
    searchResults.value = []
    searchingCells.value = false
    return
  }

  searchingCells.value = true
  searchTimer = setTimeout(async () => {
    try {
      const res = await topologyApi.getTopologyCells({
        warehouse_id: store.warehouse.id,
        zone_id: activeZone.value?.id,
        q
      })
      searchResults.value = Array.isArray(res) ? res : []
    } catch (err) {
      message.error(err.message)
    } finally {
      searchingCells.value = false
    }
  }, 250)
}


watch(() => store.warehouse.id, loadZones, { immediate: true })

// Управление зоной
const openZoneForm = (z) => {
  zoneForm.value = z
      ? { ...z }
      : { id: null, name: '', type: 'STORAGE', allow_carry: true, is_system: false }
  zoneFormOpen.value = true
}

const saveZone = async () => {
  if (!zoneForm.value.name.trim()) return
  savingZone.value = true
  try {
    if (zoneForm.value.id) {
      const updated = await topologyApi.updateZone(zoneForm.value.id, {
        name: zoneForm.value.name.trim(),
        allow_carry: zoneForm.value.allow_carry
      })
      await loadZones()
      if (updated) activeZone.value = { ...activeZone.value, ...updated }
    } else {
      const created = await topologyApi.createZone({
        warehouse_id: store.warehouse.id,
        name: zoneForm.value.name.trim(),
        type: zoneForm.value.type,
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

const cellColumns = computed(() => [
  { type: 'selection', width: 40 },
  {
    title: t.value.topology.colCode,
    key: 'name',
    minWidth: 140,
    ellipsis: { tooltip: true },
    render: (row) => h('span', { class: 'mono', style: 'color: var(--accent-primary); font-weight: 600' }, row.name)
  },
  {
    title: t.value.topology.colCoords,
    key: 'coords',
    width: 145,
    ifShow: () => !activeCell.value,
    render: (row) =>
        h('span', { class: 'mono', style: 'font-size: 12px; color: var(--text-secondary)' },
            `${row.section_id}-${row.passage_id}-${row.rack_id}-${row.floor}-${row.number}`)
  },
  {
    title: t.value.topology.colFlags,
    key: 'flags',
    width: 118,
    align: 'right',
    titleColSpan: 1,
    ellipsis: true,
    render: (row) => {
      const items = []
      if (row.not_allowed_in) {
        items.push({
          label: t.value.topology.flagNoIn,
          icon: ArrowDownCircleOutline,
          color: themeVars.value.errorColor
        })
      }
      if (row.not_allowed_out) {
        items.push({
          label: t.value.topology.flagNoOut,
          icon: ArrowUpCircleOutline,
          color: themeVars.value.errorColor
        })
      }
      if (row.is_service) {
        items.push({
          label: t.value.topology.flagService,
          icon: ConstructOutline,
          color: themeVars.value.warningColor
        })
      }

      if (!items.length) {
        return h('span', { class: 'cell-flags-content', style: 'color: var(--text-muted)' }, '—')
      }

      const iconsRow = h(
          'div',
          { class: 'cell-flags-content', style: 'display: inline-flex; align-items: center; justify-content: flex-end; gap: 6px' },
          items.map((it) =>
              h(NIcon, { size: 16, color: it.color, style: `display: flex` }, { default: () => h(it.icon) })
          )
      )

      return h(
          NTooltip,
          { placement: 'top' },
          {
            trigger: () => iconsRow,
            default: () => items.map((it) => it.label).join(' • ')
          }
      )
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
  passageCellsMap.value = {}
  if (activeZone.value) {
    await loadZoneTree(activeZone.value.id)
    for (const key of expandedPassages.value) {
      await fetchPassageCells(key, true)
    }
  }
}

const onCellUpdated = (updated) => {
  const key = passageKey(updated.section_id, updated.passage_id)
  if (passageCellsMap.value[key]) {
    passageCellsMap.value[key] = passageCellsMap.value[key].map((c) =>
        c.id === updated.id ? { ...c, ...updated } : c
    )
  }
  searchResults.value = searchResults.value.map((c) =>
      c.id === updated.id ? { ...c, ...updated } : c
  )
  activeCell.value = { ...activeCell.value, ...updated }
}

const deleteSelected = async () => {
  try {
    await topologyApi.batchDeleteCells(checkedCellIds.value)
    checkedCellIds.value = []
    passageCellsMap.value = {}
    if (activeZone.value) {
      await loadZoneTree(activeZone.value.id)
      for (const key of expandedPassages.value) {
        await fetchPassageCells(key, true)
      }
    }
  } catch (err) {
    message.error(err.message)
  }
}

const printSelected = async () => {
  const printerId = Number(store.workstation.thermalPrinterId)
  if (!printerId) {
    message.warning(t.value.items.noPrinter)
    return
  }
  try {
    await api.post('/print/jobs', {
      printer_id: printerId,
      entity_type: 'cell',
      entity_ids: checkedCellIds.value
    }, { skipAuthRedirect: true })
    message.success(t.value.items.printQueued)
  } catch (err) {
    message.error(err.message)
  }
}

onBeforeUnmount(() => clearTimeout(searchTimer))
</script>
