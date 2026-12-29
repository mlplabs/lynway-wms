package wms

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"strings"

	"github.com/mlplabs/lynway-wms/internal/model"
	"github.com/mlplabs/lynway-wms/internal/repository/dbo"
	"github.com/mlplabs/lynway-wms/pkg/dto"
)

const (
	defaultAgentType = "custom"
	maxAgentNameLen  = 100
	maxAgentTypeLen  = 32
)

func generateAgentToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func normalizeAgentFields(name, agentType string, description *string) (string, string, *string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", "", nil, fmt.Errorf("agent name is required")
	}
	if len([]rune(name)) > maxAgentNameLen {
		return "", "", nil, fmt.Errorf("agent name must be at most %d characters", maxAgentNameLen)
	}

	agentType = strings.TrimSpace(agentType)
	if agentType == "" {
		agentType = defaultAgentType
	}
	if len([]rune(agentType)) > maxAgentTypeLen {
		return "", "", nil, fmt.Errorf("agent type must be at most %d characters", maxAgentTypeLen)
	}

	var desc *string
	if description != nil {
		v := strings.TrimSpace(*description)
		if v != "" {
			desc = &v
		}
	}
	return name, agentType, desc, nil
}

func agentToDTO(a *model.Agent) dto.Agent {
	return dto.Agent{
		ID:          a.Id,
		Name:        a.Name,
		Type:        a.Type,
		Description: a.Description,
		IsActive:    a.IsActive,
		LastSeenAt:  a.LastSeenAt,
		CreatedAt:   a.CreatedAt,
		UpdatedAt:   a.UpdatedAt,
	}
}

// VerifyAgentToken проверяет токен активного агента и фиксирует последнюю активность.
func (s *Service) VerifyAgentToken(ctx context.Context, token string) (*model.Agent, error) {
	agent, err := s.print.GetAgent(ctx, token)
	if err != nil {
		return nil, err
	}
	if err := s.print.TouchAgentLastSeen(ctx, agent.Id); err != nil {
		return nil, err
	}
	return agent, nil
}

func (s *Service) ListAgents(ctx context.Context) ([]dto.Agent, error) {
	agents, err := s.print.ListAgents(ctx)
	if err != nil {
		return nil, fmt.Errorf("list agents: %w", err)
	}

	res := make([]dto.Agent, 0, len(agents))
	for i := range agents {
		res = append(res, agentToDTO(&agents[i]))
	}
	return res, nil
}

func (s *Service) CreateAgent(ctx context.Context, req *dto.CreateAgentRequest) (*dto.AgentWithToken, error) {
	name, agentType, desc, err := normalizeAgentFields(req.Name, req.Type, req.Description)
	if err != nil {
		return nil, err
	}

	token, err := generateAgentToken()
	if err != nil {
		return nil, fmt.Errorf("generate agent token: %w", err)
	}

	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	agent, err := s.print.CreateAgent(ctx, &dbo.CreateAgentParams{
		Name:        name,
		Type:        agentType,
		Description: desc,
		Token:       token,
		IsActive:    isActive,
		CreatedBy:   model.UserIdPtrFromContext(ctx),
	})
	if err != nil {
		return nil, fmt.Errorf("create agent: %w", err)
	}

	return &dto.AgentWithToken{
		Agent: agentToDTO(agent),
		Token: token,
	}, nil
}

func (s *Service) UpdateAgent(ctx context.Context, id int, req *dto.UpdateAgentRequest) (*dto.Agent, error) {
	name, agentType, desc, err := normalizeAgentFields(req.Name, req.Type, req.Description)
	if err != nil {
		return nil, err
	}

	if err := s.print.UpdateAgent(ctx, &dbo.UpdateAgentParams{
		ID:          id,
		Name:        name,
		Type:        agentType,
		Description: desc,
		IsActive:    req.IsActive,
		UpdatedBy:   model.UserIdPtrFromContext(ctx),
	}); err != nil {
		return nil, fmt.Errorf("update agent: %w", err)
	}

	agent, err := s.print.GetAgentByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get agent: %w", err)
	}
	res := agentToDTO(agent)
	return &res, nil
}

func (s *Service) RotateAgentToken(ctx context.Context, id int) (*dto.AgentTokenResponse, error) {
	token, err := generateAgentToken()
	if err != nil {
		return nil, fmt.Errorf("generate agent token: %w", err)
	}
	if err := s.print.UpdateAgentToken(ctx, id, token, model.UserIdPtrFromContext(ctx)); err != nil {
		return nil, fmt.Errorf("update agent token: %w", err)
	}
	return &dto.AgentTokenResponse{Token: token}, nil
}
