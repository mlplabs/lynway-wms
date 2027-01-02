<template>
  <div class="settings-page">
    <div class="settings-main">
      <div class="settings-head">
        <h1 class="settings-title">{{ t.settings.title }}</h1>
        <p class="settings-subtitle">{{ t.settings.subtitle }}</p>
      </div>

      <n-spin :show="optionsLoading">
        <div class="settings-groups">
          <section class="surface-card settings-card">
            <n-popconfirm
                v-if="printExpanded && printDirty"
                :positive-text="t.settings.actions.save"
                :negative-text="t.settings.confirm.collapseStay"
                @positive-click="saveAndCollapsePrint"
            >
              <template #trigger>
                <div class="settings-card-head settings-card-head-clickable" role="button" tabindex="0">
                  <div class="settings-card-title-wrap">
                    <h2 class="settings-card-title">{{ t.settings.groups.print.title }}</h2>
                    <p class="settings-card-description">{{ t.settings.groups.print.description }}</p>
                  </div>
                  <n-icon class="settings-chevron expanded"><ChevronDownOutline /></n-icon>
                </div>
              </template>
              <div class="settings-confirm-content">
                <div class="settings-confirm-title">{{ t.settings.confirm.collapseTitle }}</div>
                <div class="settings-confirm-text">{{ t.settings.confirm.collapseText }}</div>
              </div>
            </n-popconfirm>

            <div
                v-else
                class="settings-card-head settings-card-head-clickable"
                role="button"
                tabindex="0"
                :aria-label="printExpanded ? t.settings.actions.collapse : t.settings.actions.expand"
                @click="togglePrint"
                @keydown.enter.prevent="togglePrint"
                @keydown.space.prevent="togglePrint"
            >
              <div class="settings-card-title-wrap">
                <h2 class="settings-card-title">{{ t.settings.groups.print.title }}</h2>
                <p class="settings-card-description">{{ t.settings.groups.print.description }}</p>
              </div>
              <n-icon :class="['settings-chevron', { expanded: printExpanded }]">
                <ChevronDownOutline />
              </n-icon>
            </div>

            <div v-if="printExpanded" class="settings-card-body">
              <PrintSettingsCard
                  ref="printCardRef"
                  :printers="store.printers"
                  :templates="templates"
                  @dirty-change="printDirty = $event"
              />
            </div>
          </section>
        </div>
      </n-spin>
    </div>
    <!-- Правый сайдбар раздела появится здесь как соседний .split-aside. -->
  </div>
</template>

<script setup>
import { onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { NIcon, NPopconfirm, NSpin, useMessage } from 'naive-ui'
import { ChevronDownOutline } from '@vicons/ionicons5'
import { useAppStore } from '@/stores/app'
import { useI18n } from '@/composables/useI18n'
import { printTemplatesApi } from '@/api/printTemplates'
import PrintSettingsCard from './PrintSettingsCard.vue'

const GROUPS_STORAGE_KEY = 'wms_settings_groups_expanded'

const route = useRoute()
const store = useAppStore()
const { t } = useI18n()
const message = useMessage()

const templates = ref([])
const optionsLoading = ref(false)
const printDirty = ref(false)
const printCardRef = ref(null)

function readStoredExpanded() {
  try {
    const raw = JSON.parse(localStorage.getItem(GROUPS_STORAGE_KEY) || '{}')
    return raw && typeof raw === 'object' ? raw : {}
  } catch {
    return {}
  }
}

function persistExpanded(groups) {
  try {
    localStorage.setItem(GROUPS_STORAGE_KEY, JSON.stringify(groups))
  } catch {
    // localStorage may be unavailable
  }
}

function initialPrintExpanded() {
  if (route.query.section === 'print') {
    const stored = readStoredExpanded()
    stored.print = true
    persistExpanded(stored)
    return true
  }
  const stored = readStoredExpanded()
  return typeof stored.print === 'boolean' ? stored.print : false
}

const printExpanded = ref(initialPrintExpanded())

function setPrintExpanded(value) {
  printExpanded.value = value
  const stored = readStoredExpanded()
  stored.print = value
  persistExpanded(stored)
}

function togglePrint() {
  if (printExpanded.value && printDirty.value) return
  setPrintExpanded(!printExpanded.value)
  if (!printExpanded.value) printDirty.value = false
}

async function saveAndCollapsePrint() {
  const saved = await printCardRef.value?.save()
  if (!saved) return
  printDirty.value = false
  setPrintExpanded(false)
}

watch(
    () => route.query.section,
    (section) => {
      if (section === 'print' && !printExpanded.value) {
        setPrintExpanded(true)
      }
    }
)

async function loadOptions() {
  optionsLoading.value = true
  try {
    const result = await printTemplatesApi.list()
    templates.value = Array.isArray(result) ? result : []
  } catch (err) {
    templates.value = []
    message.error(err?.message || t.value.settings.loadError)
  } finally {
    optionsLoading.value = false
  }
}

onMounted(loadOptions)
</script>

<style scoped>
.settings-page {
  display: flex;
  align-items: flex-start;
  gap: 16px;
  width: 100%;
}

.settings-main {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.settings-head {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.settings-title {
  font-size: 20px;
  font-weight: 700;
}

.settings-subtitle {
  font-size: 13px;
  color: var(--text-secondary);
}

.settings-groups {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.settings-card {
  padding: 0;
  overflow: hidden;
}

.settings-card-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  padding: 18px 20px;
  border-radius: 8px;
  transition: background-color 0.15s;
}

.settings-card-head-clickable {
  cursor: pointer;
  user-select: none;
  outline: none;
}

.settings-card-head-clickable:hover,
.settings-card-head-clickable:focus-visible {
  background: var(--bg-elevated);
}

.settings-card-title-wrap {
  display: flex;
  flex-direction: column;
  gap: 4px;
  min-width: 0;
}

.settings-card-title {
  font-size: 16px;
  font-weight: 600;
  line-height: 1.3;
}

.settings-card-description {
  font-size: 13px;
  color: var(--text-secondary);
  line-height: 1.4;
}

.settings-chevron {
  flex-shrink: 0;
  color: var(--text-muted);
  transition: transform 0.15s;
}

.settings-chevron.expanded {
  transform: rotate(180deg);
}

.settings-card-body {
  padding: 18px 20px 20px;
  border-top: 1px solid var(--border-subtle);
}

.settings-confirm-content {
  max-width: 320px;
}

.settings-confirm-title {
  font-size: 13px;
  font-weight: 600;
  margin-bottom: 4px;
}

.settings-confirm-text {
  font-size: 12px;
  color: var(--text-secondary);
}

@media (max-width: 640px) {
  .settings-card-head {
    padding: 14px 16px;
  }

  .settings-card-body {
    padding: 14px 16px 16px;
  }
}
</style>
