<template>
  <DesktopView
      :title="t.nav.groupSetup"
      :subtitle="t.setupDesktop.subtitle"
      :cards="cards"
  />
</template>

<script setup>
import { computed } from 'vue'
import { GridOutline } from '@vicons/ionicons5'
import { useI18n } from '@/composables/useI18n'
import DesktopView from '@/components/common/DesktopView.vue'

const { t } = useI18n()

const cards = computed(() => [
  {
    key: 'topology',
    to: '/topology',
    icon: GridOutline,
    title: t.value.nav.topology,
    description: t.value.setupDesktop.cards.topology.description
  }
])
</script>
