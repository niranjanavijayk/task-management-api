// Package handler speaks HTTP: it reads requests and writes responses.
// It contains no business rules; those live in the service layer.
package handler

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"task-management-api/internal/apperr"
	"task-management-api/internal/model"
	"task-management-api/internal/service"
)

// CreateTaskRequest is the JSON body of POST /tasks.
type CreateTaskRequest struct {
	Title       string `json:"title" binding:"required,max=100"`
	Description string `json:"description" binding:"max=500"`
	Status      string `json:"status" binding:"omitempty,oneof=pending completed"`
}

// UpdateTaskRequest is the JSON body of PUT /tasks/:id (full replacement).
type UpdateTaskRequest struct {
	Title       string `json:"title" binding:"required,max=100"`
	Description string `json:"description" binding:"max=500"`
	Status      string `json:"status" binding:"required,oneof=pending completed"`
}

// TaskHandler exposes the task endpoints.
type TaskHandler struct {
	svc service.TaskService
}

// NewTaskHandler creates a handler that depends only on the service interface.
func NewTaskHandler(svc service.TaskService) *TaskHandler {
	return &TaskHandler{svc: svc}
}

// RegisterRoutes attaches the task endpoints to a route group (e.g. /api/v1).
func (h *TaskHandler) RegisterRoutes(rg *gin.RouterGroup) {
	tasks := rg.Group("/tasks")
	tasks.POST("", h.Create)
	tasks.GET("", h.List)
	tasks.GET("/:id", h.GetByID)
	tasks.PUT("/:id", h.Update)
	tasks.DELETE("/:id", h.Delete)
}

// Create handles POST /api/v1/tasks.
func (h *TaskHandler) Create(c *gin.Context) {
	var req CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeBindError(c, err) // 400
		return
	}

	task, err := h.svc.Create(c.Request.Context(), service.TaskInput{
		Title:       req.Title,
		Description: req.Description,
		Status:      model.Status(req.Status),
	})
	if err != nil {
		writeError(c, err) // 400, 409, 500
		return
	}

	c.Header("Location", fmt.Sprintf("/api/v1/tasks/%d", task.ID))
	c.JSON(http.StatusCreated, task) // 201
}

// List handles GET /api/v1/tasks.
func (h *TaskHandler) List(c *gin.Context) {
	tasks, err := h.svc.List(c.Request.Context())
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, tasks) // 200
}

// GetByID handles GET /api/v1/tasks/:id.
func (h *TaskHandler) GetByID(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	task, err := h.svc.GetByID(c.Request.Context(), id)
	if err != nil {
		writeError(c, err) // 404
		return
	}
	c.JSON(http.StatusOK, task)
}

// Update handles PUT /api/v1/tasks/:id.
func (h *TaskHandler) Update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	var req UpdateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		writeBindError(c, err)
		return
	}

	task, err := h.svc.Update(c.Request.Context(), id, service.TaskInput{
		Title:       req.Title,
		Description: req.Description,
		Status:      model.Status(req.Status),
	})
	if err != nil {
		writeError(c, err) // 400, 404, 409
		return
	}
	c.JSON(http.StatusOK, task)
}

// Delete handles DELETE /api/v1/tasks/:id.
func (h *TaskHandler) Delete(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		writeError(c, err) // 404
		return
	}
	c.Status(http.StatusNoContent) // 204, no body
}

// parseID reads :id from the URL. On failure it writes a 400 and returns false.
func parseID(c *gin.Context) (int, bool) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		writeError(c, apperr.NewInvalidInput("id must be a positive integer"))
		return 0, false
	}
	return id, true
}
