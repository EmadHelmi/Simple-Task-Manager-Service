package domain

import (
	"errors"
	"testing"
	"time"
)

func TestTaskValidate(t *testing.T) {
	now := time.Now().UTC()
	tests := []struct {
		name string
		task Task
		want error
	}{
		{
			name: "valid pending task",
			task: Task{ID: "task-id", Title: "Write tests", Status: TaskStatusPending},
		},
		{
			name: "requires id",
			task: Task{Title: "Write tests", Status: TaskStatusPending},
			want: ErrInvalidTask,
		},
		{
			name: "requires title",
			task: Task{ID: "task-id", Status: TaskStatusPending},
			want: ErrInvalidTask,
		},
		{
			name: "rejects invalid status",
			task: Task{ID: "task-id", Title: "Write tests", Status: "blocked"},
			want: ErrInvalidTask,
		},
		{
			name: "completed task requires timestamp",
			task: Task{ID: "task-id", Title: "Write tests", Status: TaskStatusCompleted},
			want: ErrInvalidTask,
		},
		{
			name: "non-completed task rejects timestamp",
			task: Task{ID: "task-id", Title: "Write tests", Status: TaskStatusPending, CompletedAt: &now},
			want: ErrInvalidTask,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.task.Validate()
			if !errors.Is(err, tt.want) {
				t.Fatalf("Validate() error = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestTaskStatusValid(t *testing.T) {
	validStatuses := []TaskStatus{TaskStatusPending, TaskStatusInProgress, TaskStatusCompleted}
	for _, status := range validStatuses {
		if !status.Valid() {
			t.Fatalf("expected %s to be valid", status)
		}
	}
	if TaskStatus("unknown").Valid() {
		t.Fatal("expected unknown status to be invalid")
	}
}
