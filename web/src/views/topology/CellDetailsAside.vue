<template>
  <aside class="split-aside">
    <div class="aside-head">
      <div style="min-width: 0">
        <div style="display: flex; align-items: center; gap: 6px; font-size: 15px; font-weight: 700">
          <span class="mono" style="color: var(--accent-primary); white-space: nowrap; overflow: hidden; text-overflow: ellipsis">
            {{ form.name || cell?.name }}
          </span>
          <span v-if="isDirty" class="dot warning" style="flex-shrink: 0" />
        </div>
        <div class="mono" style="font-size: 11px; color: var(--text-muted)">
          {{ coordsText }}
        </div>
      </div>

      <n-button quaternary circle size="small" @click="$emit('close')">
        <template #icon><n-icon><CloseOutline /></n-icon></template>
      </n-button>
    </div>

    <n-tabs
        v-model:value="activeTab"
        type="line"
        size="small"
        style="flex-shrink: 0; padding: 0 18px; border-bottom: 1px solid var(--border-subtle)"
    >
      <n-tab name="main">{{ t.topology.tabMain }}</n-tab>
      <n-tab name="content">
        {{ t.topology.cellContent }}
        <span v-if="contentCount > 0" class="mono" style="margin-left: 6px; color: var(--accent-primary)">
          ({{ contentCount }})
        </span>
      </n-tab>
    </n-tabs>

    <div class="aside-body">
      <n-spin :show="loading">
        <!-- Вкладка 1: Параметры и ВГХ ячейки -->
        <n-form v-if="activeTab === 'main'" label-placement="top" size="small" @submit.prevent="saveCell">
          <n-form-item :label="t.topology.colCode">
            <n-input v-model:value="form.name" class="mono" :disabled="saving" />
          </n-form-item>

          <div style="display: flex; flex-direction: column; gap: 10px; margin-bottom: 16px">
            <div style="display: flex; justify-content: space-between; align-items: center">
              <span style="font-size: 13px">{{ t.topology.flagNoIn }}</span>
              <n-switch v-model:value="form.not_allowed_in" size="small" :disabled="saving" />
            </div>
            <div style="display: flex; justify-content: space-between; align-items: center">
              <span style="font-size: 13px">{{ t.topology.flagNoOut }}</span>
              <n-switch v-model:value="form.not_allowed_out" size="small" :disabled="saving" />
            </div>
            <div style="display: flex; justify-content: space-between; align-items: center">
              <span style="font-size: 13px">{{ t.topology.flagService }}</span>
              <n-switch v-model:value="form.is_service" size="small" :disabled="saving" />
            </div>
          </div>

          <!-- ВГХ ячейки -->
          <div
              style="padding: 10px 12px; border-radius: 6px; border: 1px solid var(--border-subtle); background: var(--bg-app)"
              :style="!dimensionsEnabled ? 'opacity: 0.6' : ''"
          >
            <div style="font-size: 12px; font-weight: 600; margin-bottom: 8px">{{ t.topology.dimensionsTitle }}</div>

            <div style="display: grid; grid-template-columns: 1fr 1fr 1fr; gap: 8px; margin-bottom: 8px">
              <div>
                <div style="font-size: 11px; color: var(--text-muted); margin-bottom: 2px">{{ t.topology.dimLength }}</div>
                <n-input-number v-model:value="form.sz_length" :disabled="!dimensionsEnabled || saving" :min="0" size="small" :show-button="false" />
              </div>
              <div>
                <div style="font-size: 11px; color: var(--text-muted); margin-bottom: 2px">{{ t.topology.dimWidth }}</div>
                <n-input-number v-model:value="form.sz_width" :disabled="!dimensionsEnabled || saving" :min="0" size="small" :show-button="false" />
              </div>
              <div>
                <div style="font-size: 11px; color: var(--text-muted); margin-bottom: 2px">{{ t.topology.dimHeight }}</div>
                <n-input-number v-model:value="form.sz_height" :disabled="!dimensionsEnabled || saving" :min="0" size="small" :show-button="false" />
              </div>
            </div>

            <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 8px; margin-bottom: 8px">
              <div>
                <div style="font-size: 11px; color: var(--text-muted); margin-bottom: 2px">{{ t.topology.dimVolume }}</div>
                <n-input-number v-model:value="form.sz_volume" :disabled="!dimensionsEnabled || saving" :min="0" :precision="3" size="small" :show-button="false" />
              </div>
              <div>
                <div style="font-size: 11px; color: var(--text-muted); margin-bottom: 2px">{{ t.topology.dimWeight }}</div>
                <n-input-number v-model:value="form.sz_weight" :disabled="!dimensionsEnabled || saving" :min="0" :precision="3" size="small" :show-button="false" />
              </div>
            </div>

            <div style="display: flex; flex-direction: column; gap: 6px">
              <label style="display: inline-flex; align-items: center; gap: 6px; font-size: 12px">
                <n-switch v-model:value="form.is_size_free" :disabled="!dimensionsEnabled || saving" size="small" />
                <span>{{ t.topology.isSizeFree }}</span>
              </label>
              <label style="display: inline-flex; align-items: center; gap: 6px; font-size: 12px">
                <n-switch v-model:value="form.is_weight_free" :disabled="!dimensionsEnabled || saving" size="small" />
                <span>{{ t.topology.isWeightFree }}</span>
              </label>
            </div>

            <div v-if="!dimensionsEnabled" style="font-size: 11px; color: var(--text-muted); margin-top: 8px">
              {{ t.topology.dimensionsDisabled }}
            </div>
          </div>
        </n-form>

        <!-- Вкладка 2: Содержимое ячейки -->
        <!-- Вкладка 2: Содержимое ячейки -->
        <div v-else>
          <StockMoveForm
              v-if="moveTarget"
              :target="moveTarget"
              @cancel="moveTarget = null"
              @done="onMoveDone"
          />

          <template v-else>
            <div
                v-if="!contentCount"
                style="padding: 20px; text-align: center; color: var(--text-muted); font-size: 13px; border: 1px dashed var(--border-subtle); border-radius: 6px; display: flex; flex-direction: column; align-items: center; gap: 10px"
            >
              <span>{{ t.topology.emptyCell }}</span>
              <n-button size="tiny" secondary @click="openDemoMove">
                Открыть демо перемещения
              </n-button>
            </div>

            <div v-else style="display: flex; flex-direction: column; gap: 6px">
              <div
                  v-for="cnt in details?.containers || []"
                  :key="`c-${cnt.id}`"
                  class="surface-card"
                  style="padding: 8px 12px; display: flex; justify-content: space-between; align-items: center; gap: 8px"
              >
                <div style="display: flex; align-items: center; gap: 8px; min-width: 0">
                  <span class="type-pill mono">CNT</span>
                  <span class="mono" style="font-size: 13px">{{ cnt.name }}</span>
                </div>
                <n-button size="tiny" quaternary circle @click="startMoveContainer(cnt)">
                  <template #icon><n-icon size="14"><SwapHorizontalOutline /></n-icon></template>
                </n-button>
              </div>

              <div
                  v-for="it in details?.items || []"
                  :key="`i-${it.item_id}-${it.lot_id ?? 0}-${it.serial_id ?? 0}`"
                  class="surface-card"
                  style="padding: 8px 12px; display: flex; justify-content: space-between; align-items: center; gap: 8px"
              >
                <div style="min-width: 0; flex: 1">
                  <div style="font-size: 13px; font-weight: 500; white-space: nowrap; overflow: hidden; text-overflow: ellipsis">
                    {{ it.name }}
                  </div>
                  <div class="mono" style="font-size: 11px; color: var(--text-muted)">{{ it.sku }}</div>
                  <div
                      v-if="it.lot_name || it.serial_name"
                      class="mono"
                      style="font-size: 11px; color: var(--text-muted); margin-top: 2px"
                  >
                    <span v-if="it.lot_name">{{ t.items.fieldLot }}: {{ it.lot_name }}</span>
                    <span v-if="it.lot_name && it.serial_name"> • </span>
                    <span v-if="it.serial_name">{{ t.items.fieldSerial }}: {{ it.serial_name }}</span>
                  </div>
                </div>
                <span class="mono" style="font-weight: 700; flex-shrink: 0">{{ it.quantity }}</span>
                <n-button size="tiny" quaternary circle @click="startMoveItem(it)">
                  <template #icon><n-icon size="14"><SwapHorizontalOutline /></n-icon></template>
                </n-button>
              </div>
            </div>
          </template>
        </div>

      </n-spin>
    </div>

    <div v-if="activeTab === 'main'" class="aside-foot">
      <n-button size="small" @click="$emit('close')">{{ t.common.cancel }}</n-button>
      <n-button
          size="small"
          type="primary"
          :loading="saving"
          :disabled="!isDirty || !form.name.trim() || saving"
          @click="saveCell"
      >
        {{ t.common.save }}
      </n-button>
    </div>
  </aside>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import { NButton, NIcon, NTabs, NTab, NForm, NFormItem, NInput, NInputNumber, NSpin, NSwitch, useMessage } from 'naive-ui'
