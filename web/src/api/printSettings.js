import { api } from './client'

export const printSettingsApi = {
    getBase: () => api.get('/settings/base/print'),
    updateBase: (payload) => api.patch('/settings/base/print', payload)
}
