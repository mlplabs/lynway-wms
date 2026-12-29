import { api } from './client'

export const agentsApi = {
    list: () => api.get('/agents'),
    create: (payload) => api.post('/agents', payload),
    update: (id, payload) => api.patch(`/agents/${id}`, payload),
    rotateToken: (id) => api.post(`/agents/${id}/token`)
}
