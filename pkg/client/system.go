package client

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/mlplabs/lynway-wms/pkg/dto"
)

// GetSystemConnectQR возвращает PNG QR-кода подключения
//
//	scale - масштаб (пикселей на модуль QR, 2..20, по умолчанию 8)
func (c *HttpClient) GetSystemConnectQR(ctx context.Context, size int) ([]byte, error) {
	req := c.client.R().SetContext(ctx)
	if size > 0 {
		req.SetQueryParam(dto.ScaleParam, strconv.Itoa(size))
	}

	resp, err := req.Get("/api/v1/system/connect-qr")
	if err != nil {
		return nil, fmt.Errorf("get system connect qr error: %w", err)
	}

	if resp.IsError() {
		return nil, fmt.Errorf("get system connect qr error: %w", errors.New(resp.Status()))
	}

	return resp.Body(), nil
}
