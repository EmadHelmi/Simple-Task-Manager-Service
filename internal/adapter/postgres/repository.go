package postgres

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/emad/todo_app/internal/domain"
	"github.com/emad/todo_app/internal/usecase"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type database interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// TaskRepository persists tasks in PostgreSQL.
type TaskRepository struct {
	pool database
}

// NewTaskRepository creates a PostgreSQL task repository.
func NewTaskRepository(pool database) *TaskRepository {
	return &TaskRepository{pool: pool}
}

// Create inserts a task.
func (r *TaskRepository) Create(ctx context.Context, task domain.Task) (domain.Task, error) {
	const query = `
		INSERT INTO tasks (id, title, description, status, assignee, created_at, updated_at, completed_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
	_, err := r.pool.Exec(ctx, query, task.ID, task.Title, task.Description, task.Status, task.Assignee, task.CreatedAt, task.UpdatedAt, task.CompletedAt)
	if err != nil {
		return domain.Task{}, err
	}
	return task, nil
}

// Get returns a task by id.
func (r *TaskRepository) Get(ctx context.Context, id string) (domain.Task, error) {
	const query = `
		SELECT id, title, description, status, assignee, created_at, updated_at, completed_at
		FROM tasks
		WHERE id = $1`
	task, err := scanTask(r.pool.QueryRow(ctx, query, id))
	if err != nil {
		return domain.Task{}, mapNotFound(err)
	}
	return task, nil
}

// List returns a filtered page of tasks.
func (r *TaskRepository) List(ctx context.Context, filter usecase.ListTasksFilter) (usecase.TaskPage, error) {
	whereSQL, args := buildTaskFilters(filter)
	countQuery := "SELECT COUNT(*) FROM tasks" + whereSQL

	var total int64
	if err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return usecase.TaskPage{}, err
	}

	offset := (filter.Page - 1) * filter.PageSize
	args = append(args, filter.PageSize, offset)
	query := fmt.Sprintf(`
		SELECT id, title, description, status, assignee, created_at, updated_at, completed_at
		FROM tasks%s
		ORDER BY created_at DESC
		LIMIT $%d OFFSET $%d`, whereSQL, len(args)-1, len(args))

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return usecase.TaskPage{}, err
	}
	defer rows.Close()

	tasks := make([]domain.Task, 0)
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return usecase.TaskPage{}, err
		}
		tasks = append(tasks, task)
	}
	if err := rows.Err(); err != nil {
		return usecase.TaskPage{}, err
	}

	return usecase.TaskPage{
		Tasks:    tasks,
		Page:     filter.Page,
		PageSize: filter.PageSize,
		Total:    total,
	}, nil
}

// Update replaces a task.
func (r *TaskRepository) Update(ctx context.Context, task domain.Task) (domain.Task, error) {
	const query = `
		UPDATE tasks
		SET title = $2, description = $3, status = $4, assignee = $5, updated_at = $6, completed_at = $7
		WHERE id = $1`
	tag, err := r.pool.Exec(ctx, query, task.ID, task.Title, task.Description, task.Status, task.Assignee, task.UpdatedAt, task.CompletedAt)
	if err != nil {
		return domain.Task{}, err
	}
	if tag.RowsAffected() == 0 {
		return domain.Task{}, domain.ErrTaskNotFound
	}
	return task, nil
}

// Delete removes a task.
func (r *TaskRepository) Delete(ctx context.Context, id string) error {
	tag, err := r.pool.Exec(ctx, "DELETE FROM tasks WHERE id = $1", id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrTaskNotFound
	}
	return nil
}

// Count returns the total number of tasks.
func (r *TaskRepository) Count(ctx context.Context) (int64, error) {
	var count int64
	if err := r.pool.QueryRow(ctx, "SELECT COUNT(*) FROM tasks").Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

func buildTaskFilters(filter usecase.ListTasksFilter) (string, []any) {
	clauses := make([]string, 0, 2)
	args := make([]any, 0, 2)
	if filter.Status != nil {
		args = append(args, *filter.Status)
		clauses = append(clauses, fmt.Sprintf("status = $%d", len(args)))
	}
	if strings.TrimSpace(filter.Assignee) != "" {
		args = append(args, strings.TrimSpace(filter.Assignee))
		clauses = append(clauses, fmt.Sprintf("assignee = $%d", len(args)))
	}
	if len(clauses) == 0 {
		return "", args
	}
	return " WHERE " + strings.Join(clauses, " AND "), args
}

type taskScanner interface {
	Scan(dest ...any) error
}

func scanTask(scanner taskScanner) (domain.Task, error) {
	var task domain.Task
	var status string
	var completedAt *time.Time
	if err := scanner.Scan(
		&task.ID,
		&task.Title,
		&task.Description,
		&status,
		&task.Assignee,
		&task.CreatedAt,
		&task.UpdatedAt,
		&completedAt,
	); err != nil {
		return domain.Task{}, err
	}
	task.Status = domain.TaskStatus(status)
	task.CompletedAt = completedAt
	return task, nil
}

func mapNotFound(err error) error {
	if err == pgx.ErrNoRows {
		return domain.ErrTaskNotFound
	}
	return err
}
