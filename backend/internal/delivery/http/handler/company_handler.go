package handler

import (
	"github.com/crm-boilerplate/backend/internal/delivery/http/middleware"
	"github.com/crm-boilerplate/backend/internal/delivery/http/response"
	"github.com/crm-boilerplate/backend/internal/domain"
	"github.com/crm-boilerplate/backend/internal/usecase"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type CompanyHandler struct {
	uc *usecase.CompanyUseCase
}

func NewCompanyHandler(uc *usecase.CompanyUseCase) *CompanyHandler {
	return &CompanyHandler{uc: uc}
}

type companyRequest struct {
	Name     string     `json:"name" binding:"required"`
	Industry string     `json:"industry"`
	Website  string     `json:"website"`
	Phone    string     `json:"phone"`
	Address  string     `json:"address"`
	Notes    string     `json:"notes"`
	OwnerID  *uuid.UUID `json:"owner_id"`
}

func (h *CompanyHandler) List(c *gin.Context) {
	ownerID, err := parseOptionalUUIDQuery(c, "owner_id")
	if err != nil {
		response.BadRequest(c, "invalid owner_id")
		return
	}
	res, err := h.uc.List(c.Request.Context(), domain.CompanyFilter{
		Pagination: parsePagination(c),
		Industry:   c.Query("industry"),
		OwnerID:    ownerID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, res)
}

func (h *CompanyHandler) GetByID(c *gin.Context) {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid company id")
		return
	}
	company, err := h.uc.GetByID(c.Request.Context(), id)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, company)
}

func (h *CompanyHandler) Create(c *gin.Context) {
	var req companyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	actorID := middleware.GetUserID(c)
	company, err := h.uc.Create(c.Request.Context(), actorID, usecase.CompanyInput{
		Name:     req.Name,
		Industry: req.Industry,
		Website:  req.Website,
		Phone:    req.Phone,
		Address:  req.Address,
		Notes:    req.Notes,
		OwnerID:  req.OwnerID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, company)
}

func (h *CompanyHandler) Update(c *gin.Context) {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid company id")
		return
	}
	var req companyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	company, err := h.uc.Update(c.Request.Context(), id, usecase.CompanyInput{
		Name:     req.Name,
		Industry: req.Industry,
		Website:  req.Website,
		Phone:    req.Phone,
		Address:  req.Address,
		Notes:    req.Notes,
		OwnerID:  req.OwnerID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, company)
}

func (h *CompanyHandler) Delete(c *gin.Context) {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid company id")
		return
	}
	if err := h.uc.Delete(c.Request.Context(), id); err != nil {
		response.Error(c, err)
		return
	}
	response.NoContent(c)
}
