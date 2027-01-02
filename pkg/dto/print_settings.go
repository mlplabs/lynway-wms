package dto

// PrintSettings настройки печати для экрана: собственные значения слоя,
// эффективные значения и источники.
type PrintSettings struct {
	Scope      string              `json:"scope" example:"base"` // base | user
	UserID     int                 `json:"user_id,omitempty" example:"1"`
	Printers   PrintKindSettings   `json:"printers"`
	PrintTypes []PrintTypeSettings `json:"print_types"`
}

// PrintKindSettings настройки принтеров по видам устройств.
type PrintKindSettings struct {
	Thermal  PrintPrinterSetting `json:"thermal"`
	Document PrintPrinterSetting `json:"document"`
}

// PrintPrinterSetting состояние настройки принтера в слое и эффективное значение.
type PrintPrinterSetting struct {
	Own       PrintPrinterOwn       `json:"own"`
	Effective PrintPrinterEffective `json:"effective"`
	Status    string                `json:"status"` // ok | need_printer | not_found | incompatible | unavailable | need_media | mismatch | invalid
	Reason    string                `json:"reason,omitempty"`
}

// PrintPrinterOwn собственное значение принтера в слое: unset | auto | set | invalid.
type PrintPrinterOwn struct {
	State     string `json:"state"`
	PrinterID *int   `json:"printer_id"`
}

// PrintPrinterEffective эффективный принтер и источник значения.
type PrintPrinterEffective struct {
	State     string `json:"state"` // set | auto | invalid
	PrinterID *int   `json:"printer_id"`
	Name      string `json:"name,omitempty"`
	Source    string `json:"source"` // base | user | auto | none
}

// PrintTypeSettings настройки одного типа печати.
type PrintTypeSettings struct {
	PrintType string               `json:"print_type"`
	Printer   PrintPrinterSetting  `json:"printer"`
	Template  PrintTemplateSetting `json:"template"`
	Status    string               `json:"status"`
	Reason    string               `json:"reason,omitempty"`
}

// PrintTemplateSetting состояние настройки шаблона в слое и эффективное значение.
type PrintTemplateSetting struct {
	Own       PrintTemplateOwn       `json:"own"`
	Effective PrintTemplateEffective `json:"effective"`
	Status    string                 `json:"status"` // ok | need_template | disabled | not_found | type_mismatch | invalid
	Reason    string                 `json:"reason,omitempty"`
}

// PrintTemplateOwn собственное значение шаблона в слое: unset | disabled | set | invalid.
type PrintTemplateOwn struct {
	State      string `json:"state"`
	TemplateID *int   `json:"template_id"`
}

// PrintTemplateEffective эффективный шаблон и источник значения.
type PrintTemplateEffective struct {
	State      string `json:"state"` // set | disabled | unset | invalid
	TemplateID *int   `json:"template_id"`
	Source     string `json:"source"` // base | user | none
}

// PrintSettingsPatch точечное изменение настроек печати в одном слое.
type PrintSettingsPatch struct {
	Printers   *PrintKindSettingsPatch   `json:"printers,omitempty"`
	PrintTypes map[string]PrintTypePatch `json:"print_types,omitempty"`
}

// PrintKindSettingsPatch изменения принтеров по видам устройств.
type PrintKindSettingsPatch struct {
	Thermal  *PrintPrinterPatch `json:"thermal,omitempty"`
	Document *PrintPrinterPatch `json:"document,omitempty"`
}

// PrintTypePatch изменения настроек одного типа печати.
type PrintTypePatch struct {
	Printer  *PrintPrinterPatch  `json:"printer,omitempty"`
	Template *PrintTemplatePatch `json:"template,omitempty"`
}

// PrintPrinterPatch операция над настройкой принтера: unset | auto | set.
type PrintPrinterPatch struct {
	State     string `json:"state" example:"set"` // unset | auto | set
	PrinterID *int   `json:"printer_id,omitempty" example:"3"`
}

// PrintTemplatePatch операция над настройкой шаблона: unset | disabled | set.
type PrintTemplatePatch struct {
	State      string `json:"state" example:"set"` // unset | disabled | set
	TemplateID *int   `json:"template_id,omitempty" example:"2"`
}
