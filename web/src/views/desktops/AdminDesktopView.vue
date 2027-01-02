<template>
  <DesktopView
      :title="t.nav.groupAdmin"
      :subtitle="t.adminDesktop.subtitle"
      :cards="cards"
  />
</template>

<script setup>
import { computed } from 'vue'
import { PeopleOutline, HardwareChipOutline, PrintOutline, DocumentTextOutline, SettingsOutline } from '@vicons/ionicons5'
import { useI18n } from '@/composables/useI18n'
import DesktopView from '@/components/common/DesktopView.vue'

const { t } = useI18n()

const cards = computed(() => [
  {
    key: 'users',
    to: '/users',
    icon: PeopleOutline,
    title: t.value.adminDesktop.cards.users.title,
    description: t.value.adminDesktop.cards.users.description
  },
  {
    key: 'agents',
    to: '/agents',
    icon: HardwareChipOutline,
    title: t.value.adminDesktop.cards.agents.title,
    description: t.value.adminDesktop.cards.agents.description
  },
  {
    key: 'printTemplates',
    to: '/print-templates',
    icon: DocumentTextOutline,
    title: t.value.adminDesktop.cards.printTemplates.title,
    description: t.value.adminDesktop.cards.printTemplates.description
  },
  {
    key: 'printJobs',
    to: '/print-jobs',
    icon: PrintOutline,
    title: t.value.adminDesktop.cards.printJobs.title,
    description: t.value.adminDesktop.cards.printJobs.description
  },
  {
    key: 'settings',
    to: '/settings',
    icon: SettingsOutline,
    title: t.value.adminDesktop.cards.settings.title,
    description: t.value.adminDesktop.cards.settings.description
  }
])
</script>
