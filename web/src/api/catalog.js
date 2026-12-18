import { api } from './client'

export const catalogApi = {
    getItems: (params) => api.get('/items', { params }),
    suggestItems: (q, l = 20) => api.get('/items/suggest', { params: { q, l } }),
    getItemDetails: (id) => api.get(`/items/${id}/details`),

    createItem: (payload) => api.post('/items/resolve', payload).then((res) => res?.item || res),
    updateItem: (id, payload) => api.patch(`/items/${id}`, payload),

    getManufacturers: (params) => api.get('/manufacturers', { params }),
    updateManufacturer: (id, payload) => api.patch(`/manufacturers/${id}`, payload),

    suggestManufacturers: (q, l = 20) => api.get('/manufacturers/suggest', { params: { q, l } }),
    resolveManufacturer: (name) =>
        api.post('/manufacturers/resolve', { name }).then((res) => res?.manufacturer || res),

    uploadImage: (itemId, file) => {
        const fd = new FormData()
        fd.append('file', file)
        return api.post(`/items/${itemId}/images`, fd)
    },
    deleteImage: (itemId, imageId) => api.delete(`/items/${itemId}/images/${imageId}`),
    getImageFileUrl: (itemId, imageId) => `/api/v1/items/${itemId}/images/${imageId}/file`
}
