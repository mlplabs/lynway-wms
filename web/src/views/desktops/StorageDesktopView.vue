<template>
  <DesktopView
      :title="t.nav.groupStorage"
      :subtitle="t.storageDesktop.subtitle"
      :cards="cards"
  />
</template>

<script setup>
import { computed } from 'vue'
import { CubeOutline, SwapHorizontalOutline } from '@vicons/ionicons5'
import { useI18n } from '@/composables/useI18n'
import DesktopView from '@/components/common/DesktopView.vue'

const { t } = useI18n()

const cards = computed(() => [
  {
    key: 'balances',
    to: '/balances',
    icon: CubeOutline,
    title: t.value.nav.balances,
    description: t.value.storageDesktop.cards.balances.description
  },
  {
    key: 'history',
    to: '/history',
    icon: SwapHorizontalOutline,
    title: t.value.nav.history,
    description: t.value.storageDesktop.cards.history.description
  }
])
</script>
