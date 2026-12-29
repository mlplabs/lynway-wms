<template>
  <DesktopView
      :title="t.nav.groupCatalog"
      :subtitle="t.catalogDesktop.subtitle"
      :cards="cards"
  />
</template>

<script setup>
import { computed } from 'vue'
import { PricetagsOutline, BusinessOutline } from '@vicons/ionicons5'
import { useI18n } from '@/composables/useI18n'
import DesktopView from '@/components/common/DesktopView.vue'

const { t } = useI18n()

const cards = computed(() => [
  {
    key: 'items',
    to: '/items',
    icon: PricetagsOutline,
    title: t.value.nav.items,
    description: t.value.catalogDesktop.cards.items.description
  },
  {
    key: 'manufacturers',
    to: '/manufacturers',
    icon: BusinessOutline,
    title: t.value.nav.manufacturers,
    description: t.value.catalogDesktop.cards.manufacturers.description
  }
])
</script>
