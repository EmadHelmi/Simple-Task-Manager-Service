package usecase

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/emad/todo_app/internal/domain"
	"github.com/google/uuid"
)

const (
	defaultPage     = 1
	defaultPageSize = 20
	maxPageSize     = 100
)

// TaskRepository defines persistence behavior required by task use cases.
type TaskRepository interface {
	Create(ctx context.Context, task domain.Task) (domain.Task, error)
	Get(ctx context.Context, id string) (domain.Task, error)
	List(ctx context.Context, filter ListTasksFilter) (TaskPage, error)
	Update(ctx context.Context, task domain.Task) (domain.Task, error)
	Delete(ctx context.Context, id string) error
	Count(ctx context.Context) (int64, error)
}

// TaskService contains application use cases for tasks.
type TaskService struct {
	repository TaskRepository
	clock      func() time.Time
}

// ListTasksFilter contains filtering and pagination options.
type ListTasksFilter struct {
	Page     int
	PageSize int
	Status   *domain.TaskStatus
	Assignee string
}

// TaskPage is a paginated result of tasks.
type TaskPage struct {
	Tasks    []domain.Task
	Page     int
	PageSize int
	Total    int64
}

// CreateTaskInput is the input for creating a task.
type CreateTaskInput struct {
	Title       string
	Description string
	Status      domain.TaskStatus
	Assignee    string
}

// UpdateTaskInput is the input for patching a task.
type UpdateTaskInput struct {
	Title       *string
	Description *string
	Status      *domain.TaskStatus
	Assignee    *string
}

// NewTaskService creates a task service.
func NewTaskService(repository TaskRepository) *TaskService {
	return &TaskService{
		repository: repository,
		clock:      func() time.Time { return time.Now().UTC() },
	}
}

// Create creates a new task.
func (s *TaskService) Create(ctx context.Context, input CreateTaskInput) (domain.Task, error) {
	now := s.clock()
	status := input.Status
	if status == "" {
		status = domain.TaskStatusPending
	}

	task := domain.Task{
		ID:          uuid.NewString(),
		Title:       strings.TrimSpace(input.Title),
		Description: strings.TrimSpace(input.Description),
		Status:      status,
		Assignee:    strings.TrimSpace(input.Assignee),
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if status == domain.TaskStatusCompleted {
		task.CompletedAt = &now
	}
	if err := task.Validate(); err != nil {
		return domain.Task{}, err
	}
	return s.repository.Create(ctx, task)
}

// Get returns a task by id.
func (s *TaskService) Get(ctx context.Context, id string) (domain.Task, error) {
	if strings.TrimSpace(id) == "" {
		return domain.Task{}, domain.ErrTaskNotFound
	}
	return s.repository.Get(ctx, id)
}

// List returns tasks with filters and pagination defaults.
func (s *TaskService) List(ctx context.Context, filter ListTasksFilter) (TaskPage, error) {
	filter = normalizeFilter(filter)
	if filter.Status != nil && !filter.Status.Valid() {
		return TaskPage{}, domain.ErrInvalidTask
	}
	return s.repository.List(ctx, filter)
}

// Update patches an existing task.
func (s *TaskService) Update(ctx context.Context, id string, input UpdateTaskInput) (domain.Task, error) {
	task, err := s.Get(ctx, id)
	if err != nil {
		return domain.Task{}, err
	}

	if input.Title != nil {
		task.Title = strings.TrimSpace(*input.Title)
	}
	if input.Description != nil {
		task.Description = strings.TrimSpace(*input.Description)
	}
	if input.Assignee != nil {
		task.Assignee = strings.TrimSpace(*input.Assignee)
	}
	if input.Status != nil {
		if !input.Status.Valid() {
			return domain.Task{}, domain.ErrInvalidTask
		}
		task.Status = *input.Status
		if task.Status == domain.TaskStatusCompleted {
			now := s.clock()
			task.CompletedAt = &now
		} else {
			task.CompletedAt = nil
		}
	}

	task.UpdatedAt = s.clock()
	if err := task.Validate(); err != nil {
		return domain.Task{}, err
	}
	return s.repository.Update(ctx, task)
}

// Delete removes a task by id.
func (s *TaskService) Delete(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return domain.ErrTaskNotFound
	}
	return s.repository.Delete(ctx, id)
}

// Count returns the number of persisted tasks.
func (s *TaskService) Count(ctx context.Context) (int64, error) {
	return s.repository.Count(ctx)
}

func normalizeFilter(filter ListTasksFilter) ListTasksFilter {
	if filter.Page <= 0 {
		filter.Page = defaultPage
	}
	if filter.PageSize <= 0 {
		filter.PageSize = defaultPageSize
	}
	if filter.PageSize > maxPageSize {
		filter.PageSize = maxPageSize
	}
	filter.Assignee = strings.TrimSpace(filter.Assignee)
	return filter
}

// IsNotFound reports whether an error represents a missing task.
func IsNotFound(err error) bool {
	return errors.Is(err, domain.ErrTaskNotFound)
}

// IsInvalid reports whether an error represents invalid task input.
func IsInvalid(err error) bool {
	return errors.Is(err, domain.ErrInvalidTask)
}
