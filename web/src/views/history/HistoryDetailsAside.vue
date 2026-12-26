<template>
  <aside class="split-aside">
    <div class="aside-head">
      <div style="min-width: 0">
        <div style="font-size: 15px; font-weight: 600; white-space: nowrap; overflow: hidden; text-overflow: ellipsis">
          {{ current?.operation_type || 'Детали операции' }}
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
          <n-descriptions-item label="Дата">
            <span class="mono">{{ current?.created_at || '—' }}</span>
          </n-descriptions-item>
          <n-descriptions-item label="Исполнитель">
            {{ current?.user_name || 'Система' }}
          </n-descriptions-item>
          <n-descriptions-item label="Объект">
            {{ current?.item_name || current?.container_name || '—' }}
          </n-descriptions-item>
          <n-descriptions-item label="Откуда">
            {{ current?.from_location || '—' }}
          </n-descriptions-item>
          <n-descriptions-item label="Куда">
            {{ current?.to_location || '—' }}
          </n-descriptions-item>
          <n-descriptions-item label="Количество">
            <span class="mono">{{ current?.quantity ?? '—' }}</span>
          </n-descriptions-item>
        </n-descriptions>

        <!-- Задел под сырые метаданные транзакции (idempotency_key, payload и т.д.) -->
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
