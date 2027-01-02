// web/src/router/index.js
import { createRouter, createWebHistory } from 'vue-router'
import { useAppStore } from '@/stores/app'
import { tokenStorage } from '@/api/client'
import AppLayout from '@/components/layout/AppLayout.vue'
import LoginView from '@/views/LoginView.vue'
import ItemsView from '@/views/items/ItemsView.vue'
import PlaceholderView from '@/components/PlaceholderView.vue'
import ManufacturersView from "@/views/manufacturers/ManufacturersView.vue";
import TopologyView from "@/views/topology/TopologyView.vue";
import BalancesView from "@/views/balances/BalancesView.vue";
import HistoryView from "@/views/history/HistoryView.vue";
import UsersView from "@/views/users/UsersView.vue";
import AgentsView from "@/views/agents/AgentsView.vue";
import PrintJobsView from "@/views/printJobs/PrintJobsView.vue";
import PrintTemplatesView from "@/views/printTemplates/PrintTemplatesView.vue";
import SettingsView from "@/views/settings/SettingsView.vue";
import AdminDesktopView from "@/views/desktops/AdminDesktopView.vue";
import HomeView from "@/views/HomeView.vue";
import StorageDesktopView from "@/views/desktops/StorageDesktopView.vue";
import CatalogDesktopView from "@/views/desktops/CatalogDesktopView.vue";
import SetupDesktopView from "@/views/desktops/SetupDesktopView.vue";

const router = createRouter({
    history: createWebHistory(),
    routes: [
        { path: '/login', component: LoginView, meta: { public: true } },
        {
            path: '/',
            component: AppLayout,
            children: [
                { path: '', component: HomeView },
                { path: 'storage', component: StorageDesktopView },
                { path: 'catalog', component: CatalogDesktopView },
                { path: 'setup', component: SetupDesktopView },
                { path: 'balances', component: BalancesView },
                { path: 'history', component: HistoryView },
                { path: 'containers', component: PlaceholderView, meta: { titleKey: 'containers' } },
                { path: 'items', component: ItemsView },
                { path: 'manufacturers', component: ManufacturersView },
                { path: 'topology', component: TopologyView },
                { path: 'admin', component: AdminDesktopView },
                { path: 'print-jobs', component: PrintJobsView },
                { path: 'print-templates', component: PrintTemplatesView },
                { path: 'settings', component: SettingsView },
                { path: 'users', component: UsersView },
                { path: 'agents', component: AgentsView }
            ]
        }
    ]
})

router.beforeEach(async (to) => {
    const store = useAppStore()
    if (!store.initialized) {
        await store.bootstrap()
    }

    const isAuthDisabled = !store.systemInfo.auth_enabled
    const isAuthenticated = isAuthDisabled || Boolean(tokenStorage.get())

    if (!to.meta.public && !isAuthenticated) {
        return '/login'
    }
    if (to.path === '/login' && isAuthenticated) {
        return '/'
    }
})

export default router
