package barcodes

// InternalBarcode содержит разобранные данные из внутреннего штрихкода
type InternalBarcode struct {
	Format      string // "EAN-8" или "EAN-13"
	Prefix      int    // Префикс (20–29 для EAN-13; 0 для EAN-8)
	CompanyCode int    // Код компании
	ItemID      int    // ID товара
}
