import { defineStore } from 'pinia'
import { ref } from 'vue'
import { api, tokenStorage } from '@/api/client'
import { applyDefaultLang } from '@/composables/useI18n'
import { applyDefaultTheme } from '@/composables/useTheme'

export const useAppStore = defineStore('app', () => {
    const initialized = ref(false)
    const mobileMenuOpen = ref(false)
    const passwordPanelOpen = ref(false)

    const user = ref(null)
    const systemInfo = ref({
        version: '',
        auth_enabled: true,      // требуется ли авторизация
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
    const serverOnline = ref(null)

    let serverPingTimer = null
    let serverPingInFlight = false

    async function checkServerHealth() {
        if (serverPingInFlight) return
        serverPingInFlight = true
        try {
            await api.get('/system/info', {
                skipAuthRedirect: true,
                timeout: 1500
            })
            serverOnline.value = true
        } catch {
            serverOnline.value = false
        } finally {
            serverPingInFlight = false
        }
    }

    function startServerPing(intervalMs = 2000) {
        if (serverPingTimer) return
        checkServerHealth()
        serverPingTimer = setInterval(checkServerHealth, intervalMs)
    }

    function stopServerPing() {
        if (serverPingTimer) {
            clearInterval(serverPingTimer)
            serverPingTimer = null
        }
    }

    const workstation = ref({
        thermalPrinterId: null,
        docPrinterId: null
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

        if (!systemInfo.value.auth_enabled || tokenStorage.get()) {
            await loadSessionData()
        }
        initialized.value = true
    }


    async function loadSessionData() {
        try {
            const [me, whList] = await Promise.all([
                api.get('/me'),
                api.get('/warehouses').catch(() => [])
            ])
            user.value = me
            if (Array.isArray(whList) && whList.length > 0) {
                warehouse.value = whList[0]
            }
            printers.value = Array.isArray(me?.printers) ? me.printers : []
            workstation.value = {
                thermalPrinterId: me?.settings?.thermal_printer_id ?? null,
                docPrinterId: me?.settings?.document_printer_id ?? null
            }
        } catch {
            user.value = null
        }
    }


    async function login({ login, password }) {
        const payload = { login }
        if (password) payload.password = password

        const res = await api.post('/auth/login', payload, { skipAuthRedirect: true })

        if (res?.token) {
            tokenStorage.set(res.token)
        }
        await loadSessionData()
    }

    function logout() {
        tokenStorage.clear()
        user.value = null
        printers.value = []
        workstation.value = {
            thermalPrinterId: null,
            docPrinterId: null
        }
        passwordPanelOpen.value = false
    }

    async function changePassword({ currentPassword, newPassword }) {
        const payload = { new_password: newPassword }
        if (currentPassword) payload.current_password = currentPassword
        await api.post('/auth/change-password', payload)
        if (user.value) {
            user.value = { ...user.value, must_change_password: false }
        }
    }

    async function saveWorkstation(thermalId, docId) {
        const settings = await api.patch('/me/settings', {
            thermal_printer_id: thermalId ?? null,
            document_printer_id: docId ?? null
        })
        workstation.value = {
            thermalPrinterId: settings?.thermal_printer_id ?? null,
            docPrinterId: settings?.document_printer_id ?? null
        }
        return settings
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
        passwordPanelOpen,
        user,
        systemInfo,
        warehouse,
        printers,
        serverOnline,
        workstation,
        pinnedPaths,
        startServerPing,
        stopServerPing,
        bootstrap,
        login,
        logout,
        changePassword,
        saveWorkstation,
        renameWarehouse,
        pinNav,
        unpinNav
    }
})
