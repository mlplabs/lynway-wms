<template>
  <div class="surface-card" style="padding: 16px 18px">
    <div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 14px">
      <span style="font-size: 15px; font-weight: 600">{{ t.topology.batchPanelTitle }}</span>
      <n-button quaternary circle size="small" @click="$emit('close')">
        <template #icon><n-icon><CloseOutline /></n-icon></template>
      </n-button>
    </div>

    <!-- 3 колонки: 5 осей | Неактивные габариты | Статистика -->
    <div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(280px, 1fr)); gap: 20px; margin-bottom: 16px">
      <!-- 1. Карточка 5 осей координат -->
      <div style="min-width: 0;padding: 12px 14px; border-radius: 6px; border: 1px solid var(--border-subtle); background: var(--bg-app); display: flex; flex-direction: column; justify-content: space-between">
        <div>
          <div class="axes-grid" style="font-size: 11px; color: var(--text-muted); margin-bottom: 8px">
            <span>Ось</span>
            <span>{{ t.topology.from }}</span>
            <span>{{ t.topology.to }}</span>
            <span>{{ t.topology.parity }}</span>
          </div>

          <div v-for="axis in axisDefs" :key="axis.key" class="axes-grid" style="margin-bottom: 8px">
            <span style="font-size: 13px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis">
              {{ axis.label }}
            </span>
            <n-input-number v-model:value="axes[axis.key].from" :min="0" :max="9999" size="small" :show-button="false" />
            <n-input-number v-model:value="axes[axis.key].to" :min="0" :max="9999" size="small" :show-button="false" />
            <n-select v-model:value="axes[axis.key].parity" :options="parityOptions" size="small" />
          </div>
        </div>
      </div>

      <!-- 2. Габариты и веса (неактивные, пока dimensions_enabled = false) -->
      <div
          style="min-width: 0;padding: 12px 14px; border-radius: 6px; border: 1px solid var(--border-subtle); background: var(--bg-app)"
          :style="!dimensionsEnabled ? 'opacity: 0.6' : ''"
      >
        <div style="font-size: 12px; font-weight: 600; margin-bottom: 8px">{{ t.topology.dimensionsTitle }}</div>

        <div style="display: grid; grid-template-columns: 1fr 1fr 1fr; gap: 8px; margin-bottom: 8px">
          <div>
            <div style="font-size: 11px; color: var(--text-muted); margin-bottom: 2px">{{ t.topology.dimLength }}</div>
            <n-input-number v-model:value="dims.sz_length" :disabled="!dimensionsEnabled" :min="0" size="small" :show-button="false" />
          </div>
          <div>
            <div style="font-size: 11px; color: var(--text-muted); margin-bottom: 2px">{{ t.topology.dimWidth }}</div>
            <n-input-number v-model:value="dims.sz_width" :disabled="!dimensionsEnabled" :min="0" size="small" :show-button="false" />
          </div>
          <div>
            <div style="font-size: 11px; color: var(--text-muted); margin-bottom: 2px">{{ t.topology.dimHeight }}</div>
            <n-input-number v-model:value="dims.sz_height" :disabled="!dimensionsEnabled" :min="0" size="small" :show-button="false" />
          </div>
        </div>

        <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 8px; margin-bottom: 10px">
          <div>
            <div style="font-size: 11px; color: var(--text-muted); margin-bottom: 2px">{{ t.topology.dimVolume }}</div>
            <n-input-number v-model:value="dims.sz_volume" :disabled="!dimensionsEnabled" :min="0" :precision="3" size="small" :show-button="false" />
          </div>
          <div>
            <div style="font-size: 11px; color: var(--text-muted); margin-bottom: 2px">{{ t.topology.dimWeight }}</div>
            <n-input-number v-model:value="dims.sz_weight" :disabled="!dimensionsEnabled" :min="0" :precision="3" size="small" :show-button="false" />
          </div>
        </div>

        <div style="display: flex; flex-direction: column; gap: 6px">
          <label style="display: inline-flex; align-items: center; gap: 6px; font-size: 12px">
            <n-switch v-model:value="dims.is_size_free" :disabled="!dimensionsEnabled" size="small" />
            <span>{{ t.topology.isSizeFree }}</span>
          </label>
          <label style="display: inline-flex; align-items: center; gap: 6px; font-size: 12px">
            <n-switch v-model:value="dims.is_weight_free" :disabled="!dimensionsEnabled" size="small" />
            <span>{{ t.topology.isWeightFree }}</span>
          </label>
        </div>

        <div v-if="!dimensionsEnabled" style="font-size: 11px; color: var(--text-muted); margin-top: 8px">
          {{ t.topology.dimensionsDisabled }}
        </div>
      </div>

      <!-- 3. Сводная статистика -->
      <div style="min-width: 0;padding: 12px 14px; border-radius: 6px; border: 1px solid var(--border-subtle); background: var(--bg-app); display: flex; flex-direction: column; justify-content: space-between">
        <div>
          <div style="font-size: 12px; font-weight: 600; margin-bottom: 10px">{{ t.topology.statsTitle }}</div>

          <div style="display: flex; flex-direction: column; gap: 8px">
            <div style="display: flex; justify-content: space-between; align-items: center">
              <span style="font-size: 13px; color: var(--text-secondary)">{{ t.topology.statsCellsCount }}</span>
              <span class="mono" style="font-size: 16px; font-weight: 700; color: var(--accent-primary)">
                {{ totalCount }}
              </span>
            </div>

            <div style="display: flex; justify-content: space-between; align-items: center">
              <span style="font-size: 13px; color: var(--text-secondary)">{{ t.topology.statsTotalVolume }}</span>
              <span class="mono" style="font-size: 13px; font-weight: 600">
                {{ totalVolume.toFixed(3) }} м³
              </span>
            </div>

            <div style="display: flex; justify-content: space-between; align-items: center">
              <span style="font-size: 13px; color: var(--text-secondary)">{{ t.topology.statsTotalWeight }}</span>
              <span class="mono" style="font-size: 13px; font-weight: 600">
                {{ totalWeight.toFixed(2) }} кг
              </span>
            </div>
          </div>
        </div>

        <div style="border-top: 1px solid var(--border-subtle); padding-top: 8px; margin-top: 12px; display: flex; justify-content: space-between; font-size: 12px">
          <span style="color: var(--text-muted)">{{ t.topology.statsZoneTotal }}</span>
          <span class="mono" style="color: var(--text-secondary)">{{ existingCellsCount }}</span>
        </div>
      </div>
    </div>

    <!-- Нижняя панель: селект режима слева + 3 кнопки действий справа -->
    <div style="display: flex; justify-content: space-between; align-items: center; gap: 12px; flex-wrap: wrap; border-top: 1px solid var(--border-subtle); padding-top: 12px">
      <div style="display: flex; align-items: center; gap: 8px">
        <span style="font-size: 12px; color: var(--text-secondary)">{{ t.topology.mode }}:</span>
        <n-select
            v-model:value="mode"
            size="small"
            style="width: 210px"
            :options="modeOptions"
        />
      </div>

      <div style="display: flex; align-items: center; gap: 8px; flex-wrap: wrap">
        <n-button
            size="small"
            type="error"
            secondary
            :disabled="totalCount === 0"
            :loading="busyAction === 'delete'"
            @click="runBatchAction('delete')"
        >
          <template #icon><n-icon><TrashOutline /></n-icon></template>
          {{ t.topology.actionDelete }}
        </n-button>

        <n-button
            size="small"
            secondary
            :disabled="totalCount === 0"
            :loading="busyAction === 'print'"
            @click="runBatchAction('print')"
        >
          <template #icon><n-icon><PrintOutline /></n-icon></template>
          {{ t.topology.actionPrint }}
        </n-button>

        <n-button
            size="small"
            type="primary"
            :disabled="totalCount === 0"
            :loading="busyAction === 'generate'"
            @click="runBatchAction('generate')"
        >
          <template #icon><n-icon><GridOutline /></n-icon></template>
          {{ t.topology.actionGenerate }} ({{ totalCount }})
        </n-button>
      </div>
    </div>
  </div>
