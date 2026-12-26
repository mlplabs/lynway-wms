import { api } from './client'

const extractSuggestList = (res, key) => {
    if (Array.isArray(res)) return res
    if (res && Array.isArray(res[key])) return res[key]
    if (res && Array.isArray(res.items)) return res.items
    return []
}

export const catalogApi = {
    getItems: (params) => api.get('/items', { params }),
    suggestItems: (q, l = 10) =>
        api.get('/items/suggest', { params: { q, l } }).then((res) => extractSuggestList(res, 'items')),
    getItemDetails: (id) => api.get(`/items/${id}/details`),

    createItem: (payload) => api.post('/items/resolve', payload).then((res) => res?.item || res),
    updateItem: (id, payload) => api.patch(`/items/${id}`, payload),

    getManufacturers: (params) => api.get('/manufacturers', { params }),
    getManufacturer: (id) => api.get(`/manufacturers/${id}`),
    updateManufacturer: (id, payload) => api.patch(`/manufacturers/${id}`, payload),
    suggestManufacturers: (q, l = 10) =>
        api.get('/manufacturers/suggest', { params: { q, l } }).then((res) => extractSuggestList(res, 'manufacturers')),
    resolveManufacturer: (name) =>
        api.post('/manufacturers/resolve', { name }).then((res) => res?.manufacturer || res),

    suggestTags: (q, l = 10) =>
        api.get('/items/tags/suggest', { params: { q, l } }).then((res) => extractSuggestList(res, 'tags')),

    uploadImage: (itemId, file) => {
        const fd = new FormData()
        fd.append('file', file)
        return api.post(`/items/${itemId}/images`, fd)
    },
    deleteImage: (itemId, imageId) => api.delete(`/items/${itemId}/images/${imageId}`),
    getImageFileUrl: (itemId, imageId) => `/api/v1/items/${itemId}/images/${imageId}/file`,

    deleteItem: (id) => api.delete(`/items/${id}`),
    deleteManufacturer: (id) => api.delete(`/manufacturers/${id}`),
}
