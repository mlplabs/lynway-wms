package printcfg

import "github.com/mlplabs/lynway-wms/internal/usecases/workconfig"

// KeyPrinterForKind возвращает ключ настройки принтера для вида устройства.
func KeyPrinterForKind(kind PrinterKind) workconfig.Key {
	return workconfig.Key("print.printer." + string(kind))
}

// KeyPrinterForType возвращает ключ настройки принтера для конкретного типа печати.
func KeyPrinterForType(printType PrintType) workconfig.Key {
	return workconfig.Key("print.printer." + string(printType))
}

// KeyTemplateForType возвращает ключ настройки шаблона для типа печати.
func KeyTemplateForType(printType PrintType) workconfig.Key {
	return workconfig.Key("print.template." + string(printType))
}
