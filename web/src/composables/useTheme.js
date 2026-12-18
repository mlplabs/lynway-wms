import { ref, computed } from 'vue'
import { wmsDarkTheme, wmsLightTheme } from '../config/naiveTheme'

const saved = localStorage.getItem('lynway_theme')
const currentTheme = ref(saved === 'light' ? 'light' : 'dark')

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
        localStorage.setItem('lynway_theme', currentTheme.value)

        if (currentTheme.value === 'light') {
            document.documentElement.setAttribute('data-theme', 'light')
        } else {
            document.documentElement.removeAttribute('data-theme')
        }
    }

    return { currentTheme, isDark, naiveTheme, naiveThemeOverrides, toggleTheme }
}
