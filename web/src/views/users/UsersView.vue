<template>
  <SplitPageLayout
      :title="t.users.title"
      :columns="columns"
      :data="filteredItems"
      :loading="loading"
      :row-class-name="rowClassName"
      :row-props="rowProps"
  >
    <template #filters>
      <n-input
          v-model:value="query"
          size="small"
          clearable
          style="width: 280px"
          :placeholder="t.users.searchPlaceholder"
      />
    </template>

    <template #actions>
      <n-button type="primary" size="small" @click="openCreate">
        <template #icon><n-icon><AddOutline /></n-icon></template>
        {{ t.users.addBtn }}
      </n-button>
    </template>

    <template #aside>
      <UserDetailsAside
          v-if="asideOpen"
          :user-id="activeId"
          :user="activeUser"
          @close="closeAside"
          @saved="onSaved"
      />
    </template>
  </SplitPageLayout>
</template>

<script setup>
import { ref, computed, h, onMounted } from 'vue'
import { NInput, NButton, NIcon, NTag, useMessage } from 'naive-ui'
import { AddOutline } from '@vicons/ionicons5'
import { usersApi } from '@/api/users'
import { useI18n } from '@/composables/useI18n'
import { useMasterDetail } from '@/composables/useMasterDetail'
import SplitPageLayout from '@/components/common/SplitPageLayout.vue'
import UserDetailsAside from './UserDetailsAside.vue'

const { t } = useI18n()
const message = useMessage()

const items = ref([])
const loading = ref(false)
const query = ref('')

const filteredItems = computed(() => {
  const q = query.value.trim().toLowerCase()
  if (!q) return items.value
  return items.value.filter((u) =>
      String(u.login || '').toLowerCase().includes(q) ||
      String(u.name || '').toLowerCase().includes(q)
  )
})

async function reload() {
  loading.value = true
  try {
    const res = await usersApi.list()
    items.value = Array.isArray(res) ? res : []
  } catch (err) {
    message.error(err.message)
  } finally {
    loading.value = false
  }
}

const {
  asideOpen,
  activeId,
  openCreate,
  closeAside,
  onSaved,
  rowClassName,
  rowProps
} = useMasterDetail({
  items: filteredItems,
  reload
})

const activeUser = computed(() =>
    activeId.value ? items.value.find((u) => u.id === activeId.value) || null : null
)

const columns = computed(() => [
  {
    title: t.value.users.colLogin,
    key: 'login',
    width: 160,
    render: (row) => h('span', { class: 'mono' }, row.login)
  },
  {
    title: t.value.users.colName,
    key: 'name',
    minWidth: 200,
    ellipsis: { tooltip: true }
  },
  {
    title: t.value.users.colStatus,
    key: 'is_active',
    width: 130,
    render: (row) => h(
        NTag,
        { size: 'small', type: row.is_active ? 'success' : 'default', bordered: false },
        { default: () => row.is_active ? t.value.users.active : t.value.users.inactive }
    )
  },
  {
    title: t.value.users.colMustChange,
    key: 'must_change_password',
    width: 140,
    render: (row) => row.must_change_password ? t.value.users.yes : t.value.users.no
  }
])

onMounted(reload)
</script>
