<template>
  <aside class="split-aside">
    <div class="aside-head">
      <div style="min-width: 0">
        <div style="display: flex; align-items: center; gap: 6px; font-size: 15px; font-weight: 600">
          <span style="white-space: nowrap; overflow: hidden; text-overflow: ellipsis">
            {{ isNew ? t.items.newItem : form.name }}
          </span>
          <span v-if="isDirty" class="dot warning" style="flex-shrink: 0" />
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
              <n-auto-complete
                  v-model:value="form.name"
                  :options="nameOptions"
                  :loading="searchingName"
                  clearable
                  @update:value="onNameInput"
              />
            </n-form-item>

            <div style="display: grid; grid-template-columns: 1fr 1fr; gap: 10px">
              <n-form-item :label="t.items.fieldSku">
                <n-input v-model:value="form.sku" class="mono" />
              </n-form-item>
              <n-form-item :label="t.items.fieldBarcode">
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
              <n-dynamic-tags v-model:value="form.tags">
                <template #input="{ submit, deactivate }">
                  <n-auto-complete
                      ref="tagInputRef"
                      v-model:value="tagInputValue"
                      size="small"
                      style="width: 150px"
                      :options="tagOptions"
                      :get-show="() => tagOptions.length > 0"
                      @update:value="onTagInput"
                      @select="(val) => onTagSelect(val, submit)"
                      @keyup.enter="onTagEnter(submit)"
                      @blur="deactivate"
                  />
                </template>
              </n-dynamic-tags>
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
              <div style="min-width: 0">
                <div class="mono" style="font-size: 13px; font-weight: 600">
                  {{ loc.cell_name || loc.container_name || '—' }}
                </div>
                <div style="font-size: 12px; color: var(--text-secondary)">
                  {{ [loc.zone_name, loc.container_name && loc.cell_name ? loc.container_name : null].filter(Boolean).join(' • ') }}
                </div>
                <div
                    v-if="loc.lot_name || loc.serial_name"
                    class="mono"
                    style="font-size: 11px; color: var(--text-muted); margin-top: 2px"
                >
                  <span v-if="loc.lot_name">{{ t.items.fieldLot }}: {{ loc.lot_name }}</span>
                  <span v-if="loc.lot_name && loc.serial_name"> • </span>
                  <span v-if="loc.serial_name">{{ t.items.fieldSerial }}: {{ loc.serial_name }}</span>
                </div>
              </div>
              <span class="mono" style="font-weight: 700; flex-shrink: 0">{{ loc.quantity }}</span>
            </div>
          </div>
        </n-tab-pane>
      </n-tabs>
    </n-spin>

    <div class="aside-foot">
      <n-popconfirm
          v-if="itemId"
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
          @click="saveItem"
      >
        {{ t.common.save }}
      </n-button>
    </div>

  </aside>
</template>

<script setup>
import { ref, computed, watch, nextTick, onBeforeUnmount } from 'vue'
import {
  NPopconfirm, NButton, NIcon, NSpin, NTabs, NTabPane, NForm, NFormItem,
  NInput, NAutoComplete, NDynamicTags, NImageGroup, useMessage
} from 'naive-ui'
import { CloseOutline, TrashOutline } from '@vicons/ionicons5'
import { catalogApi } from '@/api/catalog'
import { useI18n } from '@/composables/useI18n'
import AuthImage from '@/components/common/AuthImage.vue'

const props = defineProps({
  itemId: [Number, String, null],
  initialManufacturers: Array
})

const deleting = ref(false)
const handleDelete = async () => {
  if (!props.itemId) return
  deleting.value = true
  try {
    await catalogApi.deleteItem(props.itemId)
    emit('deleted', props.itemId)
  } catch (err) {
    message.error(t.value.errors?.[err.code] || err.message)
  } finally {
    deleting.value = false
  }
}

const emit = defineEmits(['close', 'saved', 'deleted'])

const { t } = useI18n()
const message = useMessage()

const isNew = computed(() => !props.itemId)
const loadingDetails = ref(false)
const saving = ref(false)
const uploading = ref(false)

// Подсказки производителя
const searchingMfg = ref(false)
const mfgList = ref([])

// Подсказки наименования
const searchingName = ref(false)
const nameSuggestions = ref([])
let nameTimer = null

