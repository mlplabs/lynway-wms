package dbo

import "time"

type Warehouse struct {
	ID   int
	Name string
}

type Zone struct {
	ID          int
	Name        string
	Type        string
	IsSystem    bool
	WarehouseID int
	HasCells    bool
}

type Cell struct {
	ID            int
	Name          string
	WhsID         int
	ZoneID        int
	PassageID     int
	RackID        int
	SectionID     int
	Floor         int
	Number        int
	IsService     bool
	IsSizeFree    bool
	IsWeightFree  bool
	NotAllowedIn  bool
	NotAllowedOut bool
}

type UserData struct {
	Id       int
	Login    string
	Password string
	Code     string
}

type UpdateItemParams struct {
	ID             int
	Name           string
	ManufacturerID *int
	SKU            *string
	Barcode        *string
	Description    *string
	Tags           []string
	Attributes     []byte
	UpdatedBy      *int
}

type CreateManufacturerParams struct {
	Name      string
	CreatedBy *int
}

type UpdateManufacturerParams struct {
	ID        int
	Name      string
	UpdatedBy *int
}

type CreateItemParams struct {
	Name           string
	ManufacturerID *int
	SKU            *string
	Barcode        *string
	Description    *string
	Tags           []string
	Attributes     []byte
	CreatedBy      *int
}

type Printer struct {
	Id      int    // ID принтера в системе
	Name    string // Наименование принтера
	AgentId int    // ID агента, на котором настроен принтер
	Type    string // Тип принтера: thermal | document
}

type UserSettings struct {
	ThermalPrinterID  *int
	DocumentPrinterID *int
}
type CreateAgentInfoParams struct {
	Token     string
	Printers  []Printer
	CreatedBy *int
}

type UpdateAgentInfoParams struct {
	ID        int
	Token     string
	Printers  []Printer
	UpdatedBy *int
}

type User struct {
	ID                 int
	Login              string
	Name               string
	PasswordHash       *string
	IsActive           bool
	MustChangePassword bool
}

type CreateUserParams struct {
	Login              string
	Name               string
	PasswordHash       *string
	ExternalSub        *string
	IsActive           bool
	MustChangePassword bool
	CreatedBy          *int
}

type UpdateUserParams struct {
	ID                 int
	Login              string
	Name               string
	PasswordHash       *string
	IsActive           bool
	MustChangePassword bool
	UpdatedBy          *int
}

type Agent struct {
	ID          int
	Name        string
	Type        string
	Description *string
	Token       string
	IsActive    bool
	LastSeenAt  *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type CreateAgentParams struct {
	Name        string
	Type        string
	Description *string
	Token       string
	IsActive    bool
	CreatedBy   *int
}

type UpdateAgentParams struct {
	ID          int
	Name        string
	Type        string
	Description *string
	IsActive    bool
	UpdatedBy   *int
}

type CreateContainerParams struct {
	Name      string
	Type      int
	CreatedBy *int
}

//type BalanceFilter struct {
//	Query       string
//	WarehouseID *int
//	ZoneID      *int
//	CellID      *int
//	ContainerID *int
//	ItemID      *int
//	RowType     string // "" | "item" | "empty_container"
//	Cursor      string // формат: "whs:zone:cell:cnt:itm"
//	Limit       int
//}
