import { api } from './client'

export const balancesApi = {
    getBalances(params) {
        // params: { cursor, limit, q, warehouse_id, zone_id, cell_id, item_id, ... }
        return api.get('/balances', { params })
    },
    getBalance(id) {
        return api.get(`/balances/${id}`)
    }
}
