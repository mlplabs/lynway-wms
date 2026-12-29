<template>
  <div style="display: flex; flex-direction: column; gap: 12px">
    <div style="display: flex; align-items: center; justify-content: space-between; gap: 8px">
      <n-button size="tiny" quaternary @click="$emit('cancel')">
        <template #icon><n-icon><ArrowBackOutline /></n-icon></template>
        {{ t.common.back || 'Назад' }}
      </n-button>
      <span class="type-pill mono">{{ target.entityType === 'item' ? 'ITEM' : 'CNT' }}</span>
    </div>

    <div style="padding: 10px 12px; border-radius: 6px; border: 1px solid var(--border-subtle); background: var(--bg-app)">
      <div style="font-size: 11px; color: var(--text-muted); margin-bottom: 2px">Источник</div>
      <div style="font-size: 13px; font-weight: 600; white-space: nowrap; overflow: hidden; text-overflow: ellipsis">
        {{ target.title }}
      </div>
      <div v-if="target.subtitle" class="mono" style="font-size: 11px; color: var(--text-secondary); margin-top: 2px">
        {{ target.subtitle }}
      </div>
    </div>

    <n-form label-placement="top" size="small" @submit.prevent="submitMove">

      <n-form-item label="Количество">
      <n-input-number
          v-model:value="form.quantity"
          :min="1"
          :max="target.maxQty || 1"
          style="width: 100%"
      />
      </n-form-item>

      <n-form-item label="Целевая зона">
        <n-select
            v-model:value="form.zone_id"
            filterable
            :loading="loadingZones"
            :options="zoneOptions"
            @update:value="onZoneChange"
        />
      </n-form-item>

      <n-form-item v-if="showCellSelect" label="Целевая ячейка">
        <n-select
            v-model:value="form.cell_id"
            filterable
            clearable
            :loading="loadingCells"
            placeholder="Выберите ячейку..."
            :options="cellOptions"
        />
      </n-form-item>

      <n-form-item v-if="showContainerSelect" label="Целевой контейнер (опционально)">
        <n-select
            v-model:value="form.container_id"
            filterable
            clearable
            remote
            :loading="loadingContainers"
            placeholder="Поиск по коду контейнера..."
            :options="containerOptions"
            @search="onContainerSearch"
        />
      </n-form-item>

      <div style="display: flex; gap: 8px; justify-content: flex-end; margin-top: 8px">
        <n-button size="small" @click="$emit('cancel')">{{ t.common.cancel }}</n-button>
        <n-button
            size="small"
            type="primary"
            :loading="submitting"
            :disabled="!canSubmit"
            @click="submitMove"
        >
          Переместить
        </n-button>
      </div>
    </n-form>
  </div>
</template>



<script setup>
import { ref, computed, watch, onBeforeUnmount } from 'vue'
import { NButton, NIcon, NForm, NFormItem, NInputNumber, NSelect, useMessage } from 'naive-ui'
import { ArrowBackOutline } from '@vicons/ionicons5'
import { topologyApi } from '@/api/topology'
import { api } from '@/api/client'
import { useI18n } from '@/composables/useI18n'

const props = defineProps({
  /**
   * {
   *   entityType: 'item' | 'container',
   *   entityId: number,
   *   title: string,
   *   subtitle?: string,
   *   maxQty?: number,
   *   from: { whs_id, zone_id, cell_id?, container_id? }
   * }
   */
  target: { type: Object, required: true }
})

const emit = defineEmits(['cancel', 'done'])

const { t } = useI18n()
const message = useMessage()

const zones = ref([])
const cells = ref([])
const containers = ref([])

const loadingZones = ref(false)
const loadingCells = ref(false)
const loadingContainers = ref(false)
const submitting = ref(false)

let cntSearchTimer = null

const form = ref({
  quantity: 1,
  zone_id: null,
  cell_id: null,
  container_id: null
})

const selectedZone = computed(() =>
    zones.value.find((z) => z.id === form.value.zone_id) || null
)

const zoneOptions = computed(() =>
    zones.value.map((z) => ({
      label: `${z.name} (${t.value.topology.zoneTypes?.[z.type] || z.type})`,
      value: z.id
    }))
)

const cellOptions = computed(() =>
    cells.value
        .filter((c) => !c.not_allowed_in)
        .map((c) => ({
          label: c.name,
          value: c.id
        }))
)

const containerOptions = computed(() =>
    containers.value
        .filter((c) => !(props.target.entityType === 'container' && c.id === props.target.entityId))
        .map((c) => ({
          label: c.attr?.cell_name ? `${c.name} (${c.attr.cell_name})` : c.name,
          value: c.id
        }))
)

