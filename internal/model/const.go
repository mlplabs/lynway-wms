package model

// Максимальный размер загружаемого изображения товара
const MaxItemImageSize = 10 << 20 // 10 МБ

const (
	ActionFound   ResolveAction = "FOUND"
	ActionUpdated ResolveAction = "UPDATED"
	ActionCloned  ResolveAction = "CLONED"
	ActionCreated ResolveAction = "CREATED"
)

// Типы зон
const (
	// ZoneTypeDispatch тип зоны Отгрузка
	ZoneTypeDispatch ZoneType = "DISPATCH"
	// ZoneTypeStorage тип зоны Хранение
	ZoneTypeStorage ZoneType = "STORAGE"
	// ZoneTypeReceiving тип зоны Приемка
	ZoneTypeReceiving ZoneType = "RECEIVING"
)

// Элемент сканирования
const (
	ScanEntityItem      ScanEntityType = "ITEM"
	ScanEntityCell      ScanEntityType = "CELL"
	ScanEntityContainer ScanEntityType = "CONTAINER"
)
