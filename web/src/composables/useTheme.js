import { ref, computed } from 'vue'
import { wmsDarkTheme, wmsLightTheme } from '../config/naiveTheme'

const STORAGE_KEY = 'lynway_theme'
const saved = localStorage.getItem(STORAGE_KEY)
const currentTheme = ref(saved === 'light' ? 'light' : 'dark')

const syncDomTheme = (theme) => {
    if (theme === 'light') {
        document.documentElement.setAttribute('data-theme', 'light')
    } else {
        document.documentElement.removeAttribute('data-theme')
    }
}

syncDomTheme(currentTheme.value)

export function applyDefaultTheme(theme) {
    if (localStorage.getItem(STORAGE_KEY)) return
    if (theme === 'light' || theme === 'dark') {
        currentTheme.value = theme
        syncDomTheme(theme)
    }
}

export function useTheme() {
    const isDark = computed(() => currentTheme.value === 'dark')

    const naiveTheme = computed(() =>
        isDark.value ? wmsDarkTheme.base : wmsLightTheme.base
    )

    const naiveThemeOverrides = computed(() =>
        isDark.value ? wmsDarkTheme.overrides : wmsLightTheme.overrides
    )

    const toggleTheme = () => {
        currentTheme.value = isDark.value ? 'light' : 'dark'
        localStorage.setItem(STORAGE_KEY, currentTheme.value)
        syncDomTheme(currentTheme.value)
    }

    return { currentTheme, isDark, naiveTheme, naiveThemeOverrides, toggleTheme }
}
