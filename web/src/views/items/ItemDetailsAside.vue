<template>
  <aside class="split-aside">
    <div class="aside-head">
      <div style="min-width: 0">
        <div style="font-size: 15px; font-weight: 600; white-space: nowrap; overflow: hidden; text-overflow: ellipsis">
          {{ isNew ? t.items.newItem : form.name }}
        </div>
        <div v-if="!isNew && form.sku" class="mono" style="font-size: 12px; color: var(--accent-primary)">
          {{ form.sku }}
        </div>
      </div>

      <n-button quaternary circle size="small" @click="$emit('close')">
        <template #icon><n-icon><CloseOutline /></n-icon></template>
      </n-button>
    </div>

    <n-spin :show="loadingDetails" style="flex: 1; min-height: 0; display: flex; flex-direction: column">
      <n-tabs
          type="line"
          size="small"
          animated
          :tabs-padding="18"
          style="flex: 1; min-height: 0; display: flex; flex-direction: column"
          pane-style="flex: 1; overflow-y: auto; padding: 14px 18px"
      >
        <!-- Вкладка 1: Основное -->
        <n-tab-pane name="general" :tab="t.items.tabGeneral">
          <n-form label-placement="top" size="small">
            <n-form-item :label="t.items.fieldName">
              <n-input v-model:value="form.name" />
            </n-form-item>

            <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 10px">
              <n-form-item :label="t.items.fieldSku">
                <n-input v-model:value="form.sku" class="mono" />
              </n-form-item>
              <n-form-item label="Barcode">
                <n-input v-model:value="form.barcode" class="mono" />
              </n-form-item>
            </div>

            <n-form-item :label="t.items.fieldManufacturer">
              <n-auto-complete
                  v-model:value="form.manufacturer_name"
                  :options="manufacturerOptions"
                  :loading="searchingMfg"
                  clearable
                  @update:value="onManufacturerInput"
                  @select="onManufacturerSelect"
              />
            </n-form-item>

            <n-form-item :label="t.items.fieldTags">
              <n-dynamic-tags v-model:value="form.tags" />
            </n-form-item>

            <n-form-item :label="t.items.fieldDescription">
              <n-input
                  v-model:value="form.description"
                  type="textarea"
                  :autosize="{ minRows: 3, maxRows: 8 }"
              />
            </n-form-item>
          </n-form>
        </n-tab-pane>

        <!-- Вкладка 2: Фотографии (максимум 6, сетка 3x2) -->
        <n-tab-pane name="media" :tab="`${t.items.tabMedia} (${form.images.length}/6)`">
          <div v-if="isNew" style="padding: 16px 0; font-size: 13px; color: var(--text-secondary)">
            {{ t.items.saveFirstForMedia }}
          </div>
          <n-image-group v-else>
            <div style="display: grid; grid-template-columns: repeat(3, 1fr); gap: 8px">
              <div v-for="img in form.images" :key="img.id" class="media-tile">
                <AuthImage :src="catalogApi.getImageFileUrl(form.id, img.id)" />
                <div class="media-actions">
                  <button type="button" class="danger" @click.stop="removeImage(img.id)">×</button>
                </div>
              </div>

              <label v-if="form.images.length < 6" class="media-upload-tile">
                <input type="file" accept="image/jpeg,image/png,image/webp" hidden :disabled="uploading" @change="onFileSelect" />
                <span>{{ uploading ? '...' : `+ ${t.items.uploadPhoto}` }}</span>
              </label>
            </div>
          </n-image-group>
        </n-tab-pane>

        <!-- Вкладка 3: Наличие -->
        <n-tab-pane v-if="!isNew" name="stock" :tab="`${t.items.tabStock} (${form.total_available ?? 0})`">
          <div style="display: flex; flex-direction: column; gap: 8px">
            <div
                v-if="!form.locations.length"
                style="padding: 16px 0; text-align: center; color: var(--text-muted); font-size: 13px"
            >
              0
            </div>
            <div
                v-for="(loc, i) in form.locations"
                :key="i"
                class="surface-card"
                style="padding: 10px 12px; display: flex; justify-content: space-between; align-items: center"
            >
              <div>
                <div class="mono" style="font-size: 13px; font-weight: 600">
                  {{ loc.cell_name || loc.container_name || '—' }}
                </div>
                <div style="font-size: 12px; color: var(--text-secondary)">
                  {{ [loc.zone_name, loc.container_name && loc.cell_name ? loc.container_name : null].filter(Boolean).join(' • ') }}
                </div>
              </div>
              <span class="mono" style="font-weight: 700">{{ loc.quantity }}</span>
            </div>
          </div>
        </n-tab-pane>
      </n-tabs>
    </n-spin>

    <div class="aside-foot">
      <n-button size="small" @click="$emit('close')">{{ t.common.cancel }}</n-button>
      <n-button size="small" type="primary" :loading="saving" @click="saveItem">{{ t.common.save }}</n-button>
    </div>
  </aside>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import {
  NButton, NIcon, NSpin, NTabs, NTabPane, NForm, NFormItem,
  NInput, NAutoComplete, NDynamicTags, useMessage
} from 'naive-ui'
import { CloseOutline } from '@vicons/ionicons5'
import { catalogApi } from '@/api/catalog'
import { useI18n } from '@/composables/useI18n'
import AuthImage from '@/components/common/AuthImage.vue'

