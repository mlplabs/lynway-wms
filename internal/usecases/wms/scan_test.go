package wms_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/mlplabs/lynway-wms/internal/model"
	"github.com/mlplabs/lynway-wms/internal/repository"
	"github.com/mlplabs/lynway-wms/internal/usecases/wms"
)

func TestScanAndNavigation_HierarchyAndCodes(t *testing.T) {
	db := setupTestDB(t)
	repo := repository.NewWhsRepository(db)
	svc := wms.NewService(nil, nil, repo, nil, nil, nil)
	ctx := context.Background()

	t.Run("ScanCell_And_DrillDownContainersWithoutScanner", func(t *testing.T) {
		t.Parallel()
		env := createIsolatedWarehouse(t, db, "scan_cell")

		looseItem := createItem(t, db, "Штучный товар в ячейке")
		boxedItem := createItem(t, db, "Товар во вложенной коробке")

		cellID := createCell(t, db, env.whsID, env.storageZone, "S-01", false, false)
		palletID := createContainer(t, db, "Паллета-Скан")
		boxID := createContainer(t, db, "Коробка-Вложенная")

		cellLoc := model.Location{WhsID: env.whsID, ZoneID: env.storageZone, CellID: &cellID}

		// 1. Кладем штучный товар прямо в ячейку (15 шт)
		if _, err := svc.ReceiveItem(ctx, cellLoc, looseItem, 15); err != nil {
			t.Fatalf("receive loose item failed: %v", err)
		}

		// 2. Ставим паллету и коробку в ячейку, кладем товар в коробку (40 шт) и вкладываем коробку в паллету
		if _, err := svc.PlaceContainer(ctx, cellLoc, palletID); err != nil {
			t.Fatalf("place pallet failed: %v", err)
		}
		if _, err := svc.PlaceContainer(ctx, cellLoc, boxID); err != nil {
			t.Fatalf("place box failed: %v", err)
		}
		boxLoc := model.Location{WhsID: env.whsID, ZoneID: env.storageZone, CellID: &cellID, ContainerID: &boxID}
		if _, err := svc.ReceiveItem(ctx, boxLoc, boxedItem, 40); err != nil {
			t.Fatalf("receive boxed item failed: %v", err)
		}
		if _, err := svc.NestContainer(ctx, boxID, palletID); err != nil {
			t.Fatalf("nest box into pallet failed: %v", err)
		}

		// 3. Сканируем QR ячейки (поддерживаем и верхний/нижний регистр, и пробелы)
		scanRes, err := svc.Scan(ctx, fmt.Sprintf("  WMS://cel/%d  ", cellID))
		if err != nil {
			t.Fatalf("scan cell failed: %v", err)
		}
		if scanRes.Type != model.ScanEntityCell || scanRes.Cell == nil {
			t.Fatalf("expected CELL scan result, got type=%s, cell=%v", scanRes.Type, scanRes.Cell)
		}

		// Проверяем 1-й уровень ячейки: виден только штучный товар и только корневая паллета (коробка скрыта внутри паллеты)
		if len(scanRes.Cell.Items) != 1 || scanRes.Cell.Items[0].ItemID != looseItem || scanRes.Cell.Items[0].Quantity != 15 {
			t.Fatalf("unexpected cell direct items: %+v", scanRes.Cell.Items)
		}
		if len(scanRes.Cell.Containers) != 1 || scanRes.Cell.Containers[0].ID != palletID {
			t.Fatalf("expected only root pallet in cell, got: %+v", scanRes.Cell.Containers)
		}
		if scanRes.Cell.Containers[0].ItemsCount != 0 || scanRes.Cell.Containers[0].ChildContainersCount != 1 {
			t.Fatalf("expected pallet counts (items=0, children=1), got items=%d, children=%d",
				scanRes.Cell.Containers[0].ItemsCount, scanRes.Cell.Containers[0].ChildContainersCount)
		}

		// 4. Проваливаемся в паллету БЕЗ сканера (по ID из карточки ячейки)
		palletDetails, err := svc.GetContainerDetails(ctx, scanRes.Cell.Containers[0].ID)
		if err != nil {
			t.Fatalf("get pallet details failed: %v", err)
		}
		if palletDetails.Location == nil || palletDetails.Location.CellID == nil || *palletDetails.Location.CellID != cellID {
			t.Fatalf("expected pallet location cell %d, got %+v", cellID, palletDetails.Location)
		}
		if len(palletDetails.Items) != 0 {
			t.Fatalf("expected no direct items on pallet, got %+v", palletDetails.Items)
		}
		if len(palletDetails.Containers) != 1 || palletDetails.Containers[0].ID != boxID {
			t.Fatalf("expected nested box %d inside pallet, got %+v", boxID, palletDetails.Containers)
		}
		if palletDetails.Containers[0].ItemsCount != 1 || palletDetails.Containers[0].ChildContainersCount != 0 {
			t.Fatalf("expected box counts (items=1, children=0), got items=%d, children=%d",
				palletDetails.Containers[0].ItemsCount, palletDetails.Containers[0].ChildContainersCount)
		}

		// 5. Проваливаемся во вложенную коробку БЕЗ сканера
		boxDetails, err := svc.GetContainerDetails(ctx, palletDetails.Containers[0].ID)
		if err != nil {
			t.Fatalf("get box details failed: %v", err)
		}
		if boxDetails.ParentID != palletID || boxDetails.Location == nil || boxDetails.Location.ParentName == nil || *boxDetails.Location.ParentName != "Паллета-Скан" {
			t.Fatalf("expected box parent 'Паллета-Скан' (id=%d), got parentID=%d, loc=%+v", palletID, boxDetails.ParentID, boxDetails.Location)
		}
		if len(boxDetails.Items) != 1 || boxDetails.Items[0].ItemID != boxedItem || boxDetails.Items[0].Quantity != 40 {
			t.Fatalf("expected boxed item qty 40, got %+v", boxDetails.Items)
		}
	})

	t.Run("ScanContainerQR_And_ItemQR_WithMultiLocationStock", func(t *testing.T) {
		t.Parallel()
		env := createIsolatedWarehouse(t, db, "scan_cnt_itm")

		itemID := createItem(t, db, "Мультилокационный товар")
		cellA := createCell(t, db, env.whsID, env.storageZone, "M-01", false, false)
		cellB := createCell(t, db, env.whsID, env.storageZone, "M-02", false, false)
		cntID := createContainer(t, db, "Контейнер-QR")

		locA := model.Location{WhsID: env.whsID, ZoneID: env.storageZone, CellID: &cellA}
		locB := model.Location{WhsID: env.whsID, ZoneID: env.storageZone, CellID: &cellB}

		// Размещаем товар в двух местах: 12 шт в ячейке A и 8 шт в контейнере в ячейке B
		if _, err := svc.ReceiveItem(ctx, locA, itemID, 12); err != nil {
			t.Fatalf("receive to cellA failed: %v", err)
		}
		if _, err := svc.PlaceContainer(ctx, locB, cntID); err != nil {
			t.Fatalf("place container failed: %v", err)
		}
		cntLocB := model.Location{WhsID: env.whsID, ZoneID: env.storageZone, CellID: &cellB, ContainerID: &cntID}
		if _, err := svc.ReceiveItem(ctx, cntLocB, itemID, 8); err != nil {
			t.Fatalf("receive to container failed: %v", err)
		}

		// Сканируем QR контейнера
		cntScan, err := svc.Scan(ctx, fmt.Sprintf("wms://cnt/%d", cntID))
		if err != nil {
			t.Fatalf("scan container qr failed: %v", err)
		}
		if cntScan.Type != model.ScanEntityContainer || cntScan.Container == nil || cntScan.Container.ID != cntID {
			t.Fatalf("unexpected container scan result: %+v", cntScan)
		}
		if len(cntScan.Container.Items) != 1 || cntScan.Container.Items[0].Quantity != 8 {
			t.Fatalf("expected 8 items in scanned container, got %+v", cntScan.Container.Items)
		}

		// Сканируем QR товара -> проверяем суммарный остаток (20) и 2 локации
		itmScan, err := svc.Scan(ctx, fmt.Sprintf("wms://itm/%d", itemID))
		if err != nil {
			t.Fatalf("scan item qr failed: %v", err)
		}
		if itmScan.Type != model.ScanEntityItem || itmScan.Item == nil {
			t.Fatalf("unexpected item scan result: %+v", itmScan)
		}
		if itmScan.Item.TotalAvailable != 20 {
			t.Fatalf("expected TotalAvailable=20, got %d", itmScan.Item.TotalAvailable)
		}
		if len(itmScan.Item.Locations) != 2 {
			t.Fatalf("expected 2 stock locations, got %d: %+v", len(itmScan.Item.Locations), itmScan.Item.Locations)
		}
	})

	t.Run("ScanBarcode_And_DuplicateSKU", func(t *testing.T) {
		t.Parallel()
		suffix := time.Now().UnixNano()
		barcode := fmt.Sprintf("460700%d", suffix)
		sharedSKU := fmt.Sprintf("ART-%d", suffix)

		var id1, id2 int
		err := db.QueryRow(
			`INSERT INTO items (name, sku, barcode) VALUES ($1, $2, $3) RETURNING id`,
			"Товар со штрихкодом", sharedSKU, barcode,
		).Scan(&id1)
		if err != nil {
			t.Fatalf("insert item 1 failed: %v", err)
		}

		err = db.QueryRow(
			`INSERT INTO items (name, sku) VALUES ($1, $2) RETURNING id`,
			"Дубль по артикулу SKU", sharedSKU,
		).Scan(&id2)
		if err != nil {
			t.Fatalf("insert item 2 failed: %v", err)
		}

		// 1. Поиск по уникальному barcode -> ровно 1 товар в Item и Items
		bcRes, err := svc.Scan(ctx, barcode)
		if err != nil {
			t.Fatalf("scan barcode failed: %v", err)
		}
		if bcRes.Type != model.ScanEntityItem || bcRes.Item == nil || bcRes.Item.ID != id1 || len(bcRes.Items) != 1 {
			t.Fatalf("expected single item %d by barcode, got item=%+v, items=%+v", id1, bcRes.Item, bcRes.Items)
		}

		// 2. Поиск по общему SKU -> список из 2 товаров в Items, Item == nil
		skuRes, err := svc.Scan(ctx, sharedSKU)
		if err != nil {
			t.Fatalf("scan shared sku failed: %v", err)
		}
		if skuRes.Type != model.ScanEntityItem || skuRes.Item != nil || len(skuRes.Items) != 2 {
			t.Fatalf("expected 2 items for duplicate SKU (and Item=nil), got item=%+v, len(items)=%d", skuRes.Item, len(skuRes.Items))
		}
	})

	t.Run("ScanValidationAndNotFound", func(t *testing.T) {
		t.Parallel()

		invalidInputs := []string{
			"",
			"   ",
			"wms://",
			"wms://itm/abc",
			"wms://itm/-5",
			"wms://unknown/1",
			"wms://itm/1/extra",
		}
		for _, code := range invalidInputs {
			if _, err := svc.Scan(ctx, code); err == nil {
				t.Errorf("expected error for invalid code %q, got nil", code)
			}
		}

		// Несуществующие сущности
		if _, err := svc.Scan(ctx, "wms://itm/99999999"); err == nil {
			t.Errorf("expected not found error for missing item")
		}
		if _, err := svc.Scan(ctx, "wms://cnt/99999999"); err == nil {
			t.Errorf("expected not found error for missing container")
		}
		if _, err := svc.Scan(ctx, "wms://cel/99999999"); err == nil {
			t.Errorf("expected not found error for missing cell")
		}
		if _, err := svc.Scan(ctx, "NON-EXISTENT-BARCODE-999999"); err == nil {
			t.Errorf("expected not found error for unknown barcode")
		}
	})
}
