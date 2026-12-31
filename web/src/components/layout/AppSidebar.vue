<template>
  <!-- Десктопное меню -->
  <n-layout-sider
      class="desktop-only"
      bordered
      collapse-mode="width"
      :collapsed-width="64"
      :width="232"
      :collapsed="collapsed"
      show-trigger
      @collapse="collapsed = true"
      @expand="collapsed = false"
  >
    <div class="sider-brand" :style="collapsed ? 'justify-content: center; padding: 0' : ''">
      <!-- span class="brand-mark"></span -->
      <img src="/src/assets/favicons/favicon_white.svg" width="20px" height="20px">
      <span v-if="!collapsed" class="brand-name mono">lynway-wms</span>
    </div>

    <div class="sider-menu-scroll">
      <n-menu
          :value="route.path"
          :collapsed="collapsed"
          :collapsed-width="64"
          :collapsed-icon-size="20"
          :options="menuOptions"
          @update:value="onSelect"
      />
    </div>
  </n-layout-sider>

  <!-- Мобильное меню -->
  <n-drawer v-model:show="store.mobileMenuOpen" placement="left" :width="240">
    <div class="sider-brand">
      <span class="brand-mark"></span>
      <span class="brand-name mono">lynway-wms</span>
    </div>

    <div class="sider-menu-scroll">
      <n-menu :value="route.path" :options="menuOptions" @update:value="onSelect" />
    </div>
  </n-drawer>
</template>

