package postgres

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/emad/todo_app/internal/domain"
	"github.com/emad/todo_app/internal/usecase"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestBuildTaskFilters(t *testing.T) {
	status := domain.TaskStatusCompleted

	where, args := buildTaskFilters(usecase.ListTasksFilter{
		Status:   &status,
		Assignee: "emad",
	})

	if where != " WHERE status = $1 AND assignee = $2" {
		t.Fatalf("where = %q", where)
	}
	if len(args) != 2 || args[0] != status || args[1] != "emad" {
		t.Fatalf("args = %#v", args)
	}
}

func TestBuildTaskFiltersEmpty(t *testing.T) {
	where, args := buildTaskFilters(usecase.ListTasksFilter{})
	if where != "" || len(args) != 0 {
		t.Fatalf("where = %q, args = %#v", where, args)
	}
}

func TestNewTaskRepository(t *testing.T) {
	db := &fakeDB{}
	repository := NewTaskRepository(db)
	if repository.pool != db {
		t.Fatal("repository did not keep database dependency")
	}
}

func TestTaskRepositoryCreate(t *testing.T) {
	db := &fakeDB{execTag: pgconn.NewCommandTag("INSERT 0 1")}
	repository := &TaskRepository{pool: db}
	task := testTask()

	got, err := repository.Create(context.Background(), task)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if got.ID != task.ID || len(db.execQueries) != 1 {
		t.Fatalf("unexpected create result: task=%+v queries=%v", got, db.execQueries)
	}
}

func TestTaskRepositoryCreateError(t *testing.T) {
	repository := &TaskRepository{pool: &fakeDB{execErr: errors.New("insert failed")}}
	if _, err := repository.Create(context.Background(), testTask()); err == nil {
		t.Fatal("expected create error")
	}
}

