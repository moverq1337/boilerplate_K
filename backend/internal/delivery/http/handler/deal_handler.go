package handler

import (
	"time"

	"github.com/crm-boilerplate/backend/internal/delivery/http/middleware"
	"github.com/crm-boilerplate/backend/internal/delivery/http/response"
	"github.com/crm-boilerplate/backend/internal/domain"
	"github.com/crm-boilerplate/backend/internal/usecase"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type DealHandler struct {
	uc *usecase.DealUseCase
}

func NewDealHandler(uc *usecase.DealUseCase) *DealHandler {
	return &DealHandler{uc: uc}
}

type dealRequest struct {
	Title             string     `json:"title" binding:"required"`
	Amount            float64    `json:"amount"`
	Currency          string     `json:"currency"`
	StageID           *uuid.UUID `json:"stage_id"`
	Probability       *int       `json:"probability"`
	ExpectedCloseDate *time.Time `json:"expected_close_date"`
	CompanyID         *uuid.UUID `json:"company_id"`
	ContactID         *uuid.UUID `json:"contact_id"`
	OwnerID           *uuid.UUID `json:"owner_id"`
	Description       string     `json:"description"`
}

type moveStageRequest struct {
	StageID  uuid.UUID `json:"stage_id" binding:"required"`
	Position int       `json:"position"`
}

func (h *DealHandler) ListStages(c *gin.Context) {
	stages, err := h.uc.ListStages(c.Request.Context())
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, stages)
}

func (h *DealHandler) List(c *gin.Context) {
	stageID, err := parseOptionalUUIDQuery(c, "stage_id")
	if err != nil {
		response.BadRequest(c, "invalid stage_id")
		return
	}
	ownerID, err := parseOptionalUUIDQuery(c, "owner_id")
	if err != nil {
		response.BadRequest(c, "invalid owner_id")
		return
	}
	companyID, err := parseOptionalUUIDQuery(c, "company_id")
	if err != nil {
		response.BadRequest(c, "invalid company_id")
		return
	}

	var status *domain.DealStatus
	if s := c.Query("status"); s != "" {
		ds := domain.DealStatus(s)
		status = &ds
	}

	res, err := h.uc.List(c.Request.Context(), domain.DealFilter{
		Pagination: parsePagination(c),
		StageID:    stageID,
		Status:     status,
		OwnerID:    ownerID,
		CompanyID:  companyID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, res)
}

func (h *DealHandler) GetByID(c *gin.Context) {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid deal id")
		return
	}
	deal, err := h.uc.GetByID(c.Request.Context(), id)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, deal)
}

func (h *DealHandler) Create(c *gin.Context) {
	var req dealRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	actorID := middleware.GetUserID(c)
	deal, err := h.uc.Create(c.Request.Context(), actorID, usecase.DealInput{
		Title:             req.Title,
		Amount:            req.Amount,
		Currency:          req.Currency,
		StageID:           req.StageID,
		Probability:       req.Probability,
		ExpectedCloseDate: req.ExpectedCloseDate,
		CompanyID:         req.CompanyID,
		ContactID:         req.ContactID,
		OwnerID:           req.OwnerID,
		Description:       req.Description,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, deal)
}

func (h *DealHandler) Update(c *gin.Context) {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid deal id")
		return
	}
	var req dealRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	actorID := middleware.GetUserID(c)
	deal, err := h.uc.Update(c.Request.Context(), actorID, id, usecase.DealInput{
		Title:             req.Title,
		Amount:            req.Amount,
		Currency:          req.Currency,
		StageID:           req.StageID,
		Probability:       req.Probability,
		ExpectedCloseDate: req.ExpectedCloseDate,
		CompanyID:         req.CompanyID,
		ContactID:         req.ContactID,
		OwnerID:           req.OwnerID,
		Description:       req.Description,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, deal)
}

func (h *DealHandler) MoveStage(c *gin.Context) {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid deal id")
		return
	}
	var req moveStageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	actorID := middleware.GetUserID(c)
	deal, err := h.uc.MoveStage(c.Request.Context(), actorID, id, req.StageID, req.Position)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, deal)
}

func (h *DealHandler) Delete(c *gin.Context) {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid deal id")
		return
	}
	actorID := middleware.GetUserID(c)
	if err := h.uc.Delete(c.Request.Context(), actorID, id); err != nil {
		response.Error(c, err)
		return
	}
	response.NoContent(c)
}
