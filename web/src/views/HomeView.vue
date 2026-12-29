<template>
  <DesktopView
      :title="t.home.title"
      :subtitle="t.home.subtitle"
      :cards="cards"
      :show-pin="false"
  >
    <!-- Задел под виджеты состояния склада и системы на главном дашборде. -->
  </DesktopView>
</template>

<script setup>
import { computed } from 'vue'
import {
  CubeOutline,
  PricetagsOutline,
  GridOutline,
  SettingsOutline
} from '@vicons/ionicons5'
import { useI18n } from '@/composables/useI18n'
import DesktopView from '@/components/common/DesktopView.vue'

const { t } = useI18n()

const cards = computed(() => [
  {
    key: 'storage',
    to: '/storage',
    icon: CubeOutline,
    title: t.value.home.sections.storage.title,
    description: t.value.home.sections.storage.description
  },
  {
    key: 'catalog',
    to: '/catalog',
    icon: PricetagsOutline,
    title: t.value.home.sections.catalog.title,
    description: t.value.home.sections.catalog.description
  },
  {
    key: 'setup',
    to: '/setup',
    icon: GridOutline,
    title: t.value.home.sections.setup.title,
    description: t.value.home.sections.setup.description
  },
  {
    key: 'admin',
    to: '/admin',
    icon: SettingsOutline,
    title: t.value.home.sections.admin.title,
    description: t.value.home.sections.admin.description
  }
])
</script>
