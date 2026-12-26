import { ref, computed } from 'vue'
import { ruRU, enUS } from 'naive-ui'
import en from '../locales/en'
import ru from '../locales/ru'

const STORAGE_KEY = 'lynway_lang'
const saved = localStorage.getItem(STORAGE_KEY)
export const currentLang = ref(saved === 'en' || saved === 'ru' ? saved : 'ru')

/** @type {Record<'en' | 'ru', typeof en>} */
const messages = { en, ru }

export function applyDefaultLang(lang) {
    if (localStorage.getItem(STORAGE_KEY)) return
    if (lang === 'en' || lang === 'ru') {
        currentLang.value = lang
    }
}

export function useI18n() {
    /** @type {import('vue').ComputedRef<typeof en>} */
    const t = computed(() => messages[currentLang.value])

    const naiveLocale = computed(() => (currentLang.value === 'ru' ? ruRU : enUS))

    // На кнопке показываем язык, на который переключимся
    const nextLangLabel = computed(() => (currentLang.value === 'ru' ? 'EN' : 'RU'))

    const toggleLang = () => {
        currentLang.value = currentLang.value === 'en' ? 'ru' : 'en'
        localStorage.setItem(STORAGE_KEY, currentLang.value)
    }

    return { currentLang, nextLangLabel, t, naiveLocale, toggleLang }
}
