<template>
  <aside class="split-aside">
    <div class="aside-head">
      <div style="min-width: 0">
        <div style="font-size: 15px; font-weight: 600; white-space: nowrap; overflow: hidden; text-overflow: ellipsis">
          {{ current?.item_name || current?.item?.name || t.balances?.detailsTitle || 'Детали остатка' }}
        </div>
        <div v-if="balanceId" class="mono" style="font-size: 12px; color: var(--accent-primary)">
          #{{ balanceId }}
        </div>
      </div>

      <n-button quaternary circle size="small" @click="$emit('close')">
        <template #icon><n-icon><CloseOutline /></n-icon></template>
      </n-button>
    </div>

    <n-spin :show="loading" style="flex: 1; min-height: 0; display: flex; flex-direction: column">
      <div class="aside-body">
        <n-descriptions :column="1" label-placement="left" size="small" bordered>
          <n-descriptions-item :label="t.balances?.fieldQty || 'Количество'">
            <span class="mono" style="font-weight: 600">{{ current?.quantity ?? '—' }}</span>
          </n-descriptions-item>
          <n-descriptions-item :label="t.balances?.fieldWarehouse || 'Склад'">
            {{ current?.warehouse_name || '—' }}
          </n-descriptions-item>
          <n-descriptions-item :label="t.balances?.fieldZone || 'Зона'">
            {{ current?.zone_name || '—' }}
          </n-descriptions-item>
          <n-descriptions-item :label="t.balances?.fieldCell || 'Ячейка'">
            {{ current?.cell_name || '—' }}
          </n-descriptions-item>
          <n-descriptions-item :label="t.balances?.fieldContainer || 'Контейнер'">
            {{ current?.container_name || '—' }}
          </n-descriptions-item>
          <n-descriptions-item :label="t.balances?.fieldLot || 'Партия'">
            <span v-if="current?.lot_name" class="mono">{{ current.lot_name }}</span>
            <span v-else style="color: var(--text-muted)">—</span>
          </n-descriptions-item>
          <n-descriptions-item :label="t.balances?.fieldSerial || 'Серия'">
            <span v-if="current?.serial_name" class="mono">{{ current.serial_name }}</span>
            <span v-else style="color: var(--text-muted)">—</span>
          </n-descriptions-item>
        </n-descriptions>

        <!-- Задел под быстрые действия: Переместить / Отгрузить / Перейти в карточку товара -->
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
import { balancesApi } from '@/api/balances'
import { useI18n } from '@/composables/useI18n'

const props = defineProps({
  balance: Object,
  balanceId: [Number, String, null]
})
defineEmits(['close'])

const { t } = useI18n()
const message = useMessage()

const loading = ref(false)
const current = ref(null)

watch(
    () => [props.balanceId, props.balance],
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
        current.value = await balancesApi.getBalance(id)
      } catch (err) {
        message.error(err.message)
      } finally {
        loading.value = false
      }
    },
    { immediate: true }
)
</script>
