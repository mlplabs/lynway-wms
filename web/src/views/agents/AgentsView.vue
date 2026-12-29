<template>
  <SplitPageLayout
      :title="t.agents.title"
      :columns="columns"
      :data="items"
      :loading="loading"
      :row-class-name="rowClassName"
      :row-props="rowProps"
  >
    <template #actions>
      <n-button type="primary" size="small" @click="openCreate">
        <template #icon><n-icon><AddOutline /></n-icon></template>
        {{ t.agents.addBtn }}
      </n-button>
    </template>

    <template #aside>
      <AgentDetailsAside
          v-if="asideOpen"
          :agent-id="activeId"
          :agent="activeAgent"
          @close="closeAside"
          @saved="onSaved"
      />
    </template>
  </SplitPageLayout>
</template>

<script setup>
import { ref, computed, h, onMounted } from 'vue'
import { NButton, NIcon, NTag, useMessage } from 'naive-ui'
import { AddOutline } from '@vicons/ionicons5'
import { agentsApi } from '@/api/agents'
import { useI18n } from '@/composables/useI18n'
import { useMasterDetail } from '@/composables/useMasterDetail'
import SplitPageLayout from '@/components/common/SplitPageLayout.vue'
import AgentDetailsAside from './AgentDetailsAside.vue'

const { t } = useI18n()
const message = useMessage()

const items = ref([])
const loading = ref(false)

async function reload() {
  loading.value = true
  try {
    const res = await agentsApi.list()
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
  items,
  reload
})

const activeAgent = computed(() =>
    activeId.value ? items.value.find((a) => a.id === activeId.value) || null : null
)

const standardTypes = computed(() => [
  { label: t.value.agents.typePrint, value: 'print' },
  { label: t.value.agents.typeDevice, value: 'device' },
  { label: t.value.agents.typeSensor, value: 'sensor' },
  { label: t.value.agents.typeExecutor, value: 'executor' },
  { label: t.value.agents.typeCustom, value: 'custom' }
])

const typeLabel = (value) => {
  const found = standardTypes.value.find((o) => o.value === value)
  return found ? found.label : (value || '—')
}

const formatLastSeen = (value) => {
  if (!value) return t.value.agents.neverConnected
  const d = new Date(value)
  if (Number.isNaN(d.getTime())) return String(value)
  return d.toLocaleString()
}

const columns = computed(() => [
  {
    title: t.value.agents.colName,
    key: 'name',
    minWidth: 180,
    ellipsis: { tooltip: true }
  },
  {
    title: t.value.agents.colType,
    key: 'type',
    width: 150,
    render: (row) => typeLabel(row.type)
  },
  {
    title: t.value.agents.colStatus,
    key: 'is_active',
    width: 120,
    render: (row) => h(
        NTag,
        { size: 'small', type: row.is_active ? 'success' : 'default', bordered: false },
        { default: () => row.is_active ? t.value.agents.active : t.value.agents.inactive }
    )
  },
  {
    title: t.value.agents.colLastSeen,
    key: 'last_seen_at',
    width: 190,
    render: (row) => h(
        'span',
        { style: row.last_seen_at ? '' : 'color: var(--text-muted)' },
        formatLastSeen(row.last_seen_at)
    )
  },
  {
    title: t.value.agents.colDescription,
    key: 'description',
    minWidth: 180,
    ellipsis: { tooltip: true },
    render: (row) => row.description || '—'
  }
])

onMounted(reload)
</script>
