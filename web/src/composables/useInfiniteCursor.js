import { ref, watch } from 'vue'

export function useInfiniteCursor(fetchFn, filtersRef, limit = 50) {
    const items = ref([])
    const nextCursor = ref(null)
    const hasMore = ref(false)
    const loading = ref(false)
    const loadingMore = ref(false)
    let reqSeq = 0

    async function load(reset = true) {
        if (reset) {
            loading.value = true
            nextCursor.value = null
        } else {
            if (!hasMore.value || loadingMore.value) return
            loadingMore.value = true
        }

        const seq = ++reqSeq
        try {
            const res = await fetchFn({
                ...filtersRef.value,
                limit,
                cursor: reset ? undefined : nextCursor.value
            })
            if (seq !== reqSeq) return // Игнорируем устаревший ответ при быстром вводе

            const batch = Array.isArray(res?.items) ? res.items : []
            items.value = reset ? batch : [...items.value, ...batch]
            nextCursor.value = res?.next_cursor || null
            hasMore.value = Boolean(res?.has_more && nextCursor.value)
        } finally {
            if (seq === reqSeq) {
                loading.value = false
                loadingMore.value = false
            }
        }
    }

    // Перезагрузка списка с небольшим debounce при смене фильтров
    let timer = null
    watch(
        filtersRef,
        () => {
            clearTimeout(timer)
            timer = setTimeout(() => load(true), 250)
        },
        { deep: true }
    )

    return {
        items,
        hasMore,
        loading,
        loadingMore,
        reload: () => load(true),
        loadMore: () => load(false)
    }
}
