package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/emad/todo_app/internal/domain"
)

func TestTaskServiceCreateAndGet(t *testing.T) {
	service := NewTaskService(NewMemoryTaskRepository())
	service.clock = fixedClock()

	task, err := service.Create(context.Background(), CreateTaskInput{
		Title:       "  Write API  ",
		Description: " docs ",
		Assignee:    " emad ",
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if task.ID == "" || task.Title != "Write API" || task.Status != domain.TaskStatusPending {
		t.Fatalf("unexpected task: %+v", task)
	}

	got, err := service.Get(context.Background(), task.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got.ID != task.ID {
		t.Fatalf("Get() ID = %s, want %s", got.ID, task.ID)
	}
}

func TestTaskServiceRejectsInvalidCreate(t *testing.T) {
	service := NewTaskService(NewMemoryTaskRepository())
	_, err := service.Create(context.Background(), CreateTaskInput{})
	if !errors.Is(err, domain.ErrInvalidTask) {
		t.Fatalf("Create() error = %v, want invalid task", err)
	}
}

func TestTaskServiceUpdateCompletesTask(t *testing.T) {
	service := NewTaskService(NewMemoryTaskRepository())
	service.clock = fixedClock()

	task, err := service.Create(context.Background(), CreateTaskInput{Title: "Ship"})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	status := domain.TaskStatusCompleted
	updated, err := service.Update(context.Background(), task.ID, UpdateTaskInput{Status: &status})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}

	if updated.Status != domain.TaskStatusCompleted || updated.CompletedAt == nil {
		t.Fatalf("expected completed task with completed_at, got %+v", updated)
	}
}

func TestTaskServiceListFiltersAndPaginates(t *testing.T) {
	service := NewTaskService(NewMemoryTaskRepository())
	service.clock = fixedClock()
	status := domain.TaskStatusInProgress

	if _, err := service.Create(context.Background(), CreateTaskInput{Title: "A", Assignee: "one"}); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Create(context.Background(), CreateTaskInput{Title: "B", Status: status, Assignee: "two"}); err != nil {
		t.Fatal(err)
	}

	page, err := service.List(context.Background(), ListTasksFilter{Status: &status, Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if page.Total != 1 || len(page.Tasks) != 1 || page.Tasks[0].Title != "B" {
		t.Fatalf("unexpected page: %+v", page)
	}
}

func TestTaskServiceListNormalizesPageSize(t *testing.T) {
	service := NewTaskService(NewMemoryTaskRepository())
	if _, err := service.Create(context.Background(), CreateTaskInput{Title: "A"}); err != nil {
		t.Fatal(err)
	}

	page, err := service.List(context.Background(), ListTasksFilter{Page: -1, PageSize: 1000})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if page.Page != 1 || page.PageSize != 100 {
		t.Fatalf("page = %+v, want normalized page and max page size", page)
	}
}

func TestMemoryRepositoryListOutOfRange(t *testing.T) {
	repository := NewMemoryTaskRepository()
	if _, err := repository.Create(context.Background(), domain.Task{ID: "id", Title: "A", Status: domain.TaskStatusPending}); err != nil {
		t.Fatal(err)
	}
	page, err := repository.List(context.Background(), ListTasksFilter{Page: 2, PageSize: 10})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if page.Total != 1 || len(page.Tasks) != 0 {
		t.Fatalf("unexpected page: %+v", page)
	}
}

func TestTaskServiceDelete(t *testing.T) {
	service := NewTaskService(NewMemoryTaskRepository())
	task, err := service.Create(context.Background(), CreateTaskInput{Title: "Remove me"})
	if err != nil {
		t.Fatal(err)
	}
	if err := service.Delete(context.Background(), task.ID); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if _, err := service.Get(context.Background(), task.ID); !IsNotFound(err) {
		t.Fatalf("Get() error = %v, want not found", err)
	}
}

func TestTaskServiceCount(t *testing.T) {
	service := NewTaskService(NewMemoryTaskRepository())
	if _, err := service.Create(context.Background(), CreateTaskInput{Title: "Count me"}); err != nil {
		t.Fatal(err)
	}
	count, err := service.Count(context.Background())
	if err != nil {
		t.Fatalf("Count() error = %v", err)
	}
	if count != 1 {
		t.Fatalf("Count() = %d", count)
	}
}

func TestMemoryRepositoryUpdateAndDeleteNotFound(t *testing.T) {
	repository := NewMemoryTaskRepository()
	if _, err := repository.Update(context.Background(), domain.Task{ID: "missing"}); !errors.Is(err, domain.ErrTaskNotFound) {
		t.Fatalf("Update() error = %v, want not found", err)
	}
	if err := repository.Delete(context.Background(), "missing"); !errors.Is(err, domain.ErrTaskNotFound) {
		t.Fatalf("Delete() error = %v, want not found", err)
	}
}

func TestTaskServiceGetMissingID(t *testing.T) {
	service := NewTaskService(NewMemoryTaskRepository())
	if _, err := service.Get(context.Background(), " "); !IsNotFound(err) {
		t.Fatalf("Get() error = %v, want not found", err)
	}
}

func TestTaskServiceUpdateFieldsAndReopen(t *testing.T) {
	service := NewTaskService(NewMemoryTaskRepository())
	service.clock = fixedClock()

	completed := domain.TaskStatusCompleted
	task, err := service.Create(context.Background(), CreateTaskInput{Title: "Ship", Status: completed})
	if err != nil {
		t.Fatal(err)
	}

	title := "Ship again"
	description := "updated"
	assignee := "emad"
	status := domain.TaskStatusInProgress
	updated, err := service.Update(context.Background(), task.ID, UpdateTaskInput{
		Title:       &title,
		Description: &description,
		Assignee:    &assignee,
		Status:      &status,
	})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if updated.Title != title || updated.Description != description || updated.Assignee != assignee {
		t.Fatalf("unexpected updated task: %+v", updated)
	}
	if updated.CompletedAt != nil {
		t.Fatalf("CompletedAt = %v, want nil", updated.CompletedAt)
	}
}

func TestTaskServiceInvalidListStatus(t *testing.T) {
	service := NewTaskService(NewMemoryTaskRepository())
	status := domain.TaskStatus("blocked")
	_, err := service.List(context.Background(), ListTasksFilter{Status: &status})
	if !IsInvalid(err) {
		t.Fatalf("List() error = %v, want invalid", err)
	}
}

func TestTaskServiceDeleteMissingID(t *testing.T) {
	service := NewTaskService(NewMemoryTaskRepository())
	if err := service.Delete(context.Background(), ""); !IsNotFound(err) {
		t.Fatalf("Delete() error = %v, want not found", err)
	}
}

func fixedClock() func() time.Time {
	return func() time.Time {
		return time.Date(2026, 5, 16, 10, 0, 0, 0, time.UTC)
	}
}