import { CloseOutline } from '@vicons/ionicons5'
import { topologyApi } from '@/api/topology'
import { useAppStore } from '@/stores/app'
import { useI18n } from '@/composables/useI18n'
import { SwapHorizontalOutline } from '@vicons/ionicons5'
import StockMoveForm from '@/components/common/StockMoveForm.vue'

const props = defineProps({ cell: Object })
const emit = defineEmits(['close', 'updated'])

const store = useAppStore()
const { t } = useI18n()
const message = useMessage()

const dimensionsEnabled = computed(() => Boolean(store.systemInfo.dimensions_enabled))
const activeTab = ref('main')
const loading = ref(false)
const saving = ref(false)
const details = ref(null)

const contentCount = computed(() =>
    (details.value?.containers?.length || 0) + (details.value?.items?.length || 0)
)

const emptyForm = () => ({
  name: '',
  not_allowed_in: false,
  not_allowed_out: false,
  is_service: false,
  sz_length: 0,
  sz_width: 0,
  sz_height: 0,
  sz_volume: 0,
  sz_weight: 0,
  is_size_free: false,
  is_weight_free: false
})

const form = ref(emptyForm())
const savedSnapshot = ref('')

const buildSnapshot = (f) =>
    JSON.stringify({
      name: (f.name || '').trim(),
      not_allowed_in: Boolean(f.not_allowed_in),
      not_allowed_out: Boolean(f.not_allowed_out),
      is_service: Boolean(f.is_service),
      sz_length: Number(f.sz_length) || 0,
      sz_width: Number(f.sz_width) || 0,
      sz_height: Number(f.sz_height) || 0,
      sz_volume: Number(f.sz_volume) || 0,
      sz_weight: Number(f.sz_weight) || 0,
      is_size_free: Boolean(f.is_size_free),
      is_weight_free: Boolean(f.is_weight_free)
    })

