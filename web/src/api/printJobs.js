import { api } from './client'

export const printJobsApi = {
    list: () => api.get('/print-jobs')
}
