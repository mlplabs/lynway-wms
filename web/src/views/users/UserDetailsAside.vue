<template>
  <aside class="split-aside">
    <div class="aside-head">
      <div style="min-width: 0">
        <div style="display: flex; align-items: center; gap: 6px; font-size: 15px; font-weight: 600">
          <span style="white-space: nowrap; overflow: hidden; text-overflow: ellipsis">
            {{ isNew ? t.users.newUser : t.users.editUser }}
          </span>
          <span v-if="isDirty" class="dot warning" style="flex-shrink: 0" />
        </div>
        <div v-if="!isNew" class="mono" style="font-size: 12px; color: var(--accent-primary)">
          #{{ form.id }}
        </div>
      </div>

      <n-button quaternary circle size="small" @click="$emit('close')">
        <template #icon><n-icon><CloseOutline /></n-icon></template>
      </n-button>
    </div>

    <n-spin :show="loading" style="flex: 1; min-height: 0; display: flex; flex-direction: column">
      <div class="aside-body">
        <n-form label-placement="top" size="small" @submit.prevent="save">
          <n-form-item :label="t.users.fieldLogin">
            <n-input v-model:value="form.login" class="mono" autofocus :disabled="saving" />
          </n-form-item>
          <n-form-item :label="t.users.fieldName">
            <n-input v-model:value="form.name" :disabled="saving" />
          </n-form-item>
          <n-form-item :label="t.users.fieldPassword">
            <n-input
                v-model:value="form.password"
                type="password"
                show-password-on="click"
                :disabled="saving"
                :placeholder="isNew ? (passwordRequired ? t.users.passwordRequiredHint : '') : t.users.passwordKeepHint"
            />
          </n-form-item>
          <n-form-item :label="t.users.fieldActive">
            <n-switch v-model:value="form.is_active" :disabled="saving" />
          </n-form-item>
          <n-form-item :label="t.users.fieldMustChange">
            <n-switch v-model:value="form.must_change_password" :disabled="saving" />
          </n-form-item>
        </n-form>

      </div>
    </n-spin>

    <div class="aside-foot">
      <n-button size="small" @click="$emit('close')">{{ t.common.cancel }}</n-button>
      <n-button
          size="small"
          type="primary"
          :loading="saving"
          :disabled="!isDirty || !form.login.trim() || !form.name.trim() || saving"
          @click="save"
      >
        {{ t.common.save }}
      </n-button>
    </div>
  </aside>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import { NButton, NIcon, NSpin, NForm, NFormItem, NInput, NSwitch, useMessage } from 'naive-ui'
import { CloseOutline } from '@vicons/ionicons5'
import { usersApi } from '@/api/users'
import { useI18n } from '@/composables/useI18n'
import { useAppStore } from '@/stores/app'

const props = defineProps({
  userId: [Number, String, null],
  user: Object
})
const emit = defineEmits(['close', 'saved'])

const { t } = useI18n()
const store = useAppStore()
const message = useMessage()

const form = ref({
  id: null,
  login: '',
  name: '',
  password: '',
  is_active: true,
  must_change_password: false
})
const savedJson = ref('')
const loading = ref(false)
const saving = ref(false)

const isNew = computed(() => !form.value.id && !props.userId)

const passwordRequired = computed(() =>
    store.systemInfo.auth_enabled && Boolean(store.systemInfo.require_password)
)

const snapshot = (f) => JSON.stringify({
  login: f.login || '',
  name: f.name || '',
  password: f.password || '',
  is_active: Boolean(f.is_active),
  must_change_password: Boolean(f.must_change_password)
})

const isDirty = computed(() => snapshot(form.value) !== savedJson.value)

const applyUser = (u) => {
  form.value = {
    id: u?.id ?? null,
    login: u?.login || '',
    name: u?.name || '',
    password: '',
    is_active: u ? Boolean(u.is_active) : true,
    must_change_password: u ? Boolean(u.must_change_password) : true
  }
  savedJson.value = snapshot(form.value)
}

watch(
    () => [props.userId, props.user],
    ([id, obj]) => {
      if (!id) {
        applyUser(null)
        return
      }
      if (obj && obj.id === id) {
        // Не сбрасываем форму, если пользователь только что создан/сохранён в этой же панели
        if (form.value.id === id) return
        applyUser(obj)
      }
    },
    { immediate: true }
)

const save = async () => {
  const login = form.value.login.trim()
  const name = form.value.name.trim()
  if (!login) {
    message.warning(t.value.users.loginRequired)
    return
  }
  if (!name) {
    message.warning(t.value.users.nameRequired)
    return
  }
  if (isNew.value && passwordRequired.value && !form.value.password) {
    message.warning(t.value.users.passwordRequired)
    return
  }

  const payload = {
    login,
    name,
    is_active: Boolean(form.value.is_active),
    must_change_password: Boolean(form.value.must_change_password)
  }
  if (form.value.password) payload.password = form.value.password

  saving.value = true
  try {
    let saved
    if (isNew.value) {
      saved = await usersApi.create(payload)
      if (saved?.id && !form.value.id) form.value.id = saved.id
    } else {
      saved = await usersApi.update(form.value.id, payload)
      if (!saved?.id) saved = { ...saved, id: form.value.id }
    }
    form.value.password = ''
    savedJson.value = snapshot(form.value)
    message.success(t.value.users.saved)
    emit('saved', saved || { id: form.value.id })
  } catch (err) {
    message.error(err.message)
  } finally {
    saving.value = false
  }
}
</script>