</template>


<script setup>
import { ref, computed } from 'vue'
import { NButton, NIcon, NInputNumber, NSelect, NSwitch, useMessage } from 'naive-ui'
import { CloseOutline, GridOutline, PrintOutline, TrashOutline } from '@vicons/ionicons5'
import { topologyApi } from '@/api/topology'
import { useAppStore } from '@/stores/app'
import { useI18n } from '@/composables/useI18n'

const props = defineProps({
  warehouseId: Number,
  zoneId: Number,
  existingCellsCount: { type: Number, default: 0 }
})
const emit = defineEmits(['close', 'done'])

const store = useAppStore()
const { t } = useI18n()
const message = useMessage()

const dimensionsEnabled = computed(() => Boolean(store.systemInfo.dimensions_enabled))
const mode = ref('create_only')
const busyAction = ref(null)

const axes = ref({
  section: { from: 1, to: 1, parity: 'all' },
  passage: { from: 1, to: 1, parity: 'all' },
  rack: { from: 1, to: 4, parity: 'all' },
  floor: { from: 1, to: 4, parity: 'all' },
  number: { from: 1, to: 3, parity: 'all' }
})

const dims = ref({
  sz_length: 0,
  sz_width: 0,
  sz_height: 0,
  sz_volume: 0,
  sz_weight: 0,
  is_size_free: false,
  is_weight_free: false
})

