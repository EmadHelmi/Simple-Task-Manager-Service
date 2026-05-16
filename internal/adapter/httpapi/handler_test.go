package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/emad/todo_app/internal/observability"
	"github.com/emad/todo_app/internal/usecase"
)

func TestTaskHandlerCRUD(t *testing.T) {
	router := NewRouter(usecase.NewTaskService(usecase.NewMemoryTaskRepository()), observability.NewMetrics())

	createBody := bytes.NewBufferString(`{"title":"Write docs","assignee":"emad"}`)
	createRecorder := httptest.NewRecorder()
	router.ServeHTTP(createRecorder, httptest.NewRequest(http.MethodPost, "/tasks", createBody))
	if createRecorder.Code != http.StatusCreated {
		t.Fatalf("POST /tasks status = %d, body = %s", createRecorder.Code, createRecorder.Body.String())
	}

	var created struct {
		Data TaskResponse `json:"data"`
	}
	if err := json.Unmarshal(createRecorder.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode create response: %v", err)
	}

	getRecorder := httptest.NewRecorder()
	router.ServeHTTP(getRecorder, httptest.NewRequest(http.MethodGet, "/tasks/"+created.Data.ID, nil))
	if getRecorder.Code != http.StatusOK {
		t.Fatalf("GET /tasks/:id status = %d", getRecorder.Code)
	}

	updateRecorder := httptest.NewRecorder()
	updateBody := bytes.NewBufferString(`{"status":"completed"}`)
	router.ServeHTTP(updateRecorder, httptest.NewRequest(http.MethodPatch, "/tasks/"+created.Data.ID, updateBody))
	if updateRecorder.Code != http.StatusOK {
		t.Fatalf("PATCH /tasks/:id status = %d, body = %s", updateRecorder.Code, updateRecorder.Body.String())
	}

	listRecorder := httptest.NewRecorder()
	router.ServeHTTP(listRecorder, httptest.NewRequest(http.MethodGet, "/tasks?status=completed&page=1&page_size=10", nil))
	if listRecorder.Code != http.StatusOK {
		t.Fatalf("GET /tasks status = %d", listRecorder.Code)
	}

	deleteRecorder := httptest.NewRecorder()
	router.ServeHTTP(deleteRecorder, httptest.NewRequest(http.MethodDelete, "/tasks/"+created.Data.ID, nil))
	if deleteRecorder.Code != http.StatusOK {
		t.Fatalf("DELETE /tasks/:id status = %d", deleteRecorder.Code)
	}
}

func TestTaskHandlerValidationError(t *testing.T) {
	router := NewRouter(usecase.NewTaskService(usecase.NewMemoryTaskRepository()), observability.NewMetrics())

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewBufferString(`{"title":""}`)))
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("POST /tasks status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
}

func TestTaskHandlerNotFoundAndBadPagination(t *testing.T) {
	router := NewRouter(usecase.NewTaskService(usecase.NewMemoryTaskRepository()), observability.NewMetrics())

	missingRecorder := httptest.NewRecorder()
	router.ServeHTTP(missingRecorder, httptest.NewRequest(http.MethodGet, "/tasks/missing", nil))
	if missingRecorder.Code != http.StatusNotFound {
		t.Fatalf("GET missing task status = %d", missingRecorder.Code)
	}

	paginationRecorder := httptest.NewRecorder()
	router.ServeHTTP(paginationRecorder, httptest.NewRequest(http.MethodGet, "/tasks?page=zero", nil))
	if paginationRecorder.Code != http.StatusBadRequest {
		t.Fatalf("GET bad pagination status = %d", paginationRecorder.Code)
	}
}

func TestTaskHandlerRejectsInvalidUpdateJSON(t *testing.T) {
	router := NewRouter(usecase.NewTaskService(usecase.NewMemoryTaskRepository()), observability.NewMetrics())

	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodPatch, "/tasks/missing", bytes.NewBufferString(`{`)))
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("PATCH invalid JSON status = %d", recorder.Code)
	}
}

func TestHealthAndMetrics(t *testing.T) {
	router := NewRouter(usecase.NewTaskService(usecase.NewMemoryTaskRepository()), observability.NewMetrics())

	healthRecorder := httptest.NewRecorder()
	router.ServeHTTP(healthRecorder, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if healthRecorder.Code != http.StatusOK {
		t.Fatalf("GET /healthz status = %d", healthRecorder.Code)
	}

	metricsRecorder := httptest.NewRecorder()
	router.ServeHTTP(metricsRecorder, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if metricsRecorder.Code != http.StatusOK {
		t.Fatalf("GET /metrics status = %d", metricsRecorder.Code)
	}
}

func TestPprofRoutesCanBeEnabled(t *testing.T) {
	router := NewRouterWithOptions(
		usecase.NewTaskService(usecase.NewMemoryTaskRepository()),
		observability.NewMetrics(),
		RouterOptions{EnablePprof: true},
	)

	pprofRecorder := httptest.NewRecorder()
	router.ServeHTTP(pprofRecorder, httptest.NewRequest(http.MethodGet, "/debug/pprof/", nil))
	if pprofRecorder.Code != http.StatusOK {
		t.Fatalf("GET /debug/pprof/ status = %d", pprofRecorder.Code)
	}
}
