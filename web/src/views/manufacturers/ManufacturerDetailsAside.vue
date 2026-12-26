<template>
  <aside class="split-aside">
    <div class="aside-head">
      <div style="min-width: 0">
        <div style="display: flex; align-items: center; gap: 6px; font-size: 15px; font-weight: 600">
          <span style="white-space: nowrap; overflow: hidden; text-overflow: ellipsis">
            {{ isNew ? t.manufacturers.newManufacturer : form.name }}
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
          <n-form-item :label="t.manufacturers.fieldName">
            <n-input v-model:value="form.name" autofocus :disabled="saving" />
          </n-form-item>
        </n-form>
      </div>
    </n-spin>

    <div class="aside-foot">
      <n-popconfirm
          v-if="manufacturerId"
          :positive-text="t.common.delete"
          :negative-text="t.common.cancel"
          @positive-click="handleDelete"
      >
        <template #trigger>
          <n-button size="small" type="error" secondary :loading="deleting" style="margin-right: auto">
            <template #icon><n-icon><TrashOutline /></n-icon></template>
            {{ t.common.delete }}
          </n-button>
        </template>
        {{ t.common.confirmDelete }}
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
import { NPopconfirm, NButton, NIcon, NSpin, NForm, NFormItem, NInput, useMessage } from 'naive-ui'
import { CloseOutline, TrashOutline } from '@vicons/ionicons5'
import { catalogApi } from '@/api/catalog'
import { useI18n } from '@/composables/useI18n'

const props = defineProps({
  manufacturer: Object,
  manufacturerId: [Number, String, null]
})
const emit = defineEmits(['close', 'saved', 'deleted'])

const deleting = ref(false)

const handleDelete = async () => {
  if (!props.manufacturerId) return
  deleting.value = true
  try {
    await catalogApi.deleteManufacturer(props.manufacturerId)
    emit('deleted', props.manufacturerId)
  } catch (err) {
    message.error(t.value.errors?.[err.code] || err.message)
  } finally {
    deleting.value = false
  }
}
const { t } = useI18n()
const message = useMessage()

const isNew = computed(() => !props.manufacturerId && !props.manufacturer?.id)
const loading = ref(false)
const saving = ref(false)
const form = ref({ id: null, name: '' })
const savedName = ref('')

const isDirty = computed(() => form.value.name.trim() !== savedName.value)

watch(
    () => [props.manufacturerId, props.manufacturer],
    async ([id, obj]) => {
      if (obj) {
        form.value = { id: obj.id, name: obj.name || '' }
        savedName.value = (obj.name || '').trim()
        return
      }
      if (!id) {
        form.value = { id: null, name: '' }
        savedName.value = ''
        return
      }
      loading.value = true
      try {
        const res = await catalogApi.getManufacturer(id)
        form.value = { id: res.id, name: res.name || '' }
        savedName.value = (res.name || '').trim()
      } catch (err) {
        message.error(err.message)
      } finally {
        loading.value = false
      }
    },
    { immediate: true }
)

const save = async () => {
  const name = form.value.name.trim()
  if (!name || !isDirty.value) return

  saving.value = true
  try {
    const saved = isNew.value
        ? await catalogApi.resolveManufacturer(name)
        : await catalogApi.updateManufacturer(form.value.id, { name })

    if (saved?.id) form.value.id = saved.id
    savedName.value = name
    message.success(t.value.manufacturers.savedMsg)
    emit('saved', saved)
  } catch (err) {
    message.error(err.message)
  } finally {
    saving.value = false
  }
}
</script>

