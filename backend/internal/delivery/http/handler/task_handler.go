package handler

import (
	"strconv"
	"time"

	"github.com/crm-boilerplate/backend/internal/delivery/http/middleware"
	"github.com/crm-boilerplate/backend/internal/delivery/http/response"
	"github.com/crm-boilerplate/backend/internal/domain"
	"github.com/crm-boilerplate/backend/internal/usecase"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type TaskHandler struct {
	uc *usecase.TaskUseCase
}

func NewTaskHandler(uc *usecase.TaskUseCase) *TaskHandler {
	return &TaskHandler{uc: uc}
}

type taskRequest struct {
	Title       string              `json:"title" binding:"required"`
	Description string              `json:"description"`
	Status      domain.TaskStatus   `json:"status"`
	Priority    domain.TaskPriority `json:"priority"`
	DueDate     *time.Time          `json:"due_date"`
	RemindAt    *time.Time          `json:"remind_at"`
	EntityType  *domain.EntityType  `json:"entity_type"`
	EntityID    *uuid.UUID          `json:"entity_id"`
	AssigneeID  *uuid.UUID          `json:"assignee_id"`
}

type updateTaskStatusRequest struct {
	Status domain.TaskStatus `json:"status" binding:"required"`
}

func (h *TaskHandler) List(c *gin.Context) {
	assigneeID, err := parseOptionalUUIDQuery(c, "assignee_id")
	if err != nil {
		response.BadRequest(c, "invalid assignee_id")
		return
	}
	entityID, err := parseOptionalUUIDQuery(c, "entity_id")
	if err != nil {
		response.BadRequest(c, "invalid entity_id")
		return
	}

	var status *domain.TaskStatus
	if s := c.Query("status"); s != "" {
		ts := domain.TaskStatus(s)
		status = &ts
	}
	var priority *domain.TaskPriority
	if p := c.Query("priority"); p != "" {
		tp := domain.TaskPriority(p)
		priority = &tp
	}
	var entityType *domain.EntityType
	if et := c.Query("entity_type"); et != "" {
		parsed := domain.EntityType(et)
		entityType = &parsed
	}
	overdue, _ := strconv.ParseBool(c.Query("overdue"))

	res, err := h.uc.List(c.Request.Context(), domain.TaskFilter{
		Pagination: parsePagination(c),
		Status:     status,
		Priority:   priority,
		AssigneeID: assigneeID,
		EntityType: entityType,
		EntityID:   entityID,
		Overdue:    overdue,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, res)
}

func (h *TaskHandler) GetByID(c *gin.Context) {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid task id")
		return
	}
	task, err := h.uc.GetByID(c.Request.Context(), id)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, task)
}

func (h *TaskHandler) Create(c *gin.Context) {
	var req taskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	actorID := middleware.GetUserID(c)
	task, err := h.uc.Create(c.Request.Context(), actorID, usecase.TaskInput{
		Title:       req.Title,
		Description: req.Description,
		Status:      req.Status,
		Priority:    req.Priority,
		DueDate:     req.DueDate,
		RemindAt:    req.RemindAt,
		EntityType:  req.EntityType,
		EntityID:    req.EntityID,
		AssigneeID:  req.AssigneeID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Created(c, task)
}

func (h *TaskHandler) Update(c *gin.Context) {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid task id")
		return
	}
	var req taskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	actorID := middleware.GetUserID(c)
	task, err := h.uc.Update(c.Request.Context(), actorID, id, usecase.TaskInput{
		Title:       req.Title,
		Description: req.Description,
		Status:      req.Status,
		Priority:    req.Priority,
		DueDate:     req.DueDate,
		RemindAt:    req.RemindAt,
		EntityType:  req.EntityType,
		EntityID:    req.EntityID,
		AssigneeID:  req.AssigneeID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, task)
}

func (h *TaskHandler) UpdateStatus(c *gin.Context) {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid task id")
		return
	}
	var req updateTaskStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	actorID := middleware.GetUserID(c)
	task, err := h.uc.UpdateStatus(c.Request.Context(), actorID, id, req.Status)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.OK(c, task)
}

func (h *TaskHandler) Delete(c *gin.Context) {
	id, err := parseUUIDParam(c, "id")
	if err != nil {
		response.BadRequest(c, "invalid task id")
		return
	}
	if err := h.uc.Delete(c.Request.Context(), id); err != nil {
		response.Error(c, err)
		return
	}
	response.NoContent(c)
}
