<template>
  <div class="surface-card">
    <h2 style="font-size: 18px; margin-bottom: 4px">{{ t.nav[route.meta.titleKey] || route.path }}</h2>
    <p style="color: var(--text-secondary); font-size: 13px">{{ t.common.inDevelopment }}</p>
  </div>
</template>

<script setup>
import { useRoute } from 'vue-router'
import { useI18n } from '@/composables/useI18n'

const route = useRoute()
const { t } = useI18n()
</script>
