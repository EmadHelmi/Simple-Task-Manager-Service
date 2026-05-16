package httpapi

import (
	"errors"
	"net/http"

	"github.com/emad/todo_app/internal/domain"
	"github.com/gin-gonic/gin"
)

// Response is the standard API response envelope.
type Response struct {
	Success bool      `json:"success"`
	Data    any       `json:"data"`
	Error   *APIError `json:"error"`
	Meta    any       `json:"meta"`
}

// APIError is the stable error body returned by the API.
type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// PageMeta contains pagination metadata.
type PageMeta struct {
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
	Total    int64 `json:"total"`
}

// TaskEnvelope documents a single-task success response.
type TaskEnvelope struct {
	Success bool         `json:"success"`
	Data    TaskResponse `json:"data"`
	Error   *APIError    `json:"error"`
	Meta    any          `json:"meta"`
}

// TaskListEnvelope documents a paginated task list response.
type TaskListEnvelope struct {
	Success bool           `json:"success"`
	Data    []TaskResponse `json:"data"`
	Error   *APIError      `json:"error"`
	Meta    PageMeta       `json:"meta"`
}

// HealthEnvelope documents the health response.
type HealthEnvelope struct {
	Success bool           `json:"success"`
	Data    HealthResponse `json:"data"`
	Error   *APIError      `json:"error"`
	Meta    any            `json:"meta"`
}

// DeleteEnvelope documents the delete response.
type DeleteEnvelope struct {
	Success bool           `json:"success"`
	Data    DeleteResponse `json:"data"`
	Error   *APIError      `json:"error"`
	Meta    any            `json:"meta"`
}

// ErrorEnvelope documents the standard error response.
type ErrorEnvelope struct {
	Success bool      `json:"success"`
	Data    any       `json:"data"`
	Error   *APIError `json:"error"`
	Meta    any       `json:"meta"`
}

func writeSuccess(c *gin.Context, status int, data any, meta any) {
	c.JSON(status, Response{Success: true, Data: data, Error: nil, Meta: meta})
}

func writeError(c *gin.Context, err error) {
	status := http.StatusInternalServerError
	apiErr := APIError{Code: "internal_error", Message: "internal server error"}

	switch {
	case errors.Is(err, domain.ErrInvalidTask):
		status = http.StatusBadRequest
		apiErr = APIError{Code: "invalid_task", Message: err.Error()}
	case errors.Is(err, domain.ErrTaskNotFound):
		status = http.StatusNotFound
		apiErr = APIError{Code: "task_not_found", Message: "task not found"}
	}

	c.JSON(status, Response{Success: false, Data: nil, Error: &apiErr, Meta: nil})
}
