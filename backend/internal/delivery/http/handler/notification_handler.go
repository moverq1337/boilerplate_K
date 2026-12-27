package handler

import (
	"github.com/crm-boilerplate/backend/internal/delivery/http/middleware"
	"github.com/crm-boilerplate/backend/internal/delivery/http/response"
	"github.com/crm-boilerplate/backend/internal/domain"
	"github.com/crm-boilerplate/backend/internal/usecase"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type NotificationHandler struct {
	uc *usecase.NotificationUseCase
}

func NewNotificationHandler(uc *usecase.NotificationUseCase) *NotificationHandler {
	return &NotificationHandler{uc: uc}
}

type sendEmailRequest struct {
	To         string             `json:"to" binding:"required,email"`
	Subject    string             `json:"subject" binding:"required"`
	Body       string             `json:"body" binding:"required"`
	EntityType *domain.EntityType `json:"entity_type"`
	EntityID   *uuid.UUID         `json:"entity_id"`
}

func (h *NotificationHandler) SendEmail(c *gin.Context) {
	var req sendEmailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	actorID := middleware.GetUserID(c)
	if err := h.uc.SendEmail(c.Request.Context(), actorID, usecase.SendEmailInput{
		To:         req.To,
		Subject:    req.Subject,
		Body:       req.Body,
		EntityType: req.EntityType,
		EntityID:   req.EntityID,
	}); err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, gin.H{"sent": true})
}