const props = defineProps({
  itemId: [Number, String, null],
  initialManufacturers: Array
})
const emit = defineEmits(['close', 'saved'])

const { t } = useI18n()
const message = useMessage()

const isNew = computed(() => !props.itemId)
const loadingDetails = ref(false)
const saving = ref(false)
const uploading = ref(false)
const searchingMfg = ref(false)
const mfgList = ref([])

const emptyForm = () => ({
  id: null,
  sku: '',
  barcode: '',
  name: '',
  description: '',
  manufacturer_id: null,
  manufacturer_name: '',
  tags: [],
  attributes: {},
  images: [],
  total_available: 0,
  locations: []
})

const form = ref(emptyForm())

watch(
    () => props.itemId,
    async (id) => {
      if (!id) {
        form.value = emptyForm()
        mfgList.value = []
        return
      }
      loadingDetails.value = true
      try {
        const details = await catalogApi.getItemDetails(id)
        form.value = {
          ...emptyForm(),
          ...details,
          description: details.description || '',
          tags: details.tags || [],
          attributes: details.attributes && !Array.isArray(details.attributes) ? details.attributes : {},
          images: details.images || [],
          locations: details.locations || []
        }
        mfgList.value =
            details.manufacturer_id && details.manufacturer_name
                ? [{ id: details.manufacturer_id, name: details.manufacturer_name }]
                : []
      } catch (err) {
        message.error(err.message)
      } finally {
        loadingDetails.value = false
      }
    },
    { immediate: true }
)

const manufacturerOptions = computed(() =>
    mfgList.value.map((m) => ({ label: m.name, value: m.name, id: m.id }))
)

const onManufacturerInput = async (val) => {
  form.value.manufacturer_id = null
  const q = (val || '').trim()
  if (!q) {
    mfgList.value = []
    return
  }
  searchingMfg.value = true
  try {
    const res = await catalogApi.suggestManufacturers(q, 15)
    mfgList.value = Array.isArray(res) ? res : []
    const exact = mfgList.value.find((m) => m.name.toLowerCase() === q.toLowerCase())
    if (exact) form.value.manufacturer_id = exact.id
  } finally {
    searchingMfg.value = false
  }
}

const onManufacturerSelect = (val) => {
  const found = mfgList.value.find((m) => m.name === val)
  form.value.manufacturer_id = found ? found.id : null
}

const saveItem = async () => {
  if (!form.value.name.trim()) return
  saving.value = true
  try {
    let manufacturerId = form.value.manufacturer_id || null
    const mfgName = (form.value.manufacturer_name || '').trim()

    if (mfgName && !manufacturerId) {
      const mfg = await catalogApi.resolveManufacturer(mfgName)
      manufacturerId = mfg?.id || null
      form.value.manufacturer_id = manufacturerId
    }

    const payload = {
      name: form.value.name.trim(),
      sku: form.value.sku.trim(),
      barcode: form.value.barcode.trim(),
      description: form.value.description.trim(),
      manufacturer_id: manufacturerId,
      tags: form.value.tags,
      attributes: form.value.attributes && !Array.isArray(form.value.attributes) ? form.value.attributes : {}
    }

    const saved = isNew.value
        ? await catalogApi.createItem(payload)
        : await catalogApi.updateItem(form.value.id, payload)

    message.success(t.value.items.savedMsg)
    emit('saved', saved)
  } catch (err) {
    message.error(err.message)
  } finally {
    saving.value = false
  }
}

const onFileSelect = async (e) => {
  const file = e.target.files?.[0]
  if (!file || isNew.value) return
  uploading.value = true
  try {
    const img = await catalogApi.uploadImage(form.value.id, file)
    if (img) form.value.images.push(img)
    emit('saved')
  } catch (err) {
    message.error(err.message)
  } finally {
    uploading.value = false
    e.target.value = ''
  }
}

const removeImage = async (imgId) => {
  try {
    await catalogApi.deleteImage(form.value.id, imgId)
    form.value.images = form.value.images.filter((i) => i.id !== imgId)
    emit('saved')
  } catch (err) {
    message.error(err.message)
  }
}
</script>
