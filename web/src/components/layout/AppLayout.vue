<template>
  <n-layout has-sider class="wms-shell">
    <AppSidebar />
    <n-layout>
      <AppTopbar />
      <n-layout-content class="wms-content">
        <router-view />
      </n-layout-content>
    </n-layout>
  </n-layout>
</template>

<script setup>
import { NLayout, NLayoutContent } from 'naive-ui'
import AppSidebar from './AppSidebar.vue'
import AppTopbar from './AppTopbar.vue'
</script>
