<template>
  <div class="login-screen">
    <div style="position: fixed; top: 16px; right: 20px; display: flex; gap: 8px">
      <n-button quaternary size="small" class="mono" @click="toggleLang">{{ currentLang.toUpperCase() }}</n-button>
      <n-button quaternary circle size="small" @click="toggleTheme">
        <template #icon><n-icon><SunnyOutline v-if="isDark" /><MoonOutline v-else /></n-icon></template>
      </n-button>
    </div>

    <div class="surface-card login-box">
      <div style="display: flex; align-items: center; gap: 10px; margin-bottom: 4px">
        <span class="brand-mark"></span>
        <span class="mono" style="font-size: 17px; font-weight: 700">
          {{ store.systemInfo.instance_name || 'lynway-wms' }}
        </span>
      </div>
      <p style="font-size: 13px; color: var(--text-secondary); margin-bottom: 22px">{{ t.auth.subtitle }}</p>

      <n-form @submit.prevent="onSubmit">
        <!-- Режим External -->
        <template v-if="isExternal">
          <n-form-item :label="externalLabel">
            <n-input
                v-model:value="loginForm.token"
                type="password"
                show-password-on="click"
                class="mono"
                autofocus
                :disabled="loading"
            />
          </n-form-item>
        </template>

        <!-- Режим Local (с паролем или без него в зависимости от require_password) -->
        <template v-else>
          <n-form-item :label="t.auth.login">
            <n-input v-model:value="loginForm.login" autofocus :disabled="loading" />
          </n-form-item>

          <n-form-item v-if="requirePassword" :label="t.auth.password">
            <n-input v-model:value="loginForm.password" type="password" show-password-on="click" :disabled="loading" />
          </n-form-item>
        </template>

        <div v-if="errorMsg" style="color: var(--status-danger); font-size: 13px; margin-bottom: 14px">
          {{ errorMsg }}
        </div>

        <n-button type="primary" attr-type="submit" block :loading="loading">
          {{ t.auth.submit }}
        </n-button>
      </n-form>
    </div>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'
import { useRouter } from 'vue-router'
import { NForm, NFormItem, NInput, NButton, NIcon } from 'naive-ui'
import { SunnyOutline, MoonOutline } from '@vicons/ionicons5'
import { useAppStore } from '@/stores/app'
import { useTheme } from '@/composables/useTheme'
import { useI18n } from '@/composables/useI18n'

const router = useRouter()
const store = useAppStore()
const { isDark, toggleTheme } = useTheme()
const { currentLang, t, toggleLang } = useI18n()

const isExternal = computed(() => store.systemInfo.auth_mode === 'external')
const requirePassword = computed(() => store.systemInfo.require_password)
const externalLabel = computed(() =>
    store.systemInfo.audience ? `${t.value.auth.externalToken} (${store.systemInfo.audience})` : t.value.auth.externalToken
)

const loginForm = ref({ login: '', password: '', token: '' })
const loading = ref(false)
const errorMsg = ref('')

const onSubmit = async () => {
  if (isExternal.value && !loginForm.value.token.trim()) return
  if (!isExternal.value) {
    if (!loginForm.value.login.trim()) return
    if (requirePassword.value && !loginForm.value.password) return
  }

  loading.value = true
  errorMsg.value = ''

  try {
    await store.login({
      login: loginForm.value.login.trim(),
      password: requirePassword.value ? loginForm.value.password : undefined,
      externalToken: loginForm.value.token.trim()
    })
    router.push('/')
  } catch (err) {
    if (err.status === 401) {
      errorMsg.value = t.value.auth.invalidCredentials
    } else if (err.status) {
      errorMsg.value = err.message
    } else {
      errorMsg.value = t.value.auth.serverUnavailable
    }
  } finally {
    loading.value = false
  }
}
</script>
