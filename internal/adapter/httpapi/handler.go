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
func (h *TaskHandler) Create(c *gin.Context) {
	var request createTaskRequest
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

	writeSuccess(c, http.StatusOK, toTaskResponses(page.Tasks), pageMeta{
		Page:     page.Page,
		PageSize: page.PageSize,
		Total:    page.Total,
	})
}

// Get handles GET /tasks/:id.
func (h *TaskHandler) Get(c *gin.Context) {
	task, err := h.service.Get(c.Request.Context(), c.Param("id"))
	if err != nil {
		writeError(c, err)
		return
	}
	writeSuccess(c, http.StatusOK, toTaskResponse(task), nil)
}

// Update handles PATCH /tasks/:id.
func (h *TaskHandler) Update(c *gin.Context) {
	var request updateTaskRequest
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
func (h *TaskHandler) Delete(c *gin.Context) {
	if err := h.service.Delete(c.Request.Context(), c.Param("id")); err != nil {
		writeError(c, err)
		return
	}
	h.refreshTasksCount(c)
	writeSuccess(c, http.StatusOK, gin.H{"deleted": true}, nil)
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
