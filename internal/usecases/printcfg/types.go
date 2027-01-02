package printcfg

import (
	"context"
	"errors"
	"fmt"
	"math"
)

// PrinterKind — укрупнённый вид устройства, необходимый для печати.
type PrinterKind string

const (
	Thermal  PrinterKind = "thermal"
	Document PrinterKind = "document"
)

// Valid проверяет, что вид принтера поддерживается.
func (k PrinterKind) Valid() bool {
	return k == Thermal || k == Document
}

// PrintType — идентификатор внутреннего контракта, а не пользовательская сущность.
type PrintType string

const (
	TypeCellLabel      PrintType = "cell.label"
	TypeItemLabel      PrintType = "item.label"
	TypeContainerLabel PrintType = "container.label"
	TypeBadge          PrintType = "employee.badge"
	TypeDocument       PrintType = "document.a4"
)

// Valid проверяет, что тип печати относится к поддерживаемым внутренним контрактам.
func (t PrintType) Valid() bool {
	switch t {
	case TypeCellLabel, TypeItemLabel, TypeContainerLabel, TypeBadge, TypeDocument:
		return true
	default:
		return false
	}
}

// PrinterKind возвращает вид принтера, необходимый для типа печати.
func (t PrintType) PrinterKind() PrinterKind {
	if t == TypeDocument {
		return Document
	}
	return Thermal
}

// MediaKind возвращает вид носителя, соответствующий типу печати.
func (t PrintType) MediaKind() MediaKind {
	if t == TypeDocument {
		return MediaDocument
	}
	return MediaLabel
}

type MediaKind string

const (
	MediaLabel    MediaKind = "label"
	MediaDocument MediaKind = "document"
)

// Media описывает загруженный рулон или формат бумаги.
type Media struct {
	Kind     MediaKind
	WidthMM  float64
	HeightMM float64
}

const mediaToleranceMM = 0.01

// matches проверяет совместимость фактического носителя с ожидаемым без масштабирования размеров.
func (m Media) matches(expected Media) bool {
	if expected.Kind != "" && m.Kind != expected.Kind {
		return false
	}
	if expected.WidthMM > 0 && math.Abs(m.WidthMM-expected.WidthMM) > mediaToleranceMM {
		return false
	}
	if expected.HeightMM > 0 && math.Abs(m.HeightMM-expected.HeightMM) > mediaToleranceMM {
		return false
	}
	return true
}

// Template — часть данных шаблона печати, необходимая для подбора параметров печати.
// Media — физический носитель, под который рассчитан шаблон.
type Template struct {
	ID        int
	PrintType PrintType
	Media     Media
}

// Capabilities описывают возможности принтера. Совместимость носителя проверяется
// по фактически загруженному носителю, поэтому шаблон никогда не масштабируется молча.
type Capabilities struct {
	Kinds []PrinterKind
}

// Supports сообщает, поддерживает ли принтер указанный вид печати.
func (c Capabilities) Supports(kind PrinterKind) bool {
	for _, candidate := range c.Kinds {
		if candidate == kind {
			return true
		}
	}
	return false
}

// Printer — принтер вместе с его текущим состоянием.
// LoadedMedia равен nil, если состояние носителя неизвестно.
type Printer struct {
	ID           int
	Name         string
	Online       bool
	Capabilities Capabilities
	LoadedMedia  *Media
}

// PrinterCatalog предоставляет состояние принтеров для подбора параметров печати.
type PrinterCatalog interface {
	ListPrinters(ctx context.Context) ([]Printer, error)
}

// TemplateCatalog предоставляет метаданные шаблонов для подбора параметров печати.
type TemplateCatalog interface {
	GetTemplate(ctx context.Context, id int) (*Template, error)
}

// Status сообщает вызывающему коду, чего не хватает или что мешает созданию задания.
type Status string

const (
	StatusReady               Status = "ready"
	StatusNeedTemplate        Status = "need_template"
	StatusTemplateUnavailable Status = "template_unavailable"
	StatusNeedPrinter         Status = "need_printer"
	StatusNeedMedia           Status = "need_media"
	StatusMismatch            Status = "mismatch"
	StatusPrinterUnavailable  Status = "printer_unavailable"
)

type PrinterOption struct {
	ID     int
	Name   string
	Online bool
}

// PrintSetup — результат подбора параметров для одного типа печати.
// После обнаружения блокирующего состояния сервис не подменяет шаблон или принтер самостоятельно.
type PrintSetup struct {
	Status         Status
	PrintType      PrintType
	TemplateID     int
	ExpectedMedia  Media
	PrinterID      *int
	PrinterName    string
	PrinterOptions []PrinterOption
	Reason         string
}

// AllPrintTypes возвращает поддерживаемые типы печати в порядке отображения.
func AllPrintTypes() []PrintType {
	return []PrintType{TypeCellLabel, TypeItemLabel, TypeContainerLabel, TypeBadge, TypeDocument}
}

var (
	ErrInvalidPrintType     = errors.New("invalid print type")
	ErrInvalidPrinterKind   = errors.New("invalid printer kind")
	ErrInvalidSetting       = errors.New("invalid print setting")
	ErrUserScopeUnavailable = errors.New("user print settings are unavailable")
	ErrTemplateNotFound     = errors.New("template not found")
	ErrTemplateIncompatible = errors.New("template incompatible with print type")
	ErrPrinterNotFound      = errors.New("printer not found")
	ErrPrinterIncompatible  = errors.New("printer incompatible with print type")
)

// expectedMedia возвращает ожидаемый носитель шаблона, подставляя вид по типу печати при его отсутствии.
func expectedMedia(template *Template, printType PrintType) Media {
	media := template.Media
	if media.Kind == "" {
		media.Kind = printType.MediaKind()
	}
	return media
}

// formatMedia форматирует описание носителя для диагностических сообщений.
func formatMedia(media Media) string {
	return fmt.Sprintf("%s %.2fx%.2f", media.Kind, media.WidthMM, media.HeightMM)
}