const canSubmit = computed(() => {
  if (!form.value.zone_id) return false
  if (props.target.entityType === 'item' && (!form.value.quantity || form.value.quantity < 1)) return false
  // Если выбрана адресная зона (кроме DISPATCH) и не выбран контейнер — нужна ячейка
  if (selectedZone.value?.has_cells && selectedZone.value?.type !== 'DISPATCH') {
    if (!form.value.cell_id && !form.value.container_id) return false
  }
  return true
})

const loadCellsForZone = async (zoneId) => {
  const z = zones.value.find((item) => item.id === zoneId)
  if (!z?.has_cells || z.type === 'DISPATCH') {
    cells.value = []
    return
  }
  loadingCells.value = true
  try {
    const res = await topologyApi.getCells(zoneId)
    cells.value = Array.isArray(res) ? res : []
  } catch {
    cells.value = []
  } finally {
    loadingCells.value = false
  }
}

const onZoneChange = async (zoneId) => {
  form.value.cell_id = null
  form.value.container_id = null
  await loadCellsForZone(zoneId)
}

const onContainerSearch = (query) => {
  clearTimeout(cntSearchTimer)
  const q = (query || '').trim()
  if (!q) {
    containers.value = []
    return
  }
  cntSearchTimer = setTimeout(async () => {
    loadingContainers.value = true
    try {
      const hits = await api.get('/storage/search', { params: { q, l: 15 } })
      containers.value = Array.isArray(hits) ? hits.filter((h) => h.type === 'container') : []
    } catch {
      containers.value = []
    } finally {
      loadingContainers.value = false
    }
  }, 200)
}

watch(
    () => props.target,
    async (tgt) => {
      if (!tgt?.from) return
      form.value = {
        quantity: tgt.maxQty || 1,
        zone_id: tgt.from.zone_id || null,
        cell_id: null,
        container_id: null
      }

      if (tgt.from.whs_id) {
        loadingZones.value = true
        try {
          const res = await topologyApi.getZones(tgt.from.whs_id)
          zones.value = Array.isArray(res) ? res : []
          if (form.value.zone_id) {
            await loadCellsForZone(form.value.zone_id)
          }
        } finally {
          loadingZones.value = false
        }
      }
    },
    { immediate: true }
)

const submitMove = async () => {
  if (!canSubmit.value) return
  submitting.value = true
  try {
    const idemKey = crypto.randomUUID ? crypto.randomUUID() : `${Date.now()}-${Math.random()}`
    const headers = { 'Idempotency-Key': idemKey }
    const toLoc = {
      whs_id: props.target.from.whs_id,
      zone_id: form.value.zone_id,
      ...(form.value.cell_id ? { cell_id: form.value.cell_id } : {}),
      ...(form.value.container_id ? { container_id: form.value.container_id } : {}),
      ...(props.target.entityType === 'item' && props.target.from.lot_id != null
          ? { lot_id: props.target.from.lot_id }
          : {}),
      ...(props.target.entityType === 'item' && props.target.from.serial_id != null
          ? { serial_id: props.target.from.serial_id }
          : {})
    }

    if (props.target.entityType === 'item') {
      if (selectedZone.value?.type === 'DISPATCH') {
        await api.post('/storage/items/dispatch', {
          item_id: props.target.entityId,
          quantity: form.value.quantity,
          from: props.target.from
        }, { headers })
      } else {
        await api.post('/storage/items/move', {
          item_id: props.target.entityId,
          quantity: form.value.quantity,
          from: props.target.from,
          to: toLoc
        }, { headers })
      }
    } else if (props.target.entityType === 'container') {
      if (form.value.container_id) {
        await api.post('/storage/containers/nest', {
          child_id: props.target.entityId,
          target_parent_id: form.value.container_id
        }, { headers })
      } else if (selectedZone.value?.type === 'DISPATCH') {
        await api.post('/storage/containers/dispatch', {
          container_id: props.target.entityId,
          from: props.target.from
        }, { headers })
      } else {
        await api.post('/storage/containers/move', {
          container_id: props.target.entityId,
          from: props.target.from,
          to: toLoc
        }, { headers })
      }
    }

    message.success(t.value.common.saved || 'Перемещено')
    emit('done')
  } catch (err) {
    message.error(err.message)
  } finally {
    submitting.value = false
  }
}

onBeforeUnmount(() => clearTimeout(cntSearchTimer))
</script>