func TestTaskRepositoryGet(t *testing.T) {
	task := testTask()
	repository := &TaskRepository{pool: &fakeDB{rows: []domain.Task{task}}}

	got, err := repository.Get(context.Background(), task.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got.ID != task.ID {
		t.Fatalf("Get() ID = %s", got.ID)
	}
}

func TestTaskRepositoryGetNotFound(t *testing.T) {
	repository := &TaskRepository{pool: &fakeDB{rowErr: pgx.ErrNoRows}}

	_, err := repository.Get(context.Background(), "missing")
	if !errors.Is(err, domain.ErrTaskNotFound) {
		t.Fatalf("Get() error = %v, want not found", err)
	}
}

func TestTaskRepositoryList(t *testing.T) {
	task := testTask()
	repository := &TaskRepository{pool: &fakeDB{count: 1, rows: []domain.Task{task}}}

	page, err := repository.List(context.Background(), usecase.ListTasksFilter{Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if page.Total != 1 || len(page.Tasks) != 1 || page.Tasks[0].ID != task.ID {
		t.Fatalf("unexpected page: %+v", page)
	}
}

func TestTaskRepositoryListErrors(t *testing.T) {
	tests := []struct {
		name string
		db   *fakeDB
	}{
		{name: "count error", db: &fakeDB{rowErr: errors.New("count failed")}},
		{name: "query error", db: &fakeDB{queryErr: errors.New("query failed")}},
		{name: "scan error", db: &fakeDB{count: 1, rows: []domain.Task{testTask()}, rowsScanErr: errors.New("scan failed")}},
		{name: "rows error", db: &fakeDB{count: 1, rowsErr: errors.New("rows failed")}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repository := &TaskRepository{pool: tt.db}
			if _, err := repository.List(context.Background(), usecase.ListTasksFilter{Page: 1, PageSize: 10}); err == nil {
				t.Fatal("expected list error")
			}
		})
	}
}

func TestTaskRepositoryUpdateAndDelete(t *testing.T) {
	repository := &TaskRepository{pool: &fakeDB{execTag: pgconn.NewCommandTag("UPDATE 1")}}
	task := testTask()

	got, err := repository.Update(context.Background(), task)
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if got.ID != task.ID {
		t.Fatalf("Update() ID = %s", got.ID)
	}

	if err := repository.Delete(context.Background(), task.ID); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
}

func TestTaskRepositoryUpdateNotFound(t *testing.T) {
	repository := &TaskRepository{pool: &fakeDB{execTag: pgconn.NewCommandTag("UPDATE 0")}}
	_, err := repository.Update(context.Background(), testTask())
	if !errors.Is(err, domain.ErrTaskNotFound) {
		t.Fatalf("Update() error = %v, want not found", err)
	}
}

func TestTaskRepositoryUpdateError(t *testing.T) {
	repository := &TaskRepository{pool: &fakeDB{execErr: errors.New("update failed")}}
	if _, err := repository.Update(context.Background(), testTask()); err == nil {
		t.Fatal("expected update error")
	}
}

func TestTaskRepositoryDeleteErrors(t *testing.T) {
	tests := []struct {
		name string
		db   *fakeDB
		want error
	}{
		{name: "exec error", db: &fakeDB{execErr: errors.New("delete failed")}},
		{name: "not found", db: &fakeDB{execTag: pgconn.NewCommandTag("DELETE 0")}, want: domain.ErrTaskNotFound},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repository := &TaskRepository{pool: tt.db}
			err := repository.Delete(context.Background(), "missing")
			if err == nil {
				t.Fatal("expected delete error")
			}
			if tt.want != nil && !errors.Is(err, tt.want) {
				t.Fatalf("Delete() error = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestTaskRepositoryCount(t *testing.T) {
	repository := &TaskRepository{pool: &fakeDB{count: 7}}
	count, err := repository.Count(context.Background())
	if err != nil {
		t.Fatalf("Count() error = %v", err)
	}
	if count != 7 {
		t.Fatalf("Count() = %d", count)
	}
}

func TestTaskRepositoryCountError(t *testing.T) {
	repository := &TaskRepository{pool: &fakeDB{rowErr: errors.New("count failed")}}
	if _, err := repository.Count(context.Background()); err == nil {
		t.Fatal("expected count error")
	}
}

func TestScanTaskError(t *testing.T) {
	_, err := scanTask(fakeRow{err: errors.New("scan failed")})
	if err == nil {
		t.Fatal("expected scan error")
	}
}

func TestMapNotFoundReturnsOriginalError(t *testing.T) {
	err := errors.New("other")
	if got := mapNotFound(err); got != err {
		t.Fatalf("mapNotFound() = %v, want original error", got)
	}
}

func TestRunMigrations(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "002_second.sql"), []byte("SELECT 2"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "001_first.sql"), []byte("SELECT 1"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "ignore.txt"), []byte("ignored"), 0o600); err != nil {
		t.Fatal(err)
	}

	db := &fakeDB{execTag: pgconn.NewCommandTag("SELECT 1")}
	if err := RunMigrations(context.Background(), db, dir); err != nil {
		t.Fatalf("RunMigrations() error = %v", err)
	}
	if len(db.execQueries) != 2 || db.execQueries[0] != "SELECT 1" || db.execQueries[1] != "SELECT 2" {
		t.Fatalf("migration order = %#v", db.execQueries)
	}
}

func TestRunMigrationsErrors(t *testing.T) {
	if err := RunMigrations(context.Background(), &fakeDB{}, "missing"); err == nil {
		t.Fatal("expected missing directory error")
	}

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "001.sql"), []byte("SELECT 1"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := RunMigrations(context.Background(), &fakeDB{execErr: errors.New("exec failed")}, dir); err == nil {
		t.Fatal("expected exec error")
	}
}

func testTask() domain.Task {
	now := time.Date(2026, 5, 16, 10, 0, 0, 0, time.UTC)
	return domain.Task{
		ID:          "task-id",
		Title:       "Task",
		Description: "Description",
		Status:      domain.TaskStatusPending,
		Assignee:    "emad",
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

type fakeDB struct {
	execTag     pgconn.CommandTag
	execErr     error
	rowErr      error
	queryErr    error
	rowsErr     error
	rowsScanErr error
	count       int64
	rows        []domain.Task
	execQueries []string
}

func (f *fakeDB) Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error) {
	f.execQueries = append(f.execQueries, sql)
	return f.execTag, f.execErr
}

func (f *fakeDB) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	if f.queryErr != nil {
		return nil, f.queryErr
	}
	return &fakeRows{rows: f.rows, err: f.rowsErr, scanErr: f.rowsScanErr}, nil
}

func (f *fakeDB) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	if f.rowErr != nil {
		return fakeRow{err: f.rowErr}
	}
	if len(args) == 0 {
		return fakeCountRow{count: f.count}
	}
	if len(f.rows) == 0 {
		return fakeRow{err: pgx.ErrNoRows}
	}
	return fakeRow{task: f.rows[0]}
}

type fakeRow struct {
	task domain.Task
	err  error
}

func (r fakeRow) Scan(dest ...any) error {
	if r.err != nil {
		return r.err
	}
	assignTask(dest, r.task)
	return nil
}

type fakeCountRow struct {
	count int64
}

func (r fakeCountRow) Scan(dest ...any) error {
	*(dest[0].(*int64)) = r.count
	return nil
}

type fakeRows struct {
	rows    []domain.Task
	index   int
	err     error
	scanErr error
}

func (r *fakeRows) Close() {}

func (r *fakeRows) Err() error { return r.err }

func (r *fakeRows) CommandTag() pgconn.CommandTag { return pgconn.CommandTag{} }

func (r *fakeRows) FieldDescriptions() []pgconn.FieldDescription { return nil }

func (r *fakeRows) Next() bool {
	return r.index < len(r.rows)
}

func (r *fakeRows) Scan(dest ...any) error {
	if r.scanErr != nil {
		return r.scanErr
	}
	assignTask(dest, r.rows[r.index])
	r.index++
	return nil
}

func (r *fakeRows) Values() ([]any, error) { return nil, nil }

func (r *fakeRows) RawValues() [][]byte { return nil }

func (r *fakeRows) Conn() *pgx.Conn { return nil }

func assignTask(dest []any, task domain.Task) {
	*(dest[0].(*string)) = task.ID
	*(dest[1].(*string)) = task.Title
	*(dest[2].(*string)) = task.Description
	*(dest[3].(*string)) = string(task.Status)
	*(dest[4].(*string)) = task.Assignee
	*(dest[5].(*time.Time)) = task.CreatedAt
	*(dest[6].(*time.Time)) = task.UpdatedAt
	*(dest[7].(**time.Time)) = task.CompletedAt
}
