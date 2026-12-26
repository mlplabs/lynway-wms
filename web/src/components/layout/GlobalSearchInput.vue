<template>
  <n-popover
      :show="expanded && Boolean(query.trim())"
      trigger="manual"
      placement="bottom-end"
      :show-arrow="false"
      :auto-focus="false"
      style="padding: 6px"
      @clickoutside="collapseSearch"
  >
    <template #trigger>
      <div style="display: inline-flex; align-items: center; justify-content: flex-end">
        <button
            v-show="!expanded"
            type="button"
            class="chip-btn"
            style="width: 30px; height: 30px; padding: 0; justify-content: center; color: var(--text-secondary)"
            @click="expandSearch"
        >
          <n-icon size="16"><SearchOutline /></n-icon>
        </button>

        <n-input
            v-show="expanded"
            ref="inputRef"
            v-model:value="query"
            size="small"
            clearable
            style="width: 380px; max-width: calc(100vw - 180px)"
            :placeholder="t.topbar.searchPlaceholder"
            @update:value="onQueryInput"
            @clear="resetSearch"
            @keydown="onInputKeydown"
        >
          <template #prefix><n-icon><SearchOutline /></n-icon></template>
          <template #suffix>
            <span class="mono desktop-only" style="font-size: 11px; color: var(--text-muted)">Esc</span>
          </template>
        </n-input>
      </div>
    </template>

    <div class="search-dropdown">
      <div v-if="loading" style="padding: 16px; text-align: center; color: var(--text-muted); font-size: 13px">
        ...
      </div>
      <div v-else-if="!results.length" style="padding: 16px; text-align: center; color: var(--text-muted); font-size: 13px">
        {{ t.search.empty }}
      </div>
      <div
          v-else
          v-for="(hit, idx) in results"
          :key="`${hit.type}-${hit.id}-${hit.name}`"
          :class="['search-row', { active: idx === activeIdx }]"
          @mouseenter="activeIdx = idx"
          @mousedown.prevent="choose(hit)"
      >
        <div style="display: flex; align-items: center; gap: 8px; min-width: 0">
          <span class="type-pill mono">{{ t.search.types[hit.type] || hit.type }}</span>
          <n-tooltip placement="left" :delay="400">
            <template #trigger>
              <span class="row-title">{{ hit.name }}</span>
            </template>
            {{ hit.name }}
          </n-tooltip>
        </div>
        <span class="row-meta mono">{{ formatMeta(hit) }}</span>
      </div>
    </div>
  </n-popover>
</template>


<script setup>
import { ref, watch, nextTick, onMounted, onBeforeUnmount } from 'vue'
import { useRouter } from 'vue-router'
import { NTooltip, NPopover, NInput, NIcon } from 'naive-ui'
import { SearchOutline } from '@vicons/ionicons5'
import { api } from '@/api/client'
import { useI18n } from '@/composables/useI18n'

const router = useRouter()
const { t } = useI18n()

const inputRef = ref(null)
const expanded = ref(false)
const query = ref('')
const loading = ref(false)
const results = ref([])
const activeIdx = ref(0)

let debounceTimer = null
let requestSeq = 0

const SEARCH_ENDPOINTS = [
  '/items/barcodes/search',
  '/items/search',
  '/items/tags/search',
  '/manufacturers/search',
  '/storage/search'
]

const extractHits = (res) => {
  if (Array.isArray(res)) return res
  if (res && Array.isArray(res.items)) return res.items
  return []
}

const resetSearch = () => {
  clearTimeout(debounceTimer)
  requestSeq++
  query.value = ''
  results.value = []
  loading.value = false
}

const expandSearch = async () => {
  expanded.value = true
  await nextTick()
  inputRef.value?.focus?.()
}

const collapseSearch = () => {
  expanded.value = false
  resetSearch()
  inputRef.value?.blur?.()
}

const onQueryInput = (val) => {
  clearTimeout(debounceTimer)

  const q = (val || '').trim()
  if (!q) {
    resetSearch()
    return
  }

  loading.value = true
  debounceTimer = setTimeout(async () => {
    const seq = ++requestSeq
    try {
      const settled = await Promise.allSettled(
          SEARCH_ENDPOINTS.map((url) => api.get(url, { params: { q, l: 5 } }))
      )
      if (seq !== requestSeq) return

      const merged = []
      const seenItemIds = new Set()

      for (const item of settled) {
        if (item.status !== 'fulfilled') continue
        for (const hit of extractHits(item.value)) {
          if (!hit || !hit.type) continue
          if ((hit.type === 'barcode' || hit.type === 'item') && hit.id) {
            if (seenItemIds.has(hit.id)) continue
            seenItemIds.add(hit.id)
          }
          merged.push({
            id: hit.id ?? 0,
            type: hit.type,
            name: hit.name || '',
            attr: hit.attr && typeof hit.attr === 'object' ? hit.attr : {}
          })
        }
      }

      results.value = merged
    } finally {
      if (seq === requestSeq) loading.value = false
    }
  }, 220)
}

watch(results, () => {
  activeIdx.value = 0
})

const formatMeta = (hit) => {
  const a = hit.attr || {}
  if (hit.type === 'barcode') return a.barcode || a.sku || ''
  if (hit.type === 'item') return a.sku || a.barcode || ''
  if (hit.type === 'cell') return a.zone_name || ''
  if (hit.type === 'container') return [a.cell_name, a.zone_name].filter(Boolean).join(' • ')
  return ''
}

const move = (d) => {
  if (!results.value.length) return
  activeIdx.value = (activeIdx.value + d + results.value.length) % results.value.length
}

const selectActive = () => {
  if (results.value[activeIdx.value]) {
    choose(results.value[activeIdx.value])
  }
}

const onInputKeydown = (e) => {
  if (e.key === 'ArrowDown') {
    e.preventDefault()
    move(1)
  } else if (e.key === 'ArrowUp') {
    e.preventDefault()
    move(-1)
  } else if (e.key === 'Enter') {
    e.preventDefault()
    selectActive()
  } else if (e.key === 'Escape') {
    e.preventDefault()
    collapseSearch()
  }
}

const resolveRoute = (hit) => {
  if (hit.type === 'item' || hit.type === 'barcode') {
    return {
      path: '/items',
      query: { focus: hit.id, q: hit.attr?.sku || hit.name }
    }
  }
  if (hit.type === 'tag') {
    return { path: '/items', query: { tag: hit.name } }
  }
  if (hit.type === 'manufacturer') {
    return {
      path: '/manufacturers',
      query: { focus: hit.id, q: hit.name }
    }
  }
  if (hit.type === 'cell') {
    return {
      path: '/topology',
      query: {
        ...(hit.attr?.zone_id ? { zone_id: hit.attr.zone_id } : {}),
        focus: hit.id,
        q: hit.name
      }
    }
  }
  if (hit.type === 'container') {
    return {
      path: '/containers',
      query: { focus: hit.id, q: hit.name }
    }
  }
  return null
}

const choose = async (hit) => {
  const target = resolveRoute(hit)
  collapseSearch()
  if (target) {
    await router.push(target)
  }
}

const onKey = (e) => {
  if ((e.ctrlKey || e.metaKey) && e.code === 'Slash') {
    e.preventDefault()
    if (expanded.value) {
      collapseSearch()
    } else {
      expandSearch()
    }
  }
}

onMounted(() => window.addEventListener('keydown', onKey))
onBeforeUnmount(() => {
  window.removeEventListener('keydown', onKey)
  clearTimeout(debounceTimer)
})
</script>
