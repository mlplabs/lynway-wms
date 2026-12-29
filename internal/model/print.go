package model

import (
	"time"

	"github.com/mlplabs/lynway-wms/pkg/dto"
)

// Agent внешний локальный исполнитель (печать, оборудование, датчики и т.п.),
// авторизующийся собственным токеном без JWT.
type Agent struct {
	Id          int
	Name        string
	Type        string
	Description *string
	Token       string
	IsActive    bool
	LastSeenAt  *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

const (
	PrinterTypeThermal  = "thermal"
	PrinterTypeDocument = "document"
)

// Printer принтер для печати
type Printer struct {
	Id       int    // ID принтера в системе
	Name     string // Наименование принтера
	AgentId  int    // ID агента, на котором настроен принтер
	Type     string // Тип принтера: thermal | document
	IsOnline bool   // Принтер на связи
}

// PrintJobRow строка очереди печати для административного списка
type PrintJobRow struct {
	Id            int
	PrinterId     *int
	PrinterName   *string
	PrinterType   *string
	PrintType     *int
	Status        int
	ErrorText     *string
	CreatedBy     *int
	CreatedByName *string
	CreatedAt     time.Time
}

// PrintQueueTask элемент очереди печати
type PrintQueueTask struct {
	Id           int               // ID задачи
	PrintType    dto.PrintTaskType // Тип печати
	Printer      *Printer          // Принтер + агент
	EntityId     int               // ID данных
	EntityTypeId dto.EntityTypeId  // Тип данных
}

type PrintTask struct {
	Id           int               // ID задачи
	Type         dto.PrintTaskType // Тип задачи
	PrinterName  string            // Название принтера, на который надо печатать
	EntityId     int               // ID данных
	EntityTypeId dto.EntityTypeId  // ID типа данных
	Data         string            // RAW (base64) данные для печати
	Labels       map[string]string // Доп информация для этикетки
	ToFile       bool              // Признак печати в файл
}

type AgentInfo struct {
	Token    string
	Printers []Printer
}

func (a *AgentInfo) FromDTO(ar *dto.AgentInfoRequest) *AgentInfo {
	for _, p := range ar.Printers {
		a.Printers = append(a.Printers, Printer{
			Name: p.PrinterName,
			Type: p.Type,
		})
	}
	return a
}

type PrintTaskStatus struct {
	Id     int
	Status dto.TaskStatus
}

func (pts *PrintTaskStatus) FromDTO(ptsr *dto.UpdatePrintTaskStatusRequest) *PrintTaskStatus {
	pts.Id = ptsr.Id
	pts.Status = ptsr.Status
	return pts
}
