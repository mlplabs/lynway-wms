package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/mlplabs/lynway-wms/internal/model"
	"github.com/mlplabs/lynway-wms/internal/repository/dbo"
	"github.com/mlplabs/lynway-wms/pkg/dto"
)

type DbTx interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	PrepareContext(ctx context.Context, query string) (*sql.Stmt, error)
}

type PgRepository interface {
	WithinTx(ctx context.Context, fn func(txRepo PgRepository) error) error
	AcquireLock(ctx context.Context, lockKey string) error
	AcquireSharedLock(ctx context.Context, lockKey string) error

	// Topology
	ListWarehouses(ctx context.Context) ([]dbo.Warehouse, error)
	UpdateWarehouseName(ctx context.Context, id int, name string) (*model.Warehouse, error)
	ListZonesByWarehouse(ctx context.Context, warehouseID int) ([]dbo.Zone, error)
	ListCellsByZone(ctx context.Context, zoneID int) ([]dbo.Cell, error)

	// Catalog
	SearchManufacturers(ctx context.Context, query string, limit int) ([]model.SearchHit, error)
	ListManufacturers(ctx context.Context, f model.ListManufacturersFilter) ([]model.Manufacturer, bool, error)
	ManufacturersSuggest(ctx context.Context, query string, limit int) ([]model.Manufacturer, error)
	GetManufacturerById(ctx context.Context, baseID int) (*model.Manufacturer, error)
	FindManufacturerByName(ctx context.Context, name string) (*model.Manufacturer, error)
	CreateManufacturer(ctx context.Context, p *dbo.CreateManufacturerParams) (*model.Manufacturer, error)
	UpdateManufacturer(ctx context.Context, p *dbo.UpdateManufacturerParams) error
	DeleteManufacturer(ctx context.Context, id int) error

	SearchItems(ctx context.Context, query string, limit int) ([]model.SearchHit, error)
	SearchItemsByBarcode(ctx context.Context, query string, limit int) ([]model.SearchHit, error)
	SearchItemsByTag(ctx context.Context, query string, limit int) ([]model.SearchHit, error)
	ListItems(ctx context.Context, f model.ListItemsFilter) ([]model.Item, bool, error)
	ItemsSuggest(ctx context.Context, query string, limit int) ([]model.Item, error)
	GetItemById(ctx context.Context, baseID int) (*model.Item, error)
	FindExactItem(ctx context.Context, name string, mfgID *int, sku, barcode *string) (*model.Item, error)
	CreateItem(ctx context.Context, p *dbo.CreateItemParams) (int, error)
	UpdateItem(ctx context.Context, p dbo.UpdateItemParams) error
	DeleteItem(ctx context.Context, id int) ([]int, error)

	SearchTags(ctx context.Context, query string, limit int) ([]string, error)

	GetItemStockLocation(ctx context.Context, id int) ([]model.ItemStockLocation, error)

	GetActiveReservedQty(ctx context.Context, loc model.Location, itemID *int) (int, error)
	HasActiveReservationsForSubtree(ctx context.Context, loc model.Location, containerIDs []int) (bool, error)
	StorageSearch(ctx context.Context, query string, limit int) ([]model.SearchHit, error)
	GetZoneMeta(ctx context.Context, zoneID int) (model.ZoneMeta, error)
	GetCellMeta(ctx context.Context, cellID int) (model.CellMeta, error)
	GetContainerMeta(ctx context.Context, containerID int) (model.ContainerMeta, error)
	GetBalance(ctx context.Context, loc model.Location, itemID *int) (int, error)
	GetContainerCurrentLocation(ctx context.Context, containerID int) (*model.Location, error)
	GetRootSubtreeContainerIDs(ctx context.Context, rootID int) ([]int, error)
	GetNestedSubtreeContainerIDs(ctx context.Context, containerID int) ([]int, error)
	GetSubtreeBalances(ctx context.Context, loc model.Location, containerIDs []int) ([]model.ContainerStockItem, error)
	UpdateSubtreeHierarchy(ctx context.Context, targetID int, subtreeIDs []int, newParentID, newRootID, depthDelta int) error
	GetDispatchLocation(ctx context.Context, whsID int) (model.Location, error)
	InsertRows(ctx context.Context, rows []model.StorageRow) error
	GetInboxRecord(ctx context.Context, key string) (*model.InboxRecord, error)
	SaveInboxRecord(ctx context.Context, rec model.InboxRecord) error

	GetUserByLogin(ctx context.Context, login string) (*model.UserInfo, error)
	GetUserByExternalSub(ctx context.Context, externalSub string) (*model.UserInfo, error)

	GetUserByID(ctx context.Context, id int) (*dbo.User, error)
	GetUsers(ctx context.Context) ([]dbo.User, error)
	CreateUser(ctx context.Context, p *dbo.CreateUserParams) (int, error)
	UpdateUser(ctx context.Context, p *dbo.UpdateUserParams) error
	UpdateUserPassword(ctx context.Context, id int, passwordHash string, updatedBy *int) error
	GetUserSettings(ctx context.Context, userID int) (*dbo.UserSettings, error)
	UpsertUserSettings(ctx context.Context, userID int, thermalPrinterID, documentPrinterID *int) error

	FindItemsByExactCode(ctx context.Context, code string) ([]model.Item, error)
	GetContainerDetails(ctx context.Context, id int) (*model.ContainerDetails, error)
	GetCellDetails(ctx context.Context, id int) (*model.CellDetails, error)

	CreateContainer(ctx context.Context, p *dbo.CreateContainerParams) (*model.ContainerMeta, error)
	UpdateContainerName(ctx context.Context, id int, name string, updatedBy *int) error

	ListItemImages(ctx context.Context, itemID int) ([]model.ItemImage, error)
	GetItemImage(ctx context.Context, itemID, imageID int) (model.ItemImage, error)
	AddItemImage(ctx context.Context, itemID int, filePath, mimeType string, maxImages int) (model.ItemImage, error)
	DeleteItemImage(ctx context.Context, itemID, imageID int) (string, error)

	UpsertGeneratedCells(
		ctx context.Context,
		p model.GenerateCellsParams,
		coords []model.CellCoord,
		userID *int,
	) (model.GenerateCellsResult, error)
	FindCellIDsByAxes(ctx context.Context, zoneID int, axes model.CellAxes) ([]int, error)
	DeleteEmptyCells(ctx context.Context, cellIDs []int) (int, error)
	UpdateCell(ctx context.Context, id int, req dto.UpdateCellRequest, updatedBy *int) (*model.Cell, error)

	GetWarehouseTopologyTree(ctx context.Context, warehouseID, zoneID int) ([]model.ZoneTreeSummary, error)
	ListCellsFiltered(ctx context.Context, f model.ListCellsFilter) ([]model.Cell, error)

	ListBalances(ctx context.Context, f model.BalanceFilter) ([]model.BalanceRow, *string, error)
	ListHistory(ctx context.Context, f model.HistoryFilter) ([]model.HistoryRow, *string, error)
}

