<template>
  <aside class="split-aside">
    <div class="aside-head">
      <div style="min-width: 0">
        <div style="display: flex; align-items: center; gap: 6px; font-size: 15px; font-weight: 600">
          <span style="white-space: nowrap; overflow: hidden; text-overflow: ellipsis">
            {{ isNew ? t.agents.newAgent : form.name || t.agents.editAgent }}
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
        <div v-if="token" style="margin-bottom: 18px">
          <n-alert type="warning" :show-icon="true" style="margin-bottom: 10px">
            {{ t.agents.tokenWarning }}
          </n-alert>
          <div style="font-size: 12px; color: var(--text-secondary); margin-bottom: 4px">
            {{ t.agents.tokenTitle }}
          </div>
          <div style="display: flex; align-items: center; gap: 8px">
            <n-input
                :value="token"
                readonly
                class="mono"
                @focus="(e) => e.target.select()"
            />
            <n-button
                size="medium"
                secondary
                :title="t.agents.copyToken"
                @click="copyToken"
            >
              <template #icon><n-icon><CopyOutline /></n-icon></template>
            </n-button>
          </div>
        </div>

        <n-form label-placement="top" size="small" @submit.prevent="save">
          <n-form-item :label="t.agents.fieldName">
            <n-input v-model:value="form.name" autofocus :disabled="saving" />
          </n-form-item>
          <n-form-item :label="t.agents.fieldType">
            <n-select
                v-model:value="form.type"
                :options="typeOptions"
                filterable
                tag
                :disabled="saving"
            />
          </n-form-item>
          <n-form-item :label="t.agents.fieldDescription">
            <n-input
                v-model:value="form.description"
                type="textarea"
                :autosize="{ minRows: 2, maxRows: 6 }"
                :disabled="saving"
            />
          </n-form-item>
          <n-form-item :label="t.agents.fieldActive">
            <n-switch v-model:value="form.is_active" :disabled="saving" />
          </n-form-item>
        </n-form>
      </div>
    </n-spin>

    <div class="aside-foot">
      <n-popconfirm
          v-if="!isNew"
          :positive-text="t.agents.rotateToken"
          :negative-text="t.common.cancel"
          @positive-click="rotateToken"
      >
        <template #trigger>
          <n-button size="small" secondary :loading="rotating" :disabled="saving" style="margin-right: auto">
            <template #icon><n-icon><RefreshOutline /></n-icon></template>
            {{ t.agents.rotateToken }}
          </n-button>
        </template>
        {{ t.agents.rotateConfirm }}
      </n-popconfirm>

      <n-button size="small" @click="$emit('close')">{{ t.common.cancel }}</n-button>
      <n-button
          size="small"
          type="primary"
          :loading="saving"
          :disabled="!isDirty || !form.name.trim() || saving"
          @click="save"
      >
        {{ t.common.save }}
      </n-button>
    </div>
  </aside>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import {
  NButton, NIcon, NSpin, NForm, NFormItem, NInput, NSelect, NSwitch,
  NAlert, NPopconfirm, useMessage
} from 'naive-ui'
import { CloseOutline, CopyOutline, RefreshOutline } from '@vicons/ionicons5'
import { agentsApi } from '@/api/agents'
import { useI18n } from '@/composables/useI18n'

const props = defineProps({
  agentId: [Number, String, null],
  agent: Object
})
const emit = defineEmits(['close', 'saved'])

const { t } = useI18n()
const message = useMessage()

const form = ref({
  id: null,
  name: '',
  type: 'custom',
  description: '',
  is_active: true
})
const savedJson = ref('')
const token = ref('')
const loading = ref(false)
const saving = ref(false)
const rotating = ref(false)

const isNew = computed(() => !form.value.id && !props.agentId)

const standardTypes = computed(() => [
  { label: t.value.agents.typePrint, value: 'print' },
  { label: t.value.agents.typeDevice, value: 'device' },
  { label: t.value.agents.typeSensor, value: 'sensor' },
  { label: t.value.agents.typeExecutor, value: 'executor' },
  { label: t.value.agents.typeCustom, value: 'custom' }
])

const typeOptions = computed(() => {
  const opts = [...standardTypes.value]
  if (form.value.type && !opts.some((o) => o.value === form.value.type)) {
    opts.push({ label: form.value.type, value: form.value.type })
  }
  return opts
})

const snapshot = (f) => JSON.stringify({
  name: f.name || '',
  type: f.type || '',
  description: f.description || '',
  is_active: Boolean(f.is_active)
})

const isDirty = computed(() => snapshot(form.value) !== savedJson.value)

const applyAgent = (a) => {
  form.value = {
    id: a?.id ?? null,
    name: a?.name || '',
    type: a?.type || 'custom',
    description: a?.description || '',
    is_active: a ? Boolean(a.is_active) : true
  }
  savedJson.value = snapshot(form.value)
}

watch(
    () => [props.agentId, props.agent],
    ([id, obj]) => {
      if (!id) {
        token.value = ''
        applyAgent(null)
        return
      }
      if (obj && obj.id === id) {
        // После создания агента сохраняем показанный токен и введённые данные
        if (form.value.id === id && token.value) return
        if (form.value.id === id) {
          savedJson.value = snapshot(form.value)
          return
        }
        applyAgent(obj)
      }
    },
    { immediate: true }
)

const save = async () => {
  const name = form.value.name.trim()
  if (!name) {
    message.warning(t.value.agents.nameRequired)
    return
  }

  const payload = {
    name,
    type: (form.value.type || 'custom').trim() || 'custom',
    description: form.value.description?.trim() || null,
    is_active: Boolean(form.value.is_active)
  }

  saving.value = true
  try {
    if (isNew.value) {
      const res = await agentsApi.create(payload)
      form.value.id = res.id
      form.value.type = payload.type
      form.value.description = payload.description || ''
      savedJson.value = snapshot(form.value)
      if (res?.token) token.value = res.token
      message.success(t.value.agents.saved)
      emit('saved', res)
    } else {
      const res = await agentsApi.update(form.value.id, payload)
      form.value.type = payload.type
      form.value.description = payload.description || ''
      savedJson.value = snapshot(form.value)
      message.success(t.value.agents.saved)
      emit('saved', res?.id ? res : { id: form.value.id })
    }
  } catch (err) {
    message.error(err.message)
  } finally {
    saving.value = false
  }
}

const rotateToken = async () => {
  if (isNew.value) return
  rotating.value = true
  try {
    const res = await agentsApi.rotateToken(form.value.id)
    token.value = res.token
    message.success(t.value.agents.tokenRotated)
  } catch (err) {
    message.error(err.message)
  } finally {
    rotating.value = false
  }
}

const copyToken = async () => {
  try {
    await navigator.clipboard.writeText(token.value)
    message.success(t.value.agents.copied)
  } catch {
    message.error(t.value.agents.copyToken)
  }
}
</script>
