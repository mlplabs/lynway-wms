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

    // const onDeleted = (deletedId) => {
    //     items.value = items.value.filter((row) => row.id !== deletedId)
    //     closeAside()
    // }
    const onDeleted = (deletedId) => {
        const targetId = Number(deletedId)
        items.value = items.value.filter((row) => Number(row.id) !== targetId)
        closeAside()
    }
    const rowClassName = (row) =>
        asideOpen.value && activeId.value === row.id ? 'row-selected' : ''

    const rowProps = (row) => ({
        style: 'cursor: pointer',
        onClick: () => openDetail(row.id)
    })

    const scrollToSelectedRow = async () => {
        await nextTick()
        setTimeout(() => {
            const el = document.querySelector('.split-main .row-selected')
            if (el) {
                el.scrollIntoView({ behavior: 'smooth', block: 'center' })
            }
        }, 80)
    }

    // Переход из глобального поиска (?focus=ID&q=...)
    watch(
        () => route.query.focus,
        async (focusId) => {
            if (!focusId) return
            const targetId = Number(focusId) || focusId
            openDetail(targetId)

            const alreadyLoaded = items.value.some((row) => row.id === targetId)
            if (!alreadyLoaded) {
                resetFilters?.()
                if (filters && route.query.q && 'q' in filters.value) {
                    filters.value.q = String(route.query.q)
                }
            }

            await scrollToSelectedRow()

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
        rowProps,
        onDeleted
    }
}