type pgRepository struct {
	conn DbTx
}

func NewWhsRepository(conn *sql.DB) *pgRepository {
	return &pgRepository{
		conn: conn,
	}
}

// WithTx возвращает новый экземпляр репозитория, работающий внутри переданной транзакции
func (r *pgRepository) WithTx(tx *sql.Tx) PgRepository {
	return &pgRepository{conn: tx}
}

// WithinTx — хелпер, чтобы выполнять методы репозитория в транзакции
func (r *pgRepository) WithinTx(ctx context.Context, fn func(txRepo PgRepository) error) error {
	// Если мы уже внутри транзакции — просто передаем текущий экземпляр
	if _, ok := r.conn.(*sql.Tx); ok {
		return fn(r)
	}

	conn, ok := r.conn.(*sql.DB)
	if !ok {
		return fmt.Errorf("expected *sql.DB, got %T", r.conn)
	}

	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	defer func() {
		_ = tx.Rollback()
	}()

	if err := fn(r.WithTx(tx)); err != nil {
		return err
	}

	return tx.Commit()
}

// AcquireLock накладывает эксклюзивную блокировку на строку
func (r *pgRepository) AcquireLock(ctx context.Context, lockKey string) error {
	_, err := r.conn.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 0))`, lockKey)
	if err != nil {
		return fmt.Errorf("acquire exclusive lock %s: %w", lockKey, err)
	}
	return nil
}

// AcquireSharedLock накладывает разделяемую блокировку на строку
func (r *pgRepository) AcquireSharedLock(ctx context.Context, lockKey string) error {
	_, err := r.conn.ExecContext(ctx, `SELECT pg_advisory_xact_lock_shared(hashtextextended($1, 0))`, lockKey)
	if err != nil {
		return fmt.Errorf("acquire shared lock %s: %w", lockKey, err)
	}
	return nil
}
