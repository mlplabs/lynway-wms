<template>
  <aside class="split-aside">
    <div class="aside-head">
      <div style="min-width: 0">
        <div style="font-size: 15px; font-weight: 600; white-space: nowrap; overflow: hidden; text-overflow: ellipsis">
          {{ isNew ? t.manufacturers.newManufacturer : form.name }}
        </div>
        <div v-if="!isNew" class="mono" style="font-size: 12px; color: var(--accent-primary)">
          #{{ form.id }}
        </div>
      </div>

      <n-button quaternary circle size="small" @click="$emit('close')">
        <template #icon><n-icon><CloseOutline /></n-icon></template>
      </n-button>
    </div>

    <div class="aside-body">
      <n-form label-placement="top" size="small" @submit.prevent="save">
        <n-form-item :label="t.manufacturers.fieldName">
          <n-input v-model:value="form.name" autofocus :disabled="saving" />
        </n-form-item>
      </n-form>
    </div>

    <div class="aside-foot">
      <n-button size="small" @click="$emit('close')">{{ t.common.cancel }}</n-button>
      <n-button size="small" type="primary" :loading="saving" @click="save">{{ t.common.save }}</n-button>
    </div>
  </aside>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import { NButton, NIcon, NForm, NFormItem, NInput, useMessage } from 'naive-ui'
import { CloseOutline } from '@vicons/ionicons5'
import { catalogApi } from '@/api/catalog'
import { useI18n } from '@/composables/useI18n'

const props = defineProps({
  manufacturer: Object
})
const emit = defineEmits(['close', 'saved'])

const { t } = useI18n()
const message = useMessage()

const isNew = computed(() => !props.manufacturer?.id)
const saving = ref(false)
const form = ref({ id: null, name: '' })

watch(
    () => props.manufacturer,
    (val) => {
      form.value = val ? { id: val.id, name: val.name } : { id: null, name: '' }
    },
    { immediate: true }
)

const save = async () => {
  const name = form.value.name.trim()
  if (!name) return

  saving.value = true
  try {
    const saved = isNew.value
        ? await catalogApi.resolveManufacturer(name)
        : await catalogApi.updateManufacturer(form.value.id, { name })

    message.success(t.value.manufacturers.savedMsg)
    emit('saved', saved)
  } catch (err) {
    message.error(err.message)
  } finally {
    saving.value = false
  }
}
</script>
