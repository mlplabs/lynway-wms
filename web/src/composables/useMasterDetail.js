import { ref, watch, nextTick } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useTableKeyboard } from './useTableKeyboard'

/**
 * Универсальный контроллер для списочных экранов формата Master-Detail.
 */
export function useMasterDetail({
                                    items,
                                    filters,
                                    hasMore,
                                    loadMore,
                                    reload,
                                    resetFilters,
                                    onRouteQuery
                                }) {
    const route = useRoute()
    const router = useRouter()

    const asideOpen = ref(false)
    const activeId = ref(null)

    const openCreate = () => {
        activeId.value = null
        asideOpen.value = true
    }

    const openDetail = (id) => {
        activeId.value = id
        asideOpen.value = true
    }

    const closeAside = () => {
        asideOpen.value = false
        activeId.value = null
    }

    const onSaved = (saved) => {
        if (saved?.id) activeId.value = saved.id
        reload?.()
    }

    const rowClassName = (row) =>
        asideOpen.value && activeId.value === row.id ? 'row-selected' : ''

    const rowProps = (row) => ({
        style: 'cursor: pointer',
        onClick: () => openDetail(row.id)
    })

    // Переход из глобального поиска (?focus=ID&q=...)
    watch(
        () => route.query.focus,
        async (focusId) => {
            if (!focusId) return
            const targetId = Number(focusId) || focusId
            openDetail(targetId)

            const alreadyVisible = items.value.some((row) => row.id === targetId)
            if (!alreadyVisible) {
                resetFilters?.()
                if (filters && route.query.q && 'q' in filters.value) {
                    filters.value.q = String(route.query.q)
                }
            }

            await nextTick()
            const nextQuery = { ...route.query }
            delete nextQuery.focus
            delete nextQuery.q
            router.replace({ query: nextQuery })
        },
        { immediate: true }
    )

    // Дополнительные query-параметры раздела (например, ?tag=...)
    if (onRouteQuery) {
        watch(() => route.query, (query) => onRouteQuery(query, router), { immediate: true })
    }

    useTableKeyboard({
        items,
        activeId,
        hasMore,
        loadMore,
        onSelect: (row) => openDetail(row.id),
        onClose: closeAside
    })

    return {
        asideOpen,
        activeId,
        openCreate,
        openDetail,
        closeAside,
        onSaved,
        rowClassName,
        rowProps
    }
}
