package handler

import (
	"github.com/crm-boilerplate/backend/internal/delivery/http/middleware"
	"github.com/crm-boilerplate/backend/internal/delivery/http/response"
	"github.com/crm-boilerplate/backend/internal/domain"
	"github.com/crm-boilerplate/backend/internal/usecase"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ContactHandler struct {
	uc *usecase.ContactUseCase
}

func NewContactHandler(uc *usecase.ContactUseCase) *ContactHandler {
	return &ContactHandler{uc: uc}
}

type contactRequest struct {
	FirstName string     `json:"first_name" binding:"required"`
	LastName  string     `json:"last_name"`
	Email     string     `json:"email"`
	Phone     string     `json:"phone"`
	Position  string     `json:"position"`
	CompanyID *uuid.UUID `json:"company_id"`
	OwnerID   *uuid.UUID `json:"owner_id"`
	Notes     string     `json:"notes"`
}

func (h *ContactHandler) List(c *gin.Context) {
	companyID, err := parseOptionalUUIDQuery(c, "company_id")
	if err != nil {
		response.BadRequest(c, "invalid company_id")
		return
	}
	ownerID, err := parseOptionalUUIDQuery(c, "owner_id")
	if err != nil {
		response.BadRequest(c, "invalid owner_id")
		return
	}

	res, err := h.uc.List(c.Request.Context(), domain.ContactFilter{
		Pagination: parsePagination(c),
		CompanyID:  companyID,
		OwnerID:    ownerID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, res)
}

func (h *ContactHandler) GetByID(c *gin.Context) {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid contact id")
		return
	}
	contact, err := h.uc.GetByID(c.Request.Context(), id)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, contact)
}

func (h *ContactHandler) Create(c *gin.Context) {
	var req contactRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	actorID := middleware.GetUserID(c)
	contact, err := h.uc.Create(c.Request.Context(), actorID, usecase.ContactInput{
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Email:     req.Email,
		Phone:     req.Phone,
		Position:  req.Position,
		CompanyID: req.CompanyID,
		OwnerID:   req.OwnerID,
		Notes:     req.Notes,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, contact)
}

func (h *ContactHandler) Update(c *gin.Context) {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid contact id")
		return
	}
	var req contactRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	contact, err := h.uc.Update(c.Request.Context(), id, usecase.ContactInput{
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Email:     req.Email,
		Phone:     req.Phone,
		Position:  req.Position,
		CompanyID: req.CompanyID,
		OwnerID:   req.OwnerID,
		Notes:     req.Notes,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, contact)
}

func (h *ContactHandler) Delete(c *gin.Context) {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid contact id")
		return
	}
	if err := h.uc.Delete(c.Request.Context(), id); err != nil {
		response.Error(c, err)
		return
	}
	response.NoContent(c)
}