const isDirty = computed(() => buildSnapshot(form.value) !== savedSnapshot.value)

const coordsText = computed(() => {
  const c = props.cell
  if (!c) return ''
  return `${c.section_id}-${c.passage_id}-${c.rack_id}-${c.floor}-${c.number}`
})

const applyCellData = (src) => {
  if (!src) return
  form.value = {
    name: src.name ?? form.value.name,
    not_allowed_in: Boolean(src.not_allowed_in ?? form.value.not_allowed_in),
    not_allowed_out: Boolean(src.not_allowed_out ?? form.value.not_allowed_out),
    is_service: Boolean(src.is_service ?? form.value.is_service),
    sz_length: Number(src.sz_length ?? form.value.sz_length) || 0,
    sz_width: Number(src.sz_width ?? form.value.sz_width) || 0,
    sz_height: Number(src.sz_height ?? form.value.sz_height) || 0,
    sz_volume: Number(src.sz_volume ?? form.value.sz_volume) || 0,
    sz_weight: Number(src.sz_weight ?? form.value.sz_weight) || 0,
    is_size_free: Boolean(src.is_size_free ?? form.value.is_size_free),
    is_weight_free: Boolean(src.is_weight_free ?? form.value.is_weight_free)
  }
  savedSnapshot.value = buildSnapshot(form.value)
}

