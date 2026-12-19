<template>
  <div class="split-page">
    <div class="split-toolbar">
      <div style="display: flex; align-items: center; gap: 10px; flex-wrap: wrap">
        <h1 style="font-size: 20px; font-weight: 700; margin-right: 8px">{{ title }}</h1>
        <slot name="filters" />
      </div>

      <div style="display: flex; align-items: center; gap: 8px">
        <slot name="actions" />
      </div>
    </div>

    <div class="split-body">
      <div class="split-main surface-card" style="padding: 0">
        <n-data-table
            :columns="columns"
            :data="data"
            :loading="loading"
            :bordered="false"
            flex-height
            style="height: 100%"
            :row-class-name="rowClassName"
            :row-props="rowProps"
            @scroll="onTableScroll"
        />
      </div>

      <slot name="aside" />
    </div>
  </div>
</template>

<script setup>
import { NDataTable } from 'naive-ui'

const props = defineProps({
  title: { type: String, required: true },
  columns: { type: Array, required: true },
  data: { type: Array, required: true },
  loading: { type: Boolean, default: false },
  hasMore: { type: Boolean, default: false },
  rowClassName: Function,
  rowProps: Function
})

const emit = defineEmits(['load-more'])

const onTableScroll = (e) => {
  const el = e.target
  if (!el || !props.hasMore) return
  if (el.scrollHeight - el.scrollTop - el.clientHeight < 120) {
    emit('load-more')
  }
}
</script>
