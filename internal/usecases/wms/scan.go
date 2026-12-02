package wms

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	pkgErr "github.com/mlplabs/common-go-pkg/pkg/http/errors/custom"
	"github.com/mlplabs/lynway-wms/internal/model"
	"github.com/mlplabs/lynway-wms/internal/repository"
)

func (s *Service) GetItemDetails(ctx context.Context, id int) (*model.ItemDetails, error) {
	item, err := s.whs.GetItemById(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, pkgErr.NewNotFound("", fmt.Errorf("item %d not found", id))
		}
		return nil, err
	}

	locations, err := s.whs.GetItemStockLocation(ctx, id)
	if err != nil {
		return nil, err
	}

	total := 0
	for _, loc := range locations {
		total += loc.Quantity
	}

	imgs, err := s.whs.ListItemImages(ctx, id)
	if err != nil {
		return nil, err
	}

	itemDetails := &model.ItemDetails{
		Item:           *item,
		TotalAvailable: total,
		Locations:      locations,
		Images:         make([]model.ItemImageDTO, 0, len(imgs)),
	}
	for i := range imgs {
		itemDetails.Images = append(itemDetails.Images,
			model.ItemImageDTO{
				ID:        imgs[i].ID,
				URL:       fmt.Sprintf("/api/v1/items/%d/images/%d/file", item.ID, imgs[i].ID),
				SortOrder: imgs[i].SortOrder,
			},
		)
	}
	return itemDetails, nil
}

func (s *Service) GetContainerDetails(ctx context.Context, id int) (*model.ContainerDetails, error) {
	res, err := s.whs.GetContainerDetails(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, pkgErr.NewNotFound("", fmt.Errorf("container %d not found", id))
		}
		return nil, err
	}
	return res, nil
}

func (s *Service) GetCellDetails(ctx context.Context, id int) (*model.CellDetails, error) {
	res, err := s.whs.GetCellDetails(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, pkgErr.NewNotFound("", fmt.Errorf("cell %d not found", id))
		}
		return nil, err
	}
	return res, nil
}

func (s *Service) Scan(ctx context.Context, rawCode string) (*model.ScanResult, error) {
	code := strings.TrimSpace(rawCode)
	if code == "" {
		return nil, pkgErr.NewBadRequest(fmt.Errorf("scan code is required"))
	}

	// 1. Внутренние QR-коды системы: wms://itm/{id}, wms://cel/{id}, wms://cnt/{id}
	lower := strings.ToLower(code)
	if strings.HasPrefix(lower, "wms://") {
		payload := strings.TrimPrefix(lower, "wms://")

		parts := strings.Split(payload, "/")
		if len(parts) != 2 {
			return nil, pkgErr.NewBadRequest(fmt.Errorf("invalid wms qr format: %s", code))
		}

		id, err := strconv.Atoi(parts[1])
		if err != nil || id <= 0 {
			return nil, pkgErr.NewBadRequest(fmt.Errorf("invalid entity id in qr: %s", code))
		}

		switch parts[0] {
		case "itm":
			details, err := s.GetItemDetails(ctx, id)
			if err != nil {
				return nil, err
			}
			return &model.ScanResult{
				Type: model.ScanEntityItem,
				Item: details,
			}, nil

		case "cnt":
			details, err := s.GetContainerDetails(ctx, id)
			if err != nil {
				return nil, err
			}
			return &model.ScanResult{
				Type:      model.ScanEntityContainer,
				Container: details,
			}, nil

		case "cel":
			details, err := s.GetCellDetails(ctx, id)
			if err != nil {
				return nil, err
			}
			return &model.ScanResult{
				Type: model.ScanEntityCell,
				Cell: details,
			}, nil

		default:
			return nil, pkgErr.NewBadRequest(fmt.Errorf("unknown wms qr entity type: %s", parts[0]))
		}
	}

	// 2. Обычный ШК или SKU товара
	items, err := s.whs.FindItemsByExactCode(ctx, code)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, pkgErr.NewNotFound("", fmt.Errorf("entity not found for code: %s", code))
		}
		return nil, err
	}

	detailsList := make([]model.ItemDetails, 0, len(items))
	for _, it := range items {
		locs, err := s.whs.GetItemStockLocation(ctx, it.ID)
		if err != nil {
			return nil, err
		}

		total := 0
		for _, l := range locs {
			total += l.Quantity
		}

		detailsList = append(detailsList, model.ItemDetails{
			Item:           it,
			TotalAvailable: total,
			Locations:      locs,
		})
	}

	res := &model.ScanResult{
		Type:  model.ScanEntityItem,
		Items: detailsList,
	}
	if len(detailsList) == 1 {
		res.Item = &detailsList[0]
	}

	return res, nil
}