// Подсказки тегов
const tagInputRef = ref(null)
const tagInputValue = ref('')
const tagSuggestions = ref([])
let tagTimer = null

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
const savedSnapshot = ref('')

const buildSnapshot = (f) =>
    JSON.stringify({
      name: (f.name || '').trim(),
      sku: (f.sku || '').trim(),
      barcode: (f.barcode || '').trim(),
      description: (f.description || '').trim(),
      manufacturer_name: (f.manufacturer_name || '').trim(),
      tags: Array.isArray(f.tags) ? [...f.tags] : []
    })

const isDirty = computed(() => buildSnapshot(form.value) !== savedSnapshot.value)

watch(
    () => props.itemId,
    async (id) => {
      if (!id) {
        form.value = emptyForm()
        mfgList.value = []
        nameSuggestions.value = []
        savedSnapshot.value = buildSnapshot(form.value)
        return
      }
      loadingDetails.value = true
      try {
        const details = await catalogApi.getItemDetails(id)
        form.value = {
          ...emptyForm(),
          ...details,
          description: details.description || '',
          manufacturer_name: details.manufacturer_name || '',
          tags: details.tags || [],
          attributes: details.attributes && !Array.isArray(details.attributes) ? details.attributes : {},
          images: details.images || [],
          locations: details.locations || []
        }
        mfgList.value =
            details.manufacturer_id && details.manufacturer_name
                ? [{ id: details.manufacturer_id, name: details.manufacturer_name }]
                : []
        savedSnapshot.value = buildSnapshot(form.value)
      } catch (err) {
        message.error(err.message)
      } finally {
        loadingDetails.value = false
      }
    },
    { immediate: true }
)

// === Подсказки для поля "Наименование" ===
const nameOptions = computed(() =>
    nameSuggestions.value
        .filter((item) => item.id !== form.value.id)
        .map((item) => ({
          label: item.sku ? `${item.name} (${item.sku})` : item.name,
          value: item.name
        }))
)

const onNameInput = (val) => {
  clearTimeout(nameTimer)
  const q = (val || '').trim()
  if (!q) {
    nameSuggestions.value = []
    return
  }
  nameTimer = setTimeout(async () => {
    searchingName.value = true
    try {
      nameSuggestions.value = await catalogApi.suggestItems(q, 10)
    } catch {
      nameSuggestions.value = []
    } finally {
      searchingName.value = false
    }
  }, 200)
}

// === Подсказки для поля "Теги" ===
const tagOptions = computed(() => {
  const existing = new Set((form.value.tags || []).map((tag) => tag.toLowerCase()))
  return tagSuggestions.value
      .map((item) => (typeof item === 'string' ? item : item?.name || item?.tag || ''))
      .filter((tag) => tag && !existing.has(tag.toLowerCase()))
      .map((tag) => ({ label: tag, value: tag }))
})

const fetchTagSuggestions = async (q) => {
  const query = (q || '').trim()
  if (!query) {
    tagSuggestions.value = []
    return
  }
  try {
    tagSuggestions.value = await catalogApi.suggestTags(query, 10)
  } catch {
    tagSuggestions.value = []
  }
}

watch(tagInputRef, (el) => {
  if (el) {
    tagInputValue.value = ''
    tagSuggestions.value = []
    nextTick(() => el.focus?.())
  }
})

const onTagInput = (val) => {
  clearTimeout(tagTimer)
  tagTimer = setTimeout(() => {
    fetchTagSuggestions(val)
  }, 150)
}

const onTagSelect = (val, submit) => {
  const clean = (val || '').trim()
  if (clean) submit(clean)
  tagInputValue.value = ''
}

const onTagEnter = (submit) => {
  const clean = (tagInputValue.value || '').trim()
  if (clean) submit(clean)
  tagInputValue.value = ''
}

// === Подсказки для поля "Производитель" ===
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
    mfgList.value = await catalogApi.suggestManufacturers(q, 10)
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
  if (!form.value.name.trim() || !isDirty.value) return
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

    if (saved?.id) form.value.id = saved.id
    savedSnapshot.value = buildSnapshot(form.value)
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

onBeforeUnmount(() => {
  clearTimeout(nameTimer)
  clearTimeout(tagTimer)
})
</script>
