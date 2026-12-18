import { ref, computed } from 'vue'
import { ruRU, enUS } from 'naive-ui'
import en from '../locales/en'
import ru from '../locales/ru'

const saved = localStorage.getItem('lynway_lang')
export const currentLang = ref(saved === 'en' || saved === 'ru' ? saved : 'ru')

/** @type {Record<'en' | 'ru', typeof en>} */
const messages = { en, ru }

export function useI18n() {
    /** @type {import('vue').ComputedRef<typeof en>} */
    const t = computed(() => messages[currentLang.value])

    const naiveLocale = computed(() => (currentLang.value === 'ru' ? ruRU : enUS))

    const toggleLang = () => {
        currentLang.value = currentLang.value === 'en' ? 'ru' : 'en'
        localStorage.setItem('lynway_lang', currentLang.value)
    }

    return { currentLang, t, naiveLocale, toggleLang }
}
