package wms

import (
	"context"
	"fmt"
	"strings"

	"github.com/mlplabs/lynway-wms/internal/model"
	"github.com/mlplabs/lynway-wms/internal/repository/dbo"
	"github.com/mlplabs/lynway-wms/pkg/dto"
)

func (s *Service) CreateContainer(ctx context.Context, req *dto.CreateContainerRequest) (*dto.CreateContainerResponse, error) {
	name := ""
	if req != nil {
		name = strings.TrimSpace(req.Name)
	}

	meta, err := s.whs.CreateContainer(ctx, &dbo.CreateContainerParams{
		Name:      name,
		Type:      0, // классификация тар отложена на будущие версии (v1.0 = 0)
		CreatedBy: model.UserIdPtrFromContext(ctx),
	})
	if err != nil {
		return nil, fmt.Errorf("create container: %w", err)
	}

	// Если имя не было задано (виртуальный контейнер без этикетки), формируем читаемое имя по ID
	if name == "" {
		name = fmt.Sprintf("Контейнер #%d", meta.ID)
		_ = s.whs.UpdateContainerName(ctx, meta.ID, name, model.UserIdPtrFromContext(ctx))
	}

	return &dto.CreateContainerResponse{
		ID:       meta.ID,
		Name:     name,
		Type:     0,
		ParentID: meta.ParentID,
		RootID:   meta.RootID,
		Depth:    meta.Depth,
		QRCode:   fmt.Sprintf("wms://cnt/%d", meta.ID),
	}, nil
}
