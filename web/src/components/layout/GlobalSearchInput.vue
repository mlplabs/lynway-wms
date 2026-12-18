<template>
  <n-popover
      :show="open"
      trigger="manual"
      placement="bottom-start"
      :show-arrow="false"
      style="padding: 6px"
      @clickoutside="open = false"
  >
    <template #trigger>
      <n-input
          ref="inputRef"
          v-model:value="query"
          clearable
          style="width: 100%; max-width: 460px"
          :placeholder="t.topbar.searchPlaceholder"
          @focus="open = true"
          @input="open = true"
          @keydown.down.prevent="move(1)"
          @keydown.up.prevent="move(-1)"
          @keydown.enter.prevent="selectActive"
          @keydown.esc="open = false"
      >
        <template #prefix><n-icon><SearchOutline /></n-icon></template>
        <template #suffix>
          <span class="mono desktop-only" style="font-size: 11px; color: var(--text-muted)">Ctrl+/</span>
        </template>
      </n-input>
    </template>

    <div class="search-dropdown">
      <div v-if="!results.length" style="padding: 16px; text-align: center; color: var(--text-muted); font-size: 13px">
        {{ t.search.empty }}
      </div>
      <div
          v-for="(item, idx) in results"
          :key="item.id"
          :class="['search-row', { active: idx === activeIdx }]"
          @mouseenter="activeIdx = idx"
          @click="choose(item)"
      >
        <div style="display: flex; align-items: center; gap: 8px; min-width: 0">
          <span class="type-pill mono">{{ t.search.types[item.type] }}</span>
          <span class="row-title">{{ item.title }}</span>
        </div>
        <span class="row-meta mono">{{ item.meta }}</span>
      </div>
    </div>
  </n-popover>
</template>

<script setup>
import { ref, computed, watch, onMounted, onBeforeUnmount } from 'vue'
import { useRouter } from 'vue-router'
import { NPopover, NInput, NIcon } from 'naive-ui'
import { SearchOutline } from '@vicons/ionicons5'
import { useI18n } from '@/composables/useI18n'

const router = useRouter()
const { t } = useI18n()

const inputRef = ref(null)
const query = ref('')
const open = ref(false)
const activeIdx = ref(0)

const mockItems = [
  { id: 'i-1', type: 'item', title: 'Контроллер ПЛК-110', meta: 'ART-00412 • 14 шт', route: '/items' },
  { id: 'c-1', type: 'cell', title: '01-02-04-01-02', meta: 'Зона хранения А', route: '/topology' },
  { id: 't-1', type: 'container', title: 'CNT-00089', meta: '01-02-04-01-02', route: '/containers' }
]

const results = computed(() => {
  const q = query.value.trim().toLowerCase()
  return q ? mockItems.filter((e) => e.title.toLowerCase().includes(q) || e.meta.toLowerCase().includes(q)) : mockItems
})

watch(results, () => { activeIdx.value = 0 })

const move = (d) => {
  if (results.value.length) activeIdx.value = (activeIdx.value + d + results.value.length) % results.value.length
}
const selectActive = () => results.value[activeIdx.value] && choose(results.value[activeIdx.value])
const choose = (item) => {
  open.value = false
  router.push({ path: item.route, query: { focus: item.id } })
}

const onKey = (e) => {
  if ((e.ctrlKey || e.metaKey) && e.code === 'Slash') {
    e.preventDefault()
    inputRef.value?.focus()
  }
}

onMounted(() => window.addEventListener('keydown', onKey))
onBeforeUnmount(() => window.removeEventListener('keydown', onKey))
</script>
