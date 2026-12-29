<template>
  <div
      class="section-card"
      role="link"
      tabindex="0"
      @click="open"
      @keydown.enter="open"
      @keydown.space.prevent="open"
  >
    <div class="section-card-top">
      <div class="section-card-icon">
        <n-icon size="22">
          <component :is="icon" />
        </n-icon>
      </div>
      <n-button
          v-if="showPin"
          size="tiny"
          secondary
          :type="pinned ? 'primary' : 'default'"
          :title="pinned ? unpinLabel : pinLabel"
          :aria-label="pinned ? unpinLabel : pinLabel"
          @click.stop="$emit('toggle-pin')"
      >
        <template #icon>
          <n-icon><BookmarkOutline /></n-icon>
        </template>
        {{ pinned ? unpinLabel : pinLabel }}
      </n-button>
    </div>

    <n-tooltip :disabled="!titleTruncated" trigger="hover">
      <template #trigger>
        <div ref="titleEl" class="section-card-title">{{ title }}</div>
      </template>
      {{ title }}
    </n-tooltip>

    <n-tooltip :disabled="!descTruncated" trigger="hover">
      <template #trigger>
        <div ref="descEl" class="section-card-desc">{{ description }}</div>
      </template>
      {{ description }}
    </n-tooltip>

    <div class="section-card-foot">
      <span class="section-card-open">{{ openLabel }}</span>
      <span class="section-card-arrow">→</span>
    </div>
  </div>
</template>

<script setup>
import { ref, watch, onMounted, onBeforeUnmount, nextTick } from 'vue'
import { useRouter } from 'vue-router'
import { NButton, NIcon, NTooltip } from 'naive-ui'
import { BookmarkOutline } from '@vicons/ionicons5'

const props = defineProps({
  title: { type: String, required: true },
  description: { type: String, default: '' },
  icon: { type: [Object, Function], required: true },
  to: { type: String, required: true },
  pinned: { type: Boolean, default: false },
  showPin: { type: Boolean, default: true },
  pinLabel: { type: String, default: 'Pin' },
  unpinLabel: { type: String, default: 'Pinned' },
  openLabel: { type: String, default: 'Open' }
})

defineEmits(['toggle-pin'])

const router = useRouter()
const open = () => router.push(props.to)

const titleEl = ref(null)
const descEl = ref(null)
const titleTruncated = ref(false)
const descTruncated = ref(false)

const checkOverflow = () => {
  const titleNode = titleEl.value
  if (titleNode) {
    titleTruncated.value = titleNode.scrollWidth > titleNode.clientWidth + 1
  }
  const descNode = descEl.value
  if (descNode) {
    descTruncated.value = descNode.scrollHeight > descNode.clientHeight + 1
  }
}

let resizeObserver = null

onMounted(() => {
  nextTick(checkOverflow)
  if (typeof ResizeObserver !== 'undefined') {
    resizeObserver = new ResizeObserver(checkOverflow)
    if (titleEl.value) resizeObserver.observe(titleEl.value)
    if (descEl.value) resizeObserver.observe(descEl.value)
  }
  window.addEventListener('resize', checkOverflow)
})

onBeforeUnmount(() => {
  resizeObserver?.disconnect()
  window.removeEventListener('resize', checkOverflow)
})

watch(
    () => [props.title, props.description],
    () => nextTick(checkOverflow)
)
</script>

<style scoped>
.section-card {
  display: flex;
  flex-direction: column;
  gap: 10px;
  min-height: 176px;
  padding: 18px;
  background: var(--bg-surface);
  border: 1px solid var(--border-subtle);
  border-radius: 10px;
  cursor: pointer;
  outline: none;
  transition: border-color 0.15s, background-color 0.15s, transform 0.15s;
}

.section-card:hover,
.section-card:focus-visible {
  border-color: var(--accent-primary);
  background: var(--bg-elevated);
}

.section-card:focus-visible {
  box-shadow: 0 0 0 2px rgba(184, 115, 20, 0.35);
}

.section-card-top {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 12px;
}

.section-card-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 44px;
  height: 44px;
  border-radius: 9px;
  background: rgba(184, 115, 20, 0.14);
  color: var(--accent-primary);
  flex-shrink: 0;
}

.section-card-title {
  width: 100%;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
  font-size: 16px;
  font-weight: 600;
  color: var(--text-primary);
}

.section-card-desc {
  width: 100%;
  overflow: hidden;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  line-clamp: 2;
  -webkit-box-orient: vertical;
  font-size: 13px;
  line-height: 1.45;
  color: var(--text-secondary);
}

.section-card-foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  margin-top: auto;
  padding-top: 10px;
  border-top: 1px solid var(--border-subtle);
  font-size: 12px;
  color: var(--text-muted);
}

.section-card-open {
  color: var(--accent-primary);
  font-weight: 500;
}

.section-card-arrow {
  color: var(--accent-primary);
  transition: transform 0.15s;
}

.section-card:hover .section-card-arrow {
  transform: translateX(3px);
}
</style>
