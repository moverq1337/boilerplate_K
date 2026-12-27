package handler

import (
	"github.com/crm-boilerplate/backend/internal/delivery/http/middleware"
	"github.com/crm-boilerplate/backend/internal/delivery/http/response"
	"github.com/crm-boilerplate/backend/internal/domain"
	"github.com/crm-boilerplate/backend/internal/usecase"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ActivityHandler struct {
	uc *usecase.ActivityUseCase
}

func NewActivityHandler(uc *usecase.ActivityUseCase) *ActivityHandler {
	return &ActivityHandler{uc: uc}
}

type createActivityRequest struct {
	Type       domain.ActivityType `json:"type" binding:"required"`
	EntityType domain.EntityType   `json:"entity_type" binding:"required"`
	EntityID   uuid.UUID           `json:"entity_id" binding:"required"`
	Title      string              `json:"title"`
	Body       string              `json:"body"`
}

func (h *ActivityHandler) List(c *gin.Context) {
	entityID, err := parseOptionalUUIDQuery(c, "entity_id")
	if err != nil {
		response.BadRequest(c, "invalid entity_id")
		return
	}

	var entityType *domain.EntityType
	if et := c.Query("entity_type"); et != "" {
		parsed := domain.EntityType(et)
		entityType = &parsed
	}
	var actType *domain.ActivityType
	if t := c.Query("type"); t != "" {
		parsed := domain.ActivityType(t)
		actType = &parsed
	}

	res, err := h.uc.List(c.Request.Context(), domain.ActivityFilter{
		Pagination: parsePagination(c),
		EntityType: entityType,
		EntityID:   entityID,
		Type:       actType,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, res)
}

func (h *ActivityHandler) Create(c *gin.Context) {
	var req createActivityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	actorID := middleware.GetUserID(c)
	activity, err := h.uc.Create(c.Request.Context(), actorID, usecase.ActivityInput{
		Type:       req.Type,
		EntityType: req.EntityType,
		EntityID:   req.EntityID,
		Title:      req.Title,
		Body:       req.Body,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, activity)
}