watch(
    () => props.cell?.id,
    async (id) => {
      if (!id) return
      activeTab.value = 'main'
      form.value = emptyForm()
      applyCellData(props.cell)

      loading.value = true
      try {
        details.value = await topologyApi.getCellDetails(id)
        if (details.value) {
          applyCellData(details.value)
        }
      } catch (err) {
        message.error(err.message)
      } finally {
        loading.value = false
      }
    },
    { immediate: true }
)

const cellName = computed(() => form.value.name || props.cell?.name || '')
const moveTarget = ref(null)

const startMoveContainer = (cnt) => {
  moveTarget.value = {
    entityType: 'container',
    entityId: cnt.id,
    title: cnt.name,
    subtitle: `Ячейка ${cellName.value}`,
    from: {
      whs_id: props.cell.whs_id,
      zone_id: props.cell.zone_id,
      cell_id: props.cell.id
    }
  }
}

const startMoveItem = (it) => {
  moveTarget.value = {
    entityType: 'item',
    entityId: it.item_id,
    title: it.name,
    subtitle: [
      it.sku,
      it.lot_name ? `${t.value.items.fieldLot}: ${it.lot_name}` : null,
      it.serial_name ? `${t.value.items.fieldSerial}: ${it.serial_name}` : null,
      `Ячейка ${cellName.value}`
    ].filter(Boolean).join(' • '),
    maxQty: it.quantity,
    from: {
      whs_id: props.cell.whs_id,
      zone_id: props.cell.zone_id,
      cell_id: props.cell.id,
      ...(it.lot_id != null ? { lot_id: it.lot_id } : {}),
      ...(it.serial_id != null ? { serial_id: it.serial_id } : {})
    }
  }
}

const onMoveDone = async () => {
  moveTarget.value = null
  if (props.cell?.id) {
    details.value = await topologyApi.getCellDetails(props.cell.id)
  }
}
const openDemoMove = () => {
  const name = form.value.name || props.cell?.name || ''
  moveTarget.value = {
    entityType: 'item',
    entityId: 1,
    title: 'Демо-товар (ПЛК-110)',
    subtitle: `ART-00412 • Ячейка ${name}`,
    maxQty: 25,
    from: {
      whs_id: props.cell.whs_id,
      zone_id: props.cell.zone_id,
      cell_id: props.cell.id
    }
  }
}
const saveCell = async () => {
  const cleanName = form.value.name.trim()
  if (!props.cell?.id || !cleanName || !isDirty.value) return

  saving.value = true
  try {
    const payload = {
      name: cleanName,
      not_allowed_in: form.value.not_allowed_in,
      not_allowed_out: form.value.not_allowed_out,
      is_service: form.value.is_service,
      ...(dimensionsEnabled.value
          ? {
            sz_length: Number(form.value.sz_length) || 0,
            sz_width: Number(form.value.sz_width) || 0,
            sz_height: Number(form.value.sz_height) || 0,
            sz_volume: Number(form.value.sz_volume) || 0,
            sz_weight: Number(form.value.sz_weight) || 0,
            is_size_free: Boolean(form.value.is_size_free),
            is_weight_free: Boolean(form.value.is_weight_free)
          }
          : {})
    }

    const updated = await topologyApi.updateCell(props.cell.id, payload)
    const merged = { ...props.cell, ...payload, ...(updated || {}) }
    applyCellData(merged)
    message.success(t.value.common.saved || 'Saved')
    emit('updated', merged)
  } catch (err) {
    message.error(err.message)
  } finally {
    saving.value = false
  }
}
</script>
