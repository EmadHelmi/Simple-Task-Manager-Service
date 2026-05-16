package httpapi

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/emad/todo_app/internal/domain"
	"github.com/emad/todo_app/internal/observability"
	"github.com/emad/todo_app/internal/usecase"
	"github.com/gin-gonic/gin"
)

// TaskHandler exposes task use cases over HTTP.
type TaskHandler struct {
	service *usecase.TaskService
	metrics *observability.Metrics
}

// NewTaskHandler creates a task HTTP handler.
func NewTaskHandler(service *usecase.TaskService, metrics *observability.Metrics) *TaskHandler {
	return &TaskHandler{service: service, metrics: metrics}
}

// Create handles POST /tasks.
// @Summary Create a task
// @Description Create a new task. If status is omitted, the task starts as pending.
// @Tags tasks
// @Accept json
// @Produce json
// @Param request body CreateTaskRequest true "Task creation payload"
// @Success 201 {object} TaskEnvelope
// @Failure 400 {object} ErrorEnvelope
// @Failure 500 {object} ErrorEnvelope
// @Router /tasks [post]
func (h *TaskHandler) Create(c *gin.Context) {
	var request CreateTaskRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		writeError(c, errors.Join(domain.ErrInvalidTask, err))
		return
	}

	task, err := h.service.Create(c.Request.Context(), usecase.CreateTaskInput{
		Title:       request.Title,
		Description: request.Description,
		Status:      request.Status,
		Assignee:    request.Assignee,
	})
	if err != nil {
		writeError(c, err)
		return
	}
	h.refreshTasksCount(c)
	writeSuccess(c, http.StatusCreated, toTaskResponse(task), nil)
}

// List handles GET /tasks.
// @Summary List tasks
// @Description List tasks with pagination and optional status or assignee filters.
// @Tags tasks
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param page_size query int false "Page size" default(20) maximum(100)
// @Param status query string false "Task status" Enums(pending,in_progress,completed)
// @Param assignee query string false "Assignee"
// @Success 200 {object} TaskListEnvelope
// @Failure 400 {object} ErrorEnvelope
// @Failure 500 {object} ErrorEnvelope
// @Router /tasks [get]
func (h *TaskHandler) List(c *gin.Context) {
	filter, err := parseListFilter(c)
	if err != nil {
		writeError(c, err)
		return
	}

	page, err := h.service.List(c.Request.Context(), filter)
	if err != nil {
		writeError(c, err)
		return
	}

	writeSuccess(c, http.StatusOK, toTaskResponses(page.Tasks), PageMeta{
		Page:     page.Page,
		PageSize: page.PageSize,
		Total:    page.Total,
	})
}

// Get handles GET /tasks/:id.
// @Summary Get a task
// @Description Get a task by id.
// @Tags tasks
// @Produce json
// @Param id path string true "Task id"
// @Success 200 {object} TaskEnvelope
// @Failure 404 {object} ErrorEnvelope
// @Failure 500 {object} ErrorEnvelope
// @Router /tasks/{id} [get]
func (h *TaskHandler) Get(c *gin.Context) {
	task, err := h.service.Get(c.Request.Context(), c.Param("id"))
	if err != nil {
		writeError(c, err)
		return
	}
	writeSuccess(c, http.StatusOK, toTaskResponse(task), nil)
}

// Update handles PATCH /tasks/:id.
// @Summary Update a task
// @Description Patch task fields. Setting status to completed also sets completed_at.
// @Tags tasks
// @Accept json
// @Produce json
// @Param id path string true "Task id"
// @Param request body UpdateTaskRequest true "Task update payload"
// @Success 200 {object} TaskEnvelope
// @Failure 400 {object} ErrorEnvelope
// @Failure 404 {object} ErrorEnvelope
// @Failure 500 {object} ErrorEnvelope
// @Router /tasks/{id} [patch]
func (h *TaskHandler) Update(c *gin.Context) {
	var request UpdateTaskRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		writeError(c, errors.Join(domain.ErrInvalidTask, err))
		return
	}

	task, err := h.service.Update(c.Request.Context(), c.Param("id"), usecase.UpdateTaskInput{
		Title:       request.Title,
		Description: request.Description,
		Status:      request.Status,
		Assignee:    request.Assignee,
	})
	if err != nil {
		writeError(c, err)
		return
	}
	h.refreshTasksCount(c)
	writeSuccess(c, http.StatusOK, toTaskResponse(task), nil)
}

// Delete handles DELETE /tasks/:id.
// @Summary Delete a task
// @Description Delete a task by id.
// @Tags tasks
// @Produce json
// @Param id path string true "Task id"
// @Success 200 {object} DeleteEnvelope
// @Failure 404 {object} ErrorEnvelope
// @Failure 500 {object} ErrorEnvelope
// @Router /tasks/{id} [delete]
func (h *TaskHandler) Delete(c *gin.Context) {
	if err := h.service.Delete(c.Request.Context(), c.Param("id")); err != nil {
		writeError(c, err)
		return
	}
	h.refreshTasksCount(c)
	writeSuccess(c, http.StatusOK, DeleteResponse{Deleted: true}, nil)
}

func parseListFilter(c *gin.Context) (usecase.ListTasksFilter, error) {
	page, err := parsePositiveInt(c.DefaultQuery("page", "1"))
	if err != nil {
		return usecase.ListTasksFilter{}, errors.Join(domain.ErrInvalidTask, err)
	}
	pageSize, err := parsePositiveInt(c.DefaultQuery("page_size", "20"))
	if err != nil {
		return usecase.ListTasksFilter{}, errors.Join(domain.ErrInvalidTask, err)
	}

	var status *domain.TaskStatus
	if rawStatus := c.Query("status"); rawStatus != "" {
		parsed := domain.TaskStatus(rawStatus)
		status = &parsed
	}

	return usecase.ListTasksFilter{
		Page:     page,
		PageSize: pageSize,
		Status:   status,
		Assignee: c.Query("assignee"),
	}, nil
}

func parsePositiveInt(value string) (int, error) {
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed <= 0 {
		return 0, errors.New("pagination values must be positive integers")
	}
	return parsed, nil
}

func (h *TaskHandler) refreshTasksCount(c *gin.Context) {
	count, err := h.service.Count(c.Request.Context())
	if err == nil {
		h.metrics.SetTasksCount(count)
	}
}
