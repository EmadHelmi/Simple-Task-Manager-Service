package domain

import (
	"errors"
	"strings"
	"time"
)

// TaskStatus is the lifecycle state of a task.
type TaskStatus string

const (
	TaskStatusPending    TaskStatus = "pending"
	TaskStatusInProgress TaskStatus = "in_progress"
	TaskStatusCompleted  TaskStatus = "completed"
)

// Task is the domain entity for a ToDo item.
type Task struct {
	ID          string
	Title       string
	Description string
	Status      TaskStatus
	Assignee    string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	CompletedAt *time.Time
}

var (
	// ErrInvalidTask is returned when a task violates domain rules.
	ErrInvalidTask = errors.New("invalid task")
	// ErrTaskNotFound is returned when a task cannot be found.
	ErrTaskNotFound = errors.New("task not found")
)

// Validate checks the task fields that are independent of infrastructure.
func (t Task) Validate() error {
	if strings.TrimSpace(t.ID) == "" {
		return wrapInvalid("id is required")
	}
	if strings.TrimSpace(t.Title) == "" {
		return wrapInvalid("title is required")
	}
	if len(t.Title) > 200 {
		return wrapInvalid("title must be at most 200 characters")
	}
	if !t.Status.Valid() {
		return wrapInvalid("status is invalid")
	}
	if t.Status == TaskStatusCompleted && t.CompletedAt == nil {
		return wrapInvalid("completed_at is required for completed tasks")
	}
	if t.Status != TaskStatusCompleted && t.CompletedAt != nil {
		return wrapInvalid("completed_at is only allowed for completed tasks")
	}
	return nil
}

// Valid reports whether the status is supported by the API.
func (s TaskStatus) Valid() bool {
	switch s {
	case TaskStatusPending, TaskStatusInProgress, TaskStatusCompleted:
		return true
	default:
		return false
	}
}

func wrapInvalid(message string) error {
	return errors.Join(ErrInvalidTask, errors.New(message))
}
