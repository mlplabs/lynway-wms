<template>
  <n-popover trigger="click" placement="bottom-end" :show-arrow="false" style="width: 300px; padding: 14px">
    <template #trigger>
      <div class="chip-btn" style="background: transparent; border-color: transparent; padding: 4px">
        <div class="user-avatar mono">{{ initials }}</div>
        <span class="desktop-only">{{ displayName }}</span>
        <n-icon size="14" class="desktop-only"><ChevronDownOutline /></n-icon>
      </div>
    </template>

    <div style="display: flex; flex-direction: column; gap: 12px">
      <div style="border-bottom: 1px solid var(--border-subtle); padding-bottom: 10px">
        <div style="font-size: 13px; font-weight: 600">{{ displayName }}</div>
        <div v-if="store.user?.login" class="mono" style="font-size: 11px; color: var(--text-muted)">
          @{{ store.user.login }}
        </div>
      </div>

      <div>
        <div style="font-size: 11px; color: var(--text-secondary); margin-bottom: 4px">
          {{ t.workstation.labelPrinter }}
        </div>
        <n-select
            size="small"
            :value="store.workstation.thermalPrinterId"
            :options="options('thermal')"
            :placeholder="t.workstation.notSelected"
            clearable
            @update:value="(v) => store.saveWorkstation(v, store.workstation.docPrinterId)"
        />
      </div>

      <div>
        <div style="font-size: 11px; color: var(--text-secondary); margin-bottom: 4px">
          {{ t.workstation.docPrinter }}
        </div>
        <n-select
            size="small"
            :value="store.workstation.docPrinterId"
            :options="options('document')"
            :placeholder="t.workstation.notSelected"
            clearable
            @update:value="(v) => store.saveWorkstation(store.workstation.thermalPrinterId, v)"
        />
      </div>

      <div
          v-if="connectUri"
          style="border-top: 1px solid var(--border-subtle); padding-top: 10px; display: flex; flex-direction: column; align-items: center; gap: 6px"
      >
        <div style="font-size: 11px; color: var(--text-secondary)">
          {{ t.profile?.connectQr || t.profile.connectApp }}
        </div>
        <div style="padding: 10px; background: #ffffff; border-radius: 6px; display: inline-flex; align-items: center; justify-content: center">
          <n-qr-code
              :value="connectUri"
              :size="148"
              :padding="0"
              background-color="#ffffff"
              color="#000000"
          />
        </div>
      </div>


      <div v-if="store.systemInfo.auth_mode !== 'none'" style="border-top: 1px solid var(--border-subtle); padding-top: 8px">
        <n-button quaternary size="small" block style="justify-content: flex-start" @click="handleLogout">
          <template #icon><n-icon><LogOutOutline /></n-icon></template>
          {{ t.profile.logout }}
        </n-button>
      </div>
    </div>
  </n-popover>
</template>

<script setup>
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { NPopover, NSelect, NButton, NIcon, NQrCode } from 'naive-ui'
import { ChevronDownOutline, LogOutOutline } from '@vicons/ionicons5'
import { useAppStore } from '@/stores/app'
import { useI18n } from '@/composables/useI18n'

const router = useRouter()
const store = useAppStore()
const { t } = useI18n()

const displayName = computed(() => store.user?.name || store.user?.login || 'Operator')

const connectUri = computed(() =>
    (store.systemInfo.connectURI || store.systemInfo.connect_uri || '').trim()
)

const initials = computed(() =>
    displayName.value
        .split(' ')
        .map((w) => w[0])
        .slice(0, 2)
        .join('')
        .toUpperCase()
)

const options = (type) =>
    store.printers
        .filter((p) => p.type === type)
        .map((p) => ({
          label: `${p.name} (${p.is_online ? t.value.workstation.online : t.value.workstation.offline})`,
          value: p.id
        }))

const handleLogout = () => {
  store.logout()
  router.push('/login')
}
</script>
