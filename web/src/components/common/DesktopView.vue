<template>
  <div class="desktop-view">
    <div class="desktop-head">
      <h1 class="desktop-title">{{ title }}</h1>
      <p v-if="subtitle" class="desktop-subtitle">{{ subtitle }}</p>
    </div>

    <div v-if="visibleCards.length" class="desktop-grid">
      <SectionCard
          v-for="card in visibleCards"
          :key="card.key || card.to"
          :title="card.title"
          :description="card.description"
          :icon="card.icon"
          :to="card.to"
          :pinned="isPinned(card.to)"
          :show-pin="showPin"
          :pin-label="t.desktop.pin"
          :unpin-label="t.desktop.unpin"
          :open-label="t.desktop.open"
          @toggle-pin="togglePin(card.to)"
      />
    </div>

    <slot />
  </div>
</template>

<script setup>
import { computed } from 'vue'
import { useAppStore } from '@/stores/app'
import { useI18n } from '@/composables/useI18n'
import SectionCard from './SectionCard.vue'

const props = defineProps({
  title: { type: String, required: true },
  subtitle: { type: String, default: '' },
  /**
   * Карточки рабочего стола:
   * { key?, to, icon, title, description, permission? }
   * permission — задел под права доступа (проверяется через canAccess).
   */
  cards: { type: Array, default: () => [] },
  /** Показывать кнопку закрепления карточек (на главной скрыта). */
  showPin: { type: Boolean, default: true },
  /**
   * Функция проверки доступа к карточке. Пока не задана — показываются все карточки.
   * В будущем сюда можно передать проверку прав пользователя.
   */
  canAccess: { type: Function, default: null }
})

const store = useAppStore()
const { t } = useI18n()

const visibleCards = computed(() => {
  if (typeof props.canAccess !== 'function') return props.cards
  return props.cards.filter((card) => props.canAccess(card))
})

const isPinned = (path) => store.pinnedPaths.includes(path)

const togglePin = (path) => {
  if (isPinned(path)) {
    store.unpinNav(path)
  } else {
    store.pinNav(path)
  }
}
</script>

<style scoped>
.desktop-view {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.desktop-head {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.desktop-title {
  font-size: 20px;
  font-weight: 600;
  color: var(--text-primary);
}

.desktop-subtitle {
  font-size: 13px;
  color: var(--text-secondary);
}

.desktop-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
  gap: 16px;
}
</style>
