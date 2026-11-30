package client

import (
	"context"
	"errors"
	"fmt"
	"strconv"
)

// GetSystemConnectQR возвращает PNG-байты QR-кода подключения
func (c *HttpClient) GetSystemConnectQR(ctx context.Context, size int) ([]byte, error) {
	req := c.client.R().SetContext(ctx)
	if size > 0 {
		req.SetQueryParam("size", strconv.Itoa(size))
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
