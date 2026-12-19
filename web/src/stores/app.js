import { defineStore } from 'pinia'
import { ref } from 'vue'
import { api, tokenStorage } from '@/api/client'
import { applyDefaultLang } from '@/composables/useI18n'
import { applyDefaultTheme } from '@/composables/useTheme'

export const useAppStore = defineStore('app', () => {
    const initialized = ref(false)
    const mobileMenuOpen = ref(false)

    const user = ref(null)
    const systemInfo = ref({
        version: '',
        auth_mode: 'local',      // 'none' | 'local' | 'external'
        require_password: true,
        instance_name: '',
        audience: '',
        carry_enabled: false,
        dimensions_enabled: false,
        default_lang: '',        // 'ru' | 'en'
        default_theme: '',       // 'dark' | 'light'
        connect_uri: ''
    })

    const warehouse = ref({ id: null, name: '—' })
    const printers = ref([])

    const workstation = ref({
        thermalPrinterId: localStorage.getItem('wms_thermal_printer') || null,
        docPrinterId: localStorage.getItem('wms_doc_printer') || null
    })

    const defaultPinned = ['/balances', '/items', '/topology']
    const savedPinned = JSON.parse(localStorage.getItem('wms_pinned_nav') || 'null')
    const pinnedPaths = ref(Array.isArray(savedPinned) ? savedPinned : defaultPinned)

    // Первичная загрузка состояния при старте / обновлении страницы
    async function bootstrap() {
        try {
            const info = await api.get('/system/info', { skipAuthRedirect: true })
            systemInfo.value = { ...systemInfo.value, ...info }

            applyDefaultLang(info?.default_lang)
            applyDefaultTheme(info?.default_theme)
        } catch {
            // Если бэкенд временно недоступен, оставляем дефолты
        }

        if (systemInfo.value.auth_mode === 'none' || tokenStorage.get()) {
            await loadSessionData()
        }
        initialized.value = true
    }


    async function loadSessionData() {
        try {
            const [me, whList, printerList] = await Promise.all([
                api.get('/auth/me'),
                api.get('/warehouses').catch(() => []),
                api.get('/print/printers').catch(() => [])
            ])
            user.value = me
            if (Array.isArray(whList) && whList.length > 0) {
                warehouse.value = whList[0]
            }
            if (Array.isArray(printerList)) {
                printers.value = printerList
            }
        } catch {
            user.value = null
        }
    }


    async function login({ login, password, externalToken }) {
        const isExternal = systemInfo.value.auth_mode === 'external'

        const res = isExternal
            ? await api.post('/auth/login', {}, { token: externalToken, skipAuthRedirect: true })
            : await api.post('/auth/login', { login, ...(password ? { password } : {}) }, { skipAuthRedirect: true })

        if (res?.token) {
            tokenStorage.set(res.token)
        }
        await loadSessionData()
    }

    function logout() {
        tokenStorage.clear()
        user.value = null
    }

    function saveWorkstation(thermalId, docId) {
        workstation.value.thermalPrinterId = thermalId
        workstation.value.docPrinterId = docId
        thermalId ? localStorage.setItem('wms_thermal_printer', thermalId) : localStorage.removeItem('wms_thermal_printer')
        docId ? localStorage.setItem('wms_doc_printer', docId) : localStorage.removeItem('wms_doc_printer')
    }

    async function renameWarehouse(newName) {
        if (!warehouse.value.id) return
        const updated = await api.patch(`/warehouses/${warehouse.value.id}`, { name: newName })
        warehouse.value.name = updated?.name || newName
    }

    function pinNav(path) {
        if (!pinnedPaths.value.includes(path)) {
            pinnedPaths.value.push(path)
            localStorage.setItem('wms_pinned_nav', JSON.stringify(pinnedPaths.value))
        }
    }

    function unpinNav(path) {
        const idx = pinnedPaths.value.indexOf(path)
        if (idx !== -1) {
            pinnedPaths.value.splice(idx, 1)
            localStorage.setItem('wms_pinned_nav', JSON.stringify(pinnedPaths.value))
        }
    }

    return {
        initialized,
        mobileMenuOpen,
        user,
        systemInfo,
        warehouse,
        printers,
        workstation,
        pinnedPaths,
        bootstrap,
        login,
        logout,
        saveWorkstation,
        renameWarehouse,
        pinNav,
        unpinNav
    }
})
