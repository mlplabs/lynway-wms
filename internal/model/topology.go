package model

// Warehouse склад
type Warehouse struct {
	ID   int
	Name string
}

// Zone зона
type Zone struct {
	ID          int
	Name        string
	Type        string
	IsSystem    bool
	WarehouseID int
	HasCells    bool
	AllowCarry  bool
}

// Cell ячейка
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
	NotAllowedIn  bool
	NotAllowedOut bool
	IsService     bool
	IsSizeFree    bool
	IsWeightFree  bool
}
