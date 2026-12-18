<template>
  <aside class="split-aside">
    <div class="aside-head">
      <div style="min-width: 0">
        <div class="mono" style="font-size: 15px; font-weight: 700; color: var(--accent-primary)">
          {{ cell?.name }}
        </div>
        <div class="mono" style="font-size: 11px; color: var(--text-muted)">
          {{ coordsText }}
        </div>
      </div>

      <n-button quaternary circle size="small" @click="$emit('close')">
        <template #icon><n-icon><CloseOutline /></n-icon></template>
      </n-button>
    </div>

    <div class="aside-body">
      <n-spin :show="loading">
        <!-- Тумблеры ограничений ячейки -->
        <div style="display: flex; flex-direction: column; gap: 10px; margin-bottom: 18px">
          <div style="display: flex; justify-content: space-between; align-items: center">
            <span style="font-size: 13px">{{ t.topology.flagNoIn }}</span>
            <n-switch v-model:value="flags.not_allowed_in" size="small" @update:value="saveFlags" />
          </div>
          <div style="display: flex; justify-content: space-between; align-items: center">
            <span style="font-size: 13px">{{ t.topology.flagNoOut }}</span>
            <n-switch v-model:value="flags.not_allowed_out" size="small" @update:value="saveFlags" />
          </div>
          <div style="display: flex; justify-content: space-between; align-items: center">
            <span style="font-size: 13px">{{ t.topology.flagService }}</span>
            <n-switch v-model:value="flags.is_service" size="small" @update:value="saveFlags" />
          </div>
        </div>

        <!-- Содержимое ячейки из GET /api/v1/cells/{id} -->
        <div style="font-size: 12px; font-weight: 600; color: var(--text-secondary); margin-bottom: 8px">
          {{ t.topology.cellContent }}
        </div>

        <div
            v-if="!details?.items?.length && !details?.containers?.length"
            style="padding: 16px; text-align: center; color: var(--text-muted); font-size: 13px; border: 1px dashed var(--border-subtle); border-radius: 6px"
        >
          {{ t.topology.emptyCell }}
        </div>

        <div v-else style="display: flex; flex-direction: column; gap: 6px">
          <div
              v-for="cnt in details?.containers || []"
              :key="`c-${cnt.id}`"
              class="surface-card"
              style="padding: 8px 12px; display: flex; justify-content: space-between"
          >
            <span class="mono" style="font-size: 13px">{{ cnt.name }}</span>
            <span class="type-pill mono">CNT</span>
          </div>

          <div
              v-for="it in details?.items || []"
              :key="`i-${it.item_id}`"
              class="surface-card"
              style="padding: 8px 12px; display: flex; justify-content: space-between; gap: 8px"
          >
            <div style="min-width: 0">
              <div style="font-size: 13px; font-weight: 500; white-space: nowrap; overflow: hidden; text-overflow: ellipsis">
                {{ it.name }}
              </div>
              <div class="mono" style="font-size: 11px; color: var(--text-muted)">{{ it.sku }}</div>
            </div>
            <span class="mono" style="font-weight: 700; flex-shrink: 0">{{ it.quantity }}</span>
          </div>
        </div>
      </n-spin>
    </div>
  </aside>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import { NButton, NIcon, NSpin, NSwitch, useMessage } from 'naive-ui'
import { CloseOutline } from '@vicons/ionicons5'
import { topologyApi } from '@/api/topology'
import { useI18n } from '@/composables/useI18n'

const props = defineProps({ cell: Object })
const emit = defineEmits(['close', 'updated'])

const { t } = useI18n()
const message = useMessage()

const loading = ref(false)
const details = ref(null)
const flags = ref({
  not_allowed_in: false,
  not_allowed_out: false,
  is_service: false
})

const coordsText = computed(() => {
  const c = props.cell
  if (!c) return ''
  return `${c.section_id}-${c.passage_id}-${c.rack_id}-${c.floor}-${c.number}`
})

watch(
    () => props.cell,
    async (c) => {
      if (!c?.id) return
      flags.value = {
        not_allowed_in: Boolean(c.not_allowed_in),
        not_allowed_out: Boolean(c.not_allowed_out),
        is_service: Boolean(c.is_service)
      }
      loading.value = true
      try {
        details.value = await topologyApi.getCellDetails(c.id)
        if (details.value) {
          flags.value.is_service = Boolean(details.value.is_service)
        }
      } catch (err) {
        message.error(err.message)
      } finally {
        loading.value = false
      }
    },
    { immediate: true }
)

const saveFlags = async () => {
  if (!props.cell?.id) return
  try {
    const updated = await topologyApi.updateCell(props.cell.id, { ...flags.value })
    emit('updated', updated || { ...props.cell, ...flags.value })
  } catch (err) {
    message.error(err.message)
  }
}
</script>