const axisDefs = computed(() => [
  { key: 'section', label: t.value.topology.axisSection },
  { key: 'passage', label: t.value.topology.axisPassage },
  { key: 'rack', label: t.value.topology.axisRack },
  { key: 'floor', label: t.value.topology.axisFloor },
  { key: 'number', label: t.value.topology.axisNumber }
])

const parityOptions = computed(() => [
  { label: t.value.topology.parityAll, value: 'all' },
  { label: t.value.topology.parityEven, value: 'even' },
  { label: t.value.topology.parityOdd, value: 'odd' }
])

const modeOptions = computed(() => [
  { label: t.value.topology.modeCreate, value: 'create_only' },
  { label: t.value.topology.modeUpsert, value: 'upsert' },
  { label: t.value.topology.modeUpdate, value: 'update_only' }
])

const expandAxis = ({ from, to, parity }) => {
  if (from == null || to == null || to < from) return 0
  let count = 0
  for (let v = from; v <= to; v++) {
    if (parity === 'even' && v % 2 !== 0) continue
    if (parity === 'odd' && v % 2 === 0) continue
    count++
  }
  return count
}

const totalCount = computed(() =>
    Object.values(axes.value).reduce((acc, axis) => acc * expandAxis(axis), 1)
)

const totalVolume = computed(() => {
  // Если введён явный объём ячейки — берём его, иначе считаем по Д×Ш×В из мм в м³
  const unitVol =
      dims.value.sz_volume > 0
          ? dims.value.sz_volume
          : (dims.value.sz_length * dims.value.sz_width * dims.value.sz_height) / 1_000_000_000
  return unitVol * totalCount.value
})

const totalWeight = computed(() => (dims.value.sz_weight || 0) * totalCount.value)

const runBatchAction = async (action) => {
  if (action === 'print' && !store.workstation.thermalPrinterId) {
    message.warning(t.value.items.noPrinter)
    return
  }

  busyAction.value = action
  try {
    const payload = {
      whs_id: props.warehouseId,
      zone_id: props.zoneId,
      axes: axes.value,
      ...(action === 'generate' ? { mode: mode.value } : {}),
      ...(action === 'print' ? { printer_id: store.workstation.thermalPrinterId } : {}),
      ...(action === 'generate' && dimensionsEnabled.value ? dims.value : {})
    }

    if (action === 'generate') {
      await topologyApi.generateCells(payload)
      emit('done')
    } else if (action === 'print') {
      await topologyApi.batchPrintByAxes(payload)
      message.success(t.value.items.printQueued)
    } else if (action === 'delete') {
      await topologyApi.batchDeleteByAxes(payload)
      emit('done')
    }
  } catch (err) {
    message.error(err.message)
  } finally {
    busyAction.value = null
  }
}
</script>
