<template>
  <n-popover v-model:show="open" trigger="click" placement="bottom-start" :show-arrow="false">
    <template #trigger>
      <div class="chip-btn" @click="draft = store.warehouse.name">
        <n-tooltip trigger="hover">
          <template #trigger>
            <span class="dot" :class="serverDotClass" :aria-label="serverStatusText"></span>
          </template>
          {{ serverStatusText }}
        </n-tooltip>
        <span class="desktop-only">{{ store.warehouse.name }}</span>
        <n-icon size="14" style="color: var(--text-muted)"><CreateOutline /></n-icon>
      </div>
    </template>

    <div style="display: flex; gap: 6px; width: 260px">
      <n-input v-model:value="draft" size="small" :placeholder="t.topbar.warehouseName" @keydown.enter="save" />
      <n-button size="small" type="primary" @click="save">{{ t.common.save }}</n-button>
    </div>
  </n-popover>
</template>

<script setup>
import { ref, computed } from 'vue'
import { NPopover, NInput, NButton, NIcon, NTooltip } from 'naive-ui'
import { CreateOutline } from '@vicons/ionicons5'
import { useAppStore } from '@/stores/app'
import { useI18n } from '@/composables/useI18n'

const store = useAppStore()
const { t } = useI18n()
const open = ref(false)
const draft = ref('')

const serverDotClass = computed(() => {
  if (store.serverOnline === true) return 'success'
  if (store.serverOnline === false) return 'danger'
  return 'neutral'
})

const serverStatusText = computed(() => {
  if (store.serverOnline === true) return t.value.topbar.serverOnline
  if (store.serverOnline === false) return t.value.topbar.serverOffline
  return t.value.topbar.serverChecking
})
import { useMessage } from 'naive-ui'
const message = useMessage()

const save = async () => {
  const trimmed = draft.value.trim()
  if (!trimmed || trimmed === store.warehouse.name) {
    open.value = false
    return
  }
  try {
    await store.renameWarehouse(trimmed)
    open.value = false
  } catch (err) {
    message.error(err.message)
  }
}
</script>
