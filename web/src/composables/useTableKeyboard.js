import { onMounted, onBeforeUnmount } from 'vue'

export function useTableKeyboard({ items, activeId, onSelect, onClose, hasMore, loadMore }) {
    const handleKeydown = (e) => {
        // 1. Не перехватываем, если открыт просмотр фото
        if (document.querySelector('.n-image-preview-container')) return

        // 2. Закрытие карточки по Esc (работает даже изнутри поля ввода)
        if (e.key === 'Escape') {
            if (activeId.value !== null) {
                e.preventDefault()
                onClose?.()
            }
            return
        }

        // 3. Не мешаем стрелкам, если пользователь печатает в инпуте или выпадающем списке
        const tag = document.activeElement?.tagName
        const isTyping =
            tag === 'INPUT' ||
            tag === 'TEXTAREA' ||
            document.activeElement?.isContentEditable ||
            document.querySelector('.n-base-select-menu')

        if (isTyping) return

        if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
            const list = items.value
            if (!list || !list.length) return
            e.preventDefault()

            const currIdx = list.findIndex((item) => item.id === activeId.value)
            let nextIdx = 0

            if (e.key === 'ArrowDown') {
                nextIdx = currIdx === -1 ? 0 : Math.min(currIdx + 1, list.length - 1)
            } else {
                nextIdx = currIdx === -1 ? list.length - 1 : Math.max(currIdx - 1, 0)
            }

            const nextItem = list[nextIdx]
            if (nextItem && nextItem.id !== activeId.value) {
                onSelect(nextItem)

                // Плавно подкручиваем таблицу к активной строке
                requestAnimationFrame(() => {
                    document.querySelector('.n-data-table-tr.row-selected')?.scrollIntoView({
                        block: 'nearest'
                    })
                })

                // Если дошли почти до конца загруженного списка — подгружаем следующую страницу
                if (hasMore?.value && nextIdx >= list.length - 5) {
                    loadMore?.()
                }
            }
        }
    }

    onMounted(() => window.addEventListener('keydown', handleKeydown))
    onBeforeUnmount(() => window.removeEventListener('keydown', handleKeydown))
}
