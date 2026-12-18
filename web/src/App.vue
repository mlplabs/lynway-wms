<template>
  <n-config-provider :theme="naiveTheme" :theme-overrides="naiveThemeOverrides" :locale="naiveLocale">
    <n-message-provider>
      <router-view />
    </n-message-provider>
  </n-config-provider>
</template>

<script setup>
import { NConfigProvider, NMessageProvider } from 'naive-ui'
import { useTheme } from '@/composables/useTheme'
import { useI18n } from '@/composables/useI18n'
import './assets/theme.css'

const { naiveTheme, naiveThemeOverrides } = useTheme()
const { naiveLocale } = useI18n()
</script>
