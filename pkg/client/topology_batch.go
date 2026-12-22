package client

import (
	"context"
	"fmt"

	"github.com/mlplabs/lynway-wms/pkg/dto"
)

func postJSON[Req any, Resp any](c *HttpClient, ctx context.Context, path string, reqBody Req) (*Resp, error) {
	var out struct {
		Data Resp `json:"data"`
	}

	resp, err := c.client.R().
		SetContext(ctx).
		SetBody(reqBody).
		SetResult(&out).
		Post(path)
	if err != nil {
		return nil, err
	}
	if resp.IsError() {
		return nil, fmt.Errorf("POST %s failed: status %d (%s)", path, resp.StatusCode(), resp.String())
	}

	return &out.Data, nil
}

// GenerateCells выполняет массовую генерацию или обновление ячеек по диапазону осей.
func (c *HttpClient) GenerateCells(ctx context.Context, req dto.GenerateCellsRequest) (*dto.GenerateCellsResponse, error) {
	return postJSON[dto.GenerateCellsRequest, dto.GenerateCellsResponse](c, ctx, "/api/v1/cells/generate", req)
}

// BatchPrintCellsByAxes ставит в очередь задание на печать этикеток ячеек по диапазону осей.
func (c *HttpClient) BatchPrintCellsByAxes(ctx context.Context, req dto.BatchPrintCellsByAxesRequest) (*dto.BatchPrintCellsResponse, error) {
	return postJSON[dto.BatchPrintCellsByAxesRequest, dto.BatchPrintCellsResponse](c, ctx, "/api/v1/cells/batch-print", req)
}

// BatchDeleteCellsByAxes удаляет пустые ячейки в указанном диапазоне осей.
func (c *HttpClient) BatchDeleteCellsByAxes(ctx context.Context, req dto.BatchDeleteCellsByAxesRequest) (*dto.BatchDeleteCellsResponse, error) {
	return postJSON[dto.BatchDeleteCellsByAxesRequest, dto.BatchDeleteCellsResponse](c, ctx, "/api/v1/cells/batch-delete-axes", req)
}

// BatchDeleteCells удаляет пустые ячейки по списку их идентификаторов.
func (c *HttpClient) BatchDeleteCells(ctx context.Context, cellIDs []int) (*dto.BatchDeleteCellsResponse, error) {
	req := dto.BatchDeleteCellsRequest{CellIDs: cellIDs}
	return postJSON[dto.BatchDeleteCellsRequest, dto.BatchDeleteCellsResponse](c, ctx, "/api/v1/cells/batch-delete", req)
}
