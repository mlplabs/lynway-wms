<template>
  <n-image
      v-if="blobUrl"
      :src="blobUrl"
      :alt="alt"
      object-fit="cover"
      style="width: 100%; height: 100%; display: block"
      :img-props="{ style: 'width: 100%; height: 100%; object-fit: cover; display: block' }"
  />
  <div
      v-else
      style="width: 100%; height: 100%; display: flex; align-items: center; justify-content: center; color: var(--text-muted); font-size: 11px"
  >
    ...
  </div>
</template>

<script setup>
import { ref, watch, onBeforeUnmount } from 'vue'
import { NImage } from 'naive-ui'
import { tokenStorage } from '@/api/client'

const props = defineProps({
  src: { type: String, required: true },
  alt: { type: String, default: '' }
})

const blobUrl = ref(null)

const revoke = () => {
  if (blobUrl.value) {
    URL.revokeObjectURL(blobUrl.value)
    blobUrl.value = null
  }
}

watch(
    () => props.src,
    async (url) => {
      revoke()
      if (!url) return
      try {
        const headers = {}
        const token = tokenStorage.get()
        if (token) headers['Authorization'] = `Bearer ${token}`

        const res = await fetch(url, { headers })
        if (!res.ok) return
        const blob = await res.blob()
        blobUrl.value = URL.createObjectURL(blob)
      } catch {
        // Игнорируем ошибку загрузки превью
      }
    },
    { immediate: true }
)

onBeforeUnmount(revoke)
</script>
