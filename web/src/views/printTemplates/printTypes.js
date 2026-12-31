export const PRINT_TYPES = [
    { value: 'cell.label', labelKey: 'cellLabel' },
    { value: 'item.label', labelKey: 'itemLabel' },
    { value: 'container.label', labelKey: 'containerLabel' },
    { value: 'employee.badge', labelKey: 'employeeBadge' },
    { value: 'document.a4', labelKey: 'documentA4' }
]

export const PRINT_TYPE_LABEL_KEYS = Object.fromEntries(
    PRINT_TYPES.map((type) => [type.value, type.labelKey])
)

export function printTypeLabel(value, types) {
    const key = PRINT_TYPE_LABEL_KEYS[value]
    return (key && types?.[key]) || value || '—'
}

export function formatNumber(value) {
    const num = Number(value)
    if (!Number.isFinite(num)) return '—'
    return String(Math.round(num * 100) / 100)
}

export function isDocumentMediaKind(kind) {
    return kind === 'document'
}
