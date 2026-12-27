package handler

import (
	"crypto/subtle"

	"github.com/crm-boilerplate/backend/internal/delivery/http/middleware"
	"github.com/crm-boilerplate/backend/internal/delivery/http/response"
	"github.com/crm-boilerplate/backend/internal/domain"
	"github.com/crm-boilerplate/backend/internal/usecase"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type PaymentHandler struct {
	uc            *usecase.PaymentUseCase
	webhookSecret string
}

func NewPaymentHandler(uc *usecase.PaymentUseCase, webhookSecret string) *PaymentHandler {
	return &PaymentHandler{
		uc:            uc,
		webhookSecret: webhookSecret,
	}
}

type createPaymentRequest struct {
	DealID      *uuid.UUID `json:"deal_id"`
	ContactID   *uuid.UUID `json:"contact_id"`
	Amount      float64    `json:"amount" binding:"required,gt=0"`
	Currency    string     `json:"currency"`
	Description string     `json:"description"`
	ReturnURL   string     `json:"return_url"`
}

type syncPaymentRequest struct {
	Status *domain.PaymentStatus `json:"status"`
}

type yooKassaWebhookRequest struct {
	Type   string `json:"type"`
	Event  string `json:"event"`
	Object struct {
		ID     string               `json:"id"`
		Status domain.PaymentStatus `json:"status"`
	} `json:"object"`
}

func (h *PaymentHandler) List(c *gin.Context) {
	dealID, err := parseOptionalUUIDQuery(c, "deal_id")
	if err != nil {
		response.BadRequest(c, "invalid deal_id")
		return
	}
	var status *domain.PaymentStatus
	if s := c.Query("status"); s != "" {
		ps := domain.PaymentStatus(s)
		status = &ps
	}

	res, err := h.uc.List(c.Request.Context(), domain.PaymentFilter{
		Pagination: parsePagination(c),
		DealID:     dealID,
		Status:     status,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, res)
}

func (h *PaymentHandler) GetByID(c *gin.Context) {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid payment id")
		return
	}
	payment, err := h.uc.GetByID(c.Request.Context(), id)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, payment)
}

func (h *PaymentHandler) Create(c *gin.Context) {
	var req createPaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	actorID := middleware.GetUserID(c)
	payment, err := h.uc.Create(c.Request.Context(), actorID, usecase.CreatePaymentInput{
		DealID:      req.DealID,
		ContactID:   req.ContactID,
		Amount:      req.Amount,
		Currency:    req.Currency,
		Description: req.Description,
		ReturnURL:   req.ReturnURL,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, payment)
}

func (h *PaymentHandler) Sync(c *gin.Context) {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid payment id")
		return
	}

	var req syncPaymentRequest
	_ = c.ShouldBindJSON(&req)

	actorID := middleware.GetUserID(c)
	payment, err := h.uc.SyncStatus(c.Request.Context(), actorID, id, req.Status)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, payment)
}

func (h *PaymentHandler) YooKassaWebhook(c *gin.Context) {
	if h.webhookSecret != "" {
		provided := c.GetHeader("X-Webhook-Secret")
		if provided == "" {
			provided = c.Query("secret")
		}
		if subtle.ConstantTimeCompare([]byte(provided), []byte(h.webhookSecret)) != 1 {
			response.Error(c, domain.ErrUnauthorized)
			return
		}
	}

	var req yooKassaWebhookRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	payment, err := h.uc.HandleWebhook(c.Request.Context(), req.Event, req.Object.ID, req.Object.Status)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, payment)
}
