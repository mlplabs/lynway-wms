package client

import (
	"context"
	"fmt"
	"strconv"

	"github.com/mlplabs/lynway-wms/pkg/dto"
)

func (c *HttpClient) search(ctx context.Context, path, query string, limit int) ([]dto.SearchHit, error) {
	req := c.client.R().
		SetContext(ctx).
		SetQueryParam("q", query)

	if limit > 0 {
		req.SetQueryParam("l", strconv.Itoa(limit))
	}

	var out struct {
		Data []dto.SearchHit `json:"data"`
	}
	req.SetResult(&out)

	resp, err := req.Get(path)
	if err != nil {
		return nil, err
	}
	if resp.IsError() {
		return nil, fmt.Errorf("search %s failed: status %d", path, resp.StatusCode())
	}

	return out.Data, nil
}

// SearchItems выполняет глобальный поиск номенклатуры по названию, артикулу и описанию.
func (c *HttpClient) SearchItems(ctx context.Context, query string, limit int) ([]dto.SearchHit, error) {
	return c.search(ctx, "/api/v1/items/search", query, limit)
}

// SearchItemsByBarcode выполняет поиск номенклатуры по штрихкоду и точному артикулу.
func (c *HttpClient) SearchItemsByBarcode(ctx context.Context, query string, limit int) ([]dto.SearchHit, error) {
	return c.search(ctx, "/api/v1/items/barcodes/search", query, limit)
}

// SearchItemsByTag выполняет поиск по тегам номенклатуры.
func (c *HttpClient) SearchItemsByTag(ctx context.Context, query string, limit int) ([]dto.SearchHit, error) {
	return c.search(ctx, "/api/v1/items/tags/search", query, limit)
}

// SearchManufacturers выполняет поиск производителей по наименованию.
func (c *HttpClient) SearchManufacturers(ctx context.Context, query string, limit int) ([]dto.SearchHit, error) {
	return c.search(ctx, "/api/v1/manufacturers/search", query, limit)
}

// StorageSearch выполняет поиск по ячейкам и контейнерам склада.
func (c *HttpClient) StorageSearch(ctx context.Context, query string, limit int) ([]dto.SearchHit, error) {
	return c.search(ctx, "/api/v1/storage/search", query, limit)
}
