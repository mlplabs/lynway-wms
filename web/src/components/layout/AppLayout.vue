<template>
  <n-layout has-sider class="wms-shell">
    <AppSidebar />
    <n-layout>
      <AppTopbar />
      <n-layout-content class="wms-content">
        <n-alert
            v-if="mustChangePassword"
            type="warning"
            :show-icon="true"
            style="margin-bottom: 12px"
        >
          <div style="display: flex; align-items: center; justify-content: space-between; gap: 12px; flex-wrap: wrap">
            <span>{{ t.auth.mustChangePasswordBanner }}</span>
            <n-button size="small" secondary type="warning" @click="store.passwordPanelOpen = true">
              {{ t.auth.changeNow }}
            </n-button>
          </div>
        </n-alert>
        <router-view />
      </n-layout-content>
    </n-layout>
  </n-layout>

  <n-drawer
      :show="store.passwordPanelOpen"
      placement="right"
      :width="440"
      :body-content-style="drawerBodyStyle"
      @update:show="(v) => store.passwordPanelOpen = v"
  >
    <div class="split-aside" style="width: 100%; height: 100%; border: none; border-radius: 0">
      <div class="aside-head">
        <div style="min-width: 0">
          <div style="font-size: 15px; font-weight: 600">{{ t.auth.changePasswordTitle }}</div>
          <div v-if="store.user?.login" class="mono" style="font-size: 12px; color: var(--accent-primary)">
            @{{ store.user.login }}
          </div>
        </div>
        <n-button quaternary circle size="small" @click="store.passwordPanelOpen = false">
          <template #icon><n-icon><CloseOutline /></n-icon></template>
        </n-button>
      </div>

      <div class="aside-body">
        <n-form label-placement="top" size="small" @submit.prevent="submit">
          <n-form-item v-if="requirePassword" :label="t.auth.currentPassword">
            <n-input
                v-model:value="form.currentPassword"
                type="password"
                show-password-on="click"
                :disabled="saving"
            />
          </n-form-item>
          <n-form-item :label="t.auth.newPassword">
            <n-input
                v-model:value="form.newPassword"
                type="password"
                show-password-on="click"
                :disabled="saving"
            />
          </n-form-item>
          <n-form-item :label="t.auth.confirmPassword">
            <n-input
                v-model:value="form.confirmPassword"
                type="password"
                show-password-on="click"
                :disabled="saving"
            />
          </n-form-item>
        </n-form>
      </div>

      <div class="aside-foot">
        <n-button size="small" @click="store.passwordPanelOpen = false">{{ t.common.cancel }}</n-button>
        <n-button
            size="small"
            type="primary"
            :loading="saving"
            :disabled="!form.newPassword || saving"
            @click="submit"
        >
          {{ t.common.save }}
        </n-button>
      </div>
    </div>
  </n-drawer>
</template>

<script setup>
import { ref, computed, watch, onMounted, onBeforeUnmount } from 'vue'
import {
  NLayout, NLayoutContent, NAlert, NButton, NIcon, NDrawer, NForm, NFormItem, NInput, useMessage
} from 'naive-ui'
import { CloseOutline } from '@vicons/ionicons5'
import AppSidebar from './AppSidebar.vue'
import AppTopbar from './AppTopbar.vue'
import { useAppStore } from '@/stores/app'
import { useI18n } from '@/composables/useI18n'

const store = useAppStore()
const { t } = useI18n()
const message = useMessage()

const drawerBodyStyle = { padding: 0, height: '100%' }
const form = ref({ currentPassword: '', newPassword: '', confirmPassword: '' })
const saving = ref(false)

const mustChangePassword = computed(() =>
    store.systemInfo.auth_enabled && Boolean(store.user?.must_change_password)
)
const requirePassword = computed(() =>
    store.systemInfo.auth_enabled && Boolean(store.systemInfo.require_password)
)

onMounted(() => store.startServerPing(2000))
onBeforeUnmount(() => store.stopServerPing())

watch(() => store.passwordPanelOpen, (open) => {
  if (open) {
    form.value = { currentPassword: '', newPassword: '', confirmPassword: '' }
  }
})

const submit = async () => {
  if (!form.value.newPassword) {
    message.warning(t.value.auth.passwordTooShort)
    return
  }
  if (form.value.newPassword !== form.value.confirmPassword) {
    message.warning(t.value.auth.passwordMismatch)
    return
  }
  if (requirePassword.value && !form.value.currentPassword) {
    message.warning(t.value.auth.currentPassword)
    return
  }

  saving.value = true
  try {
    await store.changePassword({
      currentPassword: form.value.currentPassword,
      newPassword: form.value.newPassword
    })
    message.success(t.value.auth.passwordChanged)
    store.passwordPanelOpen = false
  } catch (err) {
    message.error(err.message)
  } finally {
    saving.value = false
  }
}
</script>
