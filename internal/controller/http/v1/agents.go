package v1

import (
	"net/http"
)

// listAgents
// @Tags Agents
// @Summary список агентов
// @Router /api/v1/agents [get]
// @Success 200 {object} wrapper.Data{data=[]dto.Agent} "список агентов"
func (h *ServiceHandler) listAgents(w http.ResponseWriter, r *http.Request) (any, error) {
	return h.service.ListAgents(r.Context())
}

// createAgent
// @Tags Agents
// @Summary создание агента и генерация токена
// @Router /api/v1/agents [post]
// @Param request body dto.CreateAgentRequest true "данные агента"
// @Success 200 {object} wrapper.Data{data=dto.AgentWithToken} "агент и токен (показывается один раз)"
func (h *ServiceHandler) createAgent(w http.ResponseWriter, r *http.Request) (any, error) {
	req, err := getCreateAgentRequest(r)
	if err != nil {
		return nil, err
	}
	return h.service.CreateAgent(r.Context(), req)
}

// updateAgent
// @Tags Agents
// @Summary обновление агента
// @Router /api/v1/agents/{id} [patch]
// @Param id path int true "идентификатор агента"
// @Param request body dto.UpdateAgentRequest true "данные агента"
// @Success 200 {object} wrapper.Data{data=dto.Agent} "обновлённые данные агента"
func (h *ServiceHandler) updateAgent(w http.ResponseWriter, r *http.Request) (any, error) {
	id, err := getIdParam(r)
	if err != nil {
		return nil, err
	}
	req, err := getUpdateAgentRequest(r)
	if err != nil {
		return nil, err
	}
	return h.service.UpdateAgent(r.Context(), id, req)
}

// rotateAgentToken
// @Tags Agents
// @Summary генерация нового токена агента
// @Router /api/v1/agents/{id}/token [post]
// @Param id path int true "идентификатор агента"
// @Success 200 {object} wrapper.Data{data=dto.AgentTokenResponse} "новый токен (показывается один раз)"
func (h *ServiceHandler) rotateAgentToken(w http.ResponseWriter, r *http.Request) (any, error) {
	id, err := getIdParam(r)
	if err != nil {
		return nil, err
	}
	return h.service.RotateAgentToken(r.Context(), id)
}
