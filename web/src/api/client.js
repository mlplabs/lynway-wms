import { currentLang } from '@/composables/useI18n'

const TOKEN_KEY = 'wms_token'

export const tokenStorage = {
    get: () => localStorage.getItem(TOKEN_KEY),
    set: (token) => localStorage.setItem(TOKEN_KEY, token),
    clear: () => localStorage.removeItem(TOKEN_KEY)
}

export class ApiError extends Error {
    constructor(message, status, code) {
        super(message)
        this.status = status
        this.code = code
    }
}

async function request(method, path, { params, body, headers: customHeaders, token: overrideToken, skipAuthRedirect, timeout } = {}) {
    let url = `/api/v1${path}`
    if (params) {
        const query = new URLSearchParams()
        Object.entries(params).forEach(([k, v]) => {
            if (v !== undefined && v !== null && v !== '') query.append(k, v)
        })
        const qs = query.toString()
        if (qs) url += `?${qs}`
    }

    const headers = {
        'Accept-Language': currentLang.value,
        ...(customHeaders || {})
    }

    const token = overrideToken || tokenStorage.get()
    if (token) {
        headers['Authorization'] = `Bearer ${token}`
    }

    const init = { method, headers }

    if (body !== undefined) {
        if (body instanceof FormData) {
            init.body = body
        } else {
            headers['Content-Type'] = 'application/json'
            init.body = JSON.stringify(body)
        }
    }

    let timeoutId = null
    if (timeout) {
        const controller = new AbortController()
        init.signal = controller.signal
        timeoutId = setTimeout(() => controller.abort(), timeout)
    }

    let res
    try {
        res = await fetch(url, init)
    } finally {
        if (timeoutId) clearTimeout(timeoutId)
    }

    if (res.status === 401 && !skipAuthRedirect) {
        tokenStorage.clear()
        if (window.location.pathname !== '/login') {
            window.location.href = '/login'
        }
        throw new ApiError('Unauthorized', 401)
    }

    const text = await res.text()
    const json = text ? JSON.parse(text) : {}

    if (!res.ok) {
        const msg = json?.error?.message || json?.message || `HTTP ${res.status}`
        const code = json?.error?.code || null
        throw new ApiError(msg, res.status, code)
    }

    return json.data !== undefined ? json.data : json
}

export const api = {
    get: (path, opts) => request('GET', path, opts),
    post: (path, body, opts) => request('POST', path, { ...opts, body }),
    patch: (path, body, opts) => request('PATCH', path, { ...opts, body }),
    delete: (path, opts) => request('DELETE', path, opts)
}
