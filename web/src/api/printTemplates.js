import { api } from './client'

export const printTemplatesApi = {
    list: () => api.get('/print-templates'),
    get: (id) => api.get(`/print-templates/${id}`),
    create: (payload) => api.post('/print-templates', payload),
    update: (id, payload) => api.patch(`/print-templates/${id}`, payload),
    remove: (id) => api.delete(`/print-templates/${id}`),
    preview: (printType, body) => api.post('/print-templates/preview', {
        print_type: printType,
        body
    })
}