<script setup>
import { ref, computed, h, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { NLayoutSider, NDrawer, NMenu, NIcon } from 'naive-ui'
import {
  CubeOutline,
  SwapHorizontalOutline,
  FileTrayFullOutline,
  PricetagsOutline,
  BusinessOutline,
  GridOutline,
  PrintOutline,
  DocumentTextOutline,
  PeopleOutline,
  HardwareChipOutline,
  BookmarkOutline,
  CloseOutline,
  EllipsisHorizontal,
  HomeOutline
} from '@vicons/ionicons5'
import { useI18n } from '@/composables/useI18n'
import { useAppStore } from '@/stores/app'

const route = useRoute()
const router = useRouter()
const store = useAppStore()
const { t } = useI18n()

const collapsed = ref(false)
const expandedGroups = ref({})
const GROUP_LIMIT = 3

const icon = (c) => () => h(NIcon, null, { default: () => h(c) })

// В разделах — только закрепление (если ещё не закреплён), в "Закреплённом" — только снятие
const renderItemLabel = (item, mode) => () => {
  const isPinned = store.pinnedPaths.includes(item.key)
  const showBtn = mode === 'unpin' || (mode === 'pin' && !isPinned)

  return h('div', { class: 'nav-item-row' }, [
    h('span', { class: 'nav-item-text' }, item.label),
    showBtn
        ? h(
            NIcon,
            {
              size: 14,
              class: 'nav-pin-btn',
              onClick: (e) => {
                e.stopPropagation()
                mode === 'unpin' ? store.unpinNav(item.key) : store.pinNav(item.key)
              }
            },
            { default: () => h(mode === 'unpin' ? CloseOutline : BookmarkOutline) }
        )
        : null
  ])
}

// Кликабельный заголовок раздела: открывает его рабочий стол.
const renderSectionLabel = (g) => () =>
    h(
        'div',
        {
          class: ['nav-section-row', route.path === g.desktop ? 'active' : ''],
          role: 'link',
          tabindex: 0,
          title: g.label,
          onClick: (e) => {
            e.stopPropagation()
            router.push(g.desktop)
          },
          onKeydown: (e) => {
            if (e.key === 'Enter' || e.key === ' ') {
              e.preventDefault()
              router.push(g.desktop)
            }
          }
        },
        [h('span', { class: 'nav-section-text' }, g.label)]
    )

const rawGroups = computed(() => {
  const storage = [
    { label: t.value.nav.balances, key: '/balances', icon: icon(CubeOutline) },
    { label: t.value.nav.history, key: '/history', icon: icon(SwapHorizontalOutline) }
  ]
  if (store.systemInfo.carry_enabled) {
    storage.push({
      label: t.value.nav.containers,
      key: '/containers',
      icon: icon(FileTrayFullOutline)
    })
  }

  return [
    { key: 'g-storage', label: t.value.nav.groupStorage, desktop: '/storage', items: storage },
    {
      key: 'g-catalog',
      label: t.value.nav.groupCatalog,
      desktop: '/catalog',
      items: [
        { label: t.value.nav.items, key: '/items', icon: icon(PricetagsOutline) },
        { label: t.value.nav.manufacturers, key: '/manufacturers', icon: icon(BusinessOutline) }
      ]
    },
    {
      key: 'g-setup',
      label: t.value.nav.groupSetup,
      desktop: '/setup',
      items: [
        { label: t.value.nav.topology, key: '/topology', icon: icon(GridOutline) }
      ]
    },
    {
      key: 'g-admin',
      label: t.value.nav.groupAdmin,
      desktop: '/admin',
      items: [
        { label: t.value.nav.users, key: '/users', icon: icon(PeopleOutline) },
        { label: t.value.nav.agents, key: '/agents', icon: icon(HardwareChipOutline) },
        { label: t.value.nav.printTemplates, key: '/print-templates', icon: icon(DocumentTextOutline) },
        { label: t.value.nav.printJobs, key: '/print-jobs', icon: icon(PrintOutline) }
      ]
    }
  ]
})

// Автораскрытие раздела при переходе на скрытый пункт (по прямой ссылке или из глобального поиска)
watch(
    () => route.path,
    (path) => {
      for (const g of rawGroups.value) {
        const idx = g.items.findIndex((i) => i.key === path)
        if (idx >= GROUP_LIMIT) expandedGroups.value[g.key] = true
      }
    },
    { immediate: true }
)

const menuOptions = computed(() => {
  const allItems = rawGroups.value.flatMap((g) => g.items)
  const pinnedRaw = store.pinnedPaths
      .map((path) => allItems.find((i) => i.key === path))
      .filter(Boolean)

  // В свёрнутом состоянии: закреплённые иконки -> разделитель -> остальные без заголовков
  const homeItem = {
    label: t.value.nav.home,
    key: '/',
    //icon: icon(HomeOutline)
  }

  if (collapsed.value) {
    const unpinned = [
      homeItem,
      ...allItems.filter((i) => !store.pinnedPaths.includes(i.key))
    ]
    if (!pinnedRaw.length) return unpinned
    return [...pinnedRaw, { type: 'divider', key: 'div-pinned' }, ...unpinned]
  }

  const result = [homeItem]

  // 1. Закреплённый блок (кнопка только на снятие)
  if (pinnedRaw.length) {
    result.push({
      type: 'group',
      label: t.value.nav.pinned,
      key: 'g-pinned',
      children: pinnedRaw.map((i) => ({ ...i, label: renderItemLabel(i, 'unpin') }))
    })
  }

  // 2. Основные разделы (кнопка только на закрепление + сворачивание по GROUP_LIMIT)
  for (const g of rawGroups.value) {
    const isExpanded = !!expandedGroups.value[g.key]
    const hasMore = g.items.length > GROUP_LIMIT
    const visibleItems = hasMore && !isExpanded ? g.items.slice(0, GROUP_LIMIT) : g.items

    const children = visibleItems.map((i) => ({ ...i, label: renderItemLabel(i, 'pin') }))

    if (hasMore) {
      children.push({
        key: `toggle:${g.key}`,
        icon: icon(EllipsisHorizontal),
        label: () =>
            h(
                'span',
                { style: 'font-size: 12px; color: var(--text-muted)' },
                isExpanded ? t.value.nav.showLess : `${t.value.nav.showMore} (${g.items.length})`
            )
      })
    }

    result.push({
      type: 'group',
      label: g.desktop ? renderSectionLabel(g) : g.label,
      key: g.key,
      children
    })
  }

  return result
})

const onSelect = (key) => {
  if (key.startsWith('toggle:')) {
    const groupKey = key.slice(7)
    expandedGroups.value[groupKey] = !expandedGroups.value[groupKey]
    return
  }
  store.mobileMenuOpen = false
  router.push(key)
}
</script>
