import { api } from './client'

export const historyApi = {
    getHistory(params) {
        // params: { cursor, limit, q, operation_type, user_id, date_from, date_to, ... }
        return api.get('/history', { params })
    },
    getHistoryEntry(id) {
        return api.get(`/history/${id}`)
    }
}
