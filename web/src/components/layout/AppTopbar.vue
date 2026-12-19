<template>
  <n-layout-header bordered class="wms-topbar">
    <div class="topbar-group" style="flex: 1; min-width: 0">
      <n-button quaternary circle size="small" class="mobile-only" @click="store.mobileMenuOpen = true">
        <template #icon><n-icon><MenuOutline /></n-icon></template>
      </n-button>
    </div>

    <div class="topbar-group">
      <GlobalSearchInput />
      <WarehouseRenameChip />

      <n-button quaternary size="small" class="mono" @click="toggleLang">{{ currentLang.toUpperCase() }}</n-button>

      <n-button quaternary circle size="small" @click="toggleTheme">
        <template #icon>
          <n-icon><SunnyOutline v-if="isDark" /><MoonOutline v-else /></n-icon>
        </template>
      </n-button>

      <UserProfileMenu />
    </div>
  </n-layout-header>
</template>

<script setup>
import { NLayoutHeader, NButton, NIcon } from 'naive-ui'
import { SunnyOutline, MoonOutline, MenuOutline } from '@vicons/ionicons5'
import { useTheme } from '@/composables/useTheme'
import { useI18n } from '@/composables/useI18n'
import { useAppStore } from '@/stores/app'
import WarehouseRenameChip from './WarehouseRenameChip.vue'
import GlobalSearchInput from './GlobalSearchInput.vue'
import UserProfileMenu from './UserProfileMenu.vue'

const store = useAppStore()
const { isDark, toggleTheme } = useTheme()
const { currentLang, toggleLang } = useI18n()
</script>
