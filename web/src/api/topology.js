import { api } from './client'

export const topologyApi = {
    // Зоны
    getZones: (warehouseId) => api.get('/zones', { params: { warehouse_id: warehouseId } }),
    createZone: (payload) => api.post('/zones', payload),
    updateZone: (id, payload) => api.patch(`/zones/${id}`, payload),
    deleteZone: (id) => api.delete(`/zones/${id}`),

    // Ячейки
    getCells: (zoneId) => api.get('/cells', { params: { zone_id: zoneId } }),
    getCellDetails: (id) => api.get(`/cells/${id}`),
    generateCells: (payload) => api.post('/cells/generate', payload),
    updateCell: (id, payload) => api.patch(`/cells/${id}`, payload),
    batchDeleteCells: (cellIds) => api.post('/cells/batch-delete', { cell_ids: cellIds }),
    batchPrintByAxes: (payload) => api.post('/cells/batch-print', payload),
    batchDeleteByAxes: (payload) => api.post('/cells/batch-delete-axes', payload),

    getTopologyTree: (warehouseId, zoneId = null) =>
        api.get('/topology/tree', {
            params: {
                warehouse_id: warehouseId,
                ...(zoneId ? { zone_id: zoneId } : {})
            }
        }),
    getTopologyCells: (params) => api.get('/topology/cells', { params }),
}
