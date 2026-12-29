<template>
  <aside class="split-aside">
    <div class="aside-head">
      <div style="min-width: 0">
        <div style="font-size: 15px; font-weight: 600; white-space: nowrap; overflow: hidden; text-overflow: ellipsis">
          {{ current?.item_name || current?.container_name || t.history?.detailsTitle || 'Детали операции' }}
        </div>
        <div v-if="entryId" class="mono" style="font-size: 12px; color: var(--accent-primary)">
          #{{ entryId }}
        </div>
      </div>

      <n-button quaternary circle size="small" @click="$emit('close')">
        <template #icon><n-icon><CloseOutline /></n-icon></template>
      </n-button>
    </div>

    <n-spin :show="loading" style="flex: 1; min-height: 0; display: flex; flex-direction: column">
      <div class="aside-body">
        <n-descriptions :column="1" label-placement="left" size="small" bordered>
          <n-descriptions-item :label="t.history?.fieldDate || 'Дата'">
            <span class="mono">{{ formatDate(current?.created_at) }}</span>
          </n-descriptions-item>
          <n-descriptions-item :label="t.history?.fieldUser || 'Исполнитель'">
            {{ current?.user_name || 'Система' }}
          </n-descriptions-item>
          <n-descriptions-item :label="t.history?.fieldWarehouse || 'Склад'">
            {{ current?.warehouse_name || '—' }}
          </n-descriptions-item>
          <n-descriptions-item :label="t.history?.fieldZone || 'Зона'">
            {{ current?.zone_name || '—' }}
          </n-descriptions-item>
          <n-descriptions-item :label="t.history?.fieldCell || 'Ячейка'">
            {{ current?.cell_name || '—' }}
          </n-descriptions-item>
          <n-descriptions-item :label="t.history?.fieldContainer || 'Контейнер'">
            {{ current?.container_name || '—' }}
          </n-descriptions-item>
          <n-descriptions-item :label="t.history?.fieldLot || 'Партия'">
            <span v-if="current?.lot_name" class="mono">{{ current.lot_name }}</span>
            <span v-else style="color: var(--text-muted)">—</span>
          </n-descriptions-item>
          <n-descriptions-item :label="t.history?.fieldSerial || 'Серия'">
            <span v-if="current?.serial_name" class="mono">{{ current.serial_name }}</span>
            <span v-else style="color: var(--text-muted)">—</span>
          </n-descriptions-item>
          <n-descriptions-item :label="t.history?.fieldQty || 'Количество'">
            <span
                class="mono"
                :style="{
                  fontWeight: 600,
                  color: (current?.quantity ?? 0) >= 0
                      ? 'var(--success-color, #18a058)'
                      : 'var(--error-color, #d03050)'
                }"
            >
              {{ formatQty(current?.quantity) }}
            </span>
          </n-descriptions-item>
          <n-descriptions-item :label="t.history?.fieldRowId || 'ID операции'">
            <span class="mono" style="font-size: 11px; word-break: break-all">{{ current?.row_id || '—' }}</span>
          </n-descriptions-item>
        </n-descriptions>
      </div>
    </n-spin>

    <div class="aside-foot">
      <n-button size="small" @click="$emit('close')">{{ t.common?.close || 'Закрыть' }}</n-button>
    </div>
  </aside>
</template>

<script setup>
import { ref, watch } from 'vue'
import { NButton, NIcon, NSpin, NDescriptions, NDescriptionsItem, useMessage } from 'naive-ui'
import { CloseOutline } from '@vicons/ionicons5'
import { historyApi } from '@/api/history'
import { useI18n } from '@/composables/useI18n'

const props = defineProps({
  entry: Object,
  entryId: [Number, String, null]
})
defineEmits(['close'])

const { t } = useI18n()
const message = useMessage()

const loading = ref(false)
const current = ref(null)

const formatDate = (val) => {
  if (!val) return '—'
  const d = new Date(val)
  if (Number.isNaN(d.getTime())) return String(val)
  return d.toLocaleString()
}

const formatQty = (qty) => {
  if (qty == null) return '—'
  return qty > 0 ? `+${qty}` : String(qty)
}

watch(
    () => [props.entryId, props.entry],
    async ([id, obj]) => {
      if (obj) {
        current.value = obj
        return
      }
      if (!id) {
        current.value = null
        return
      }
      loading.value = true
      try {
        current.value = await historyApi.getHistoryEntry(id)
      } catch (err) {
        message.error(err.message)
      } finally {
        loading.value = false
      }
    },
    { immediate: true }
)
</script>
