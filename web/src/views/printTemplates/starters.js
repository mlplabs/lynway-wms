const STARTERS = {
    'cell.label': {
        width_mm: 58,
        height_mm: 40,
        elements: [
            { type: 'rect', x: 1, y: 1, w: 56, h: 38 },
            { type: 'text', x: 3, y: 3, w: 52, h: 8, font_size: 10, bold: true, align: 'C', value: '{{.Title}}' },
            { type: 'barcode_128', x: 3, y: 14, w: 52, h: 16, value: '{{.Code}}' },
            { type: 'text', x: 3, y: 32, w: 52, h: 5, font_size: 8, align: 'C', value: '{{.Code}}' }
        ]
    },
    'item.label': {
        width_mm: 58,
        height_mm: 40,
        elements: [
            { type: 'rect', x: 1, y: 1, w: 56, h: 38 },
            { type: 'text', x: 3, y: 3, w: 52, h: 7, font_size: 9, bold: true, value: '{{.Title}}' },
            { type: 'text', x: 3, y: 11, w: 52, h: 5, font_size: 7, value: 'Арт: {{.Article}}' },
            { type: 'ean_13', x: 3, y: 18, w: 52, h: 16, value: '{{.Barcode}}' },
            { type: 'text', x: 3, y: 35, w: 52, h: 4, font_size: 7, align: 'C', value: '{{.Barcode}}' }
        ]
    },
    'container.label': {
        width_mm: 58,
        height_mm: 40,
        elements: [
            { type: 'rect', x: 1, y: 1, w: 56, h: 38 },
            { type: 'text', x: 3, y: 3, w: 52, h: 8, font_size: 10, bold: true, align: 'C', value: '{{.Title}}' },
            { type: 'barcode_128', x: 3, y: 14, w: 52, h: 16, value: '{{.Code}}' },
            { type: 'text', x: 3, y: 32, w: 52, h: 5, font_size: 8, align: 'C', value: '{{.Code}}' }
        ]
    },
    'employee.badge': {
        width_mm: 90,
        height_mm: 60,
        elements: [
            { type: 'rect', x: 1, y: 1, w: 88, h: 58 },
            { type: 'text', x: 5, y: 5, w: 80, h: 12, font_size: 14, bold: true, align: 'C', value: '{{.Title}}' },
            { type: 'text', x: 5, y: 20, w: 80, h: 8, font_size: 10, align: 'C', value: '{{.Name}}' },
            { type: 'qr', x: 5, y: 32, w: 22, h: 22, value: '{{.Code}}' },
            { type: 'text', x: 30, y: 32, w: 55, h: 10, font_size: 9, value: '{{.Position}}' }
        ]
    },
    'document.a4': {
        orientation: 'P',
        elements: [
            { type: 'text', x: 20, y: 20, w: 170, h: 12, font_size: 16, bold: true, value: '{{.Title}}' }
        ]
    }
}

export function createStarter(printType, name) {
    const source = STARTERS[printType] || STARTERS['cell.label']
    const starter = JSON.parse(JSON.stringify(source))
    return {
        name: name || '',
        ...starter
    }
}

export function formatStarter(printType, name) {
    return JSON.stringify(createStarter(printType, name), null, 2)
}
