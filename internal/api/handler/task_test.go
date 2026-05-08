package handler_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/karlf/project-mcp-tracker/internal/api/handler"
	"github.com/karlf/project-mcp-tracker/internal/domain"
	"github.com/karlf/project-mcp-tracker/internal/service"
)

type mockTaskSvc struct {
	createFn             func(ctx context.Context, featureID uuid.UUID, input domain.CreateTaskInput) (*domain.Task, error)
	getByIDFn            func(ctx context.Context, id uuid.UUID) (*domain.Task, error)
	listFn               func(ctx context.Context, featureID uuid.UUID) ([]*domain.Task, error)
	updateFn             func(ctx context.Context, id uuid.UUID, input domain.UpdateTaskInput) (*domain.Task, error)
	deleteFn             func(ctx context.Context, id uuid.UUID) error
	updateStatusFn       func(ctx context.Context, id uuid.UUID, status domain.TaskStatus) (*domain.Task, error)
	bulkUpdateStatusFn   func(ctx context.Context, ids []uuid.UUID, status domain.TaskStatus) ([]*domain.Task, error)
	moveFn               func(ctx context.Context, id uuid.UUID, featureID uuid.UUID, targetIndex int) error
	bulkReorderFn        func(ctx context.Context, featureID uuid.UUID, orderedIDs []uuid.UUID) error
}

func (m *mockTaskSvc) Create(ctx context.Context, featureID uuid.UUID, input domain.CreateTaskInput) (*domain.Task, error) {
	return m.createFn(ctx, featureID, input)
}
func (m *mockTaskSvc) GetByID(ctx context.Context, id uuid.UUID) (*domain.Task, error) {
	return m.getByIDFn(ctx, id)
}
func (m *mockTaskSvc) ListByFeature(ctx context.Context, featureID uuid.UUID) ([]*domain.Task, error) {
	return m.listFn(ctx, featureID)
}
func (m *mockTaskSvc) Update(ctx context.Context, id uuid.UUID, input domain.UpdateTaskInput) (*domain.Task, error) {
	return m.updateFn(ctx, id, input)
}
func (m *mockTaskSvc) Delete(ctx context.Context, id uuid.UUID) error {
	return m.deleteFn(ctx, id)
}
func (m *mockTaskSvc) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.TaskStatus) (*domain.Task, error) {
	return m.updateStatusFn(ctx, id, status)
}
func (m *mockTaskSvc) BulkUpdateStatus(ctx context.Context, ids []uuid.UUID, status domain.TaskStatus) ([]*domain.Task, error) {
	if m.bulkUpdateStatusFn != nil {
		return m.bulkUpdateStatusFn(ctx, ids, status)
	}
	return nil, nil
}
func (m *mockTaskSvc) Move(ctx context.Context, id uuid.UUID, featureID uuid.UUID, targetIndex int) error {
	return m.moveFn(ctx, id, featureID, targetIndex)
}
func (m *mockTaskSvc) BulkReorder(ctx context.Context, featureID uuid.UUID, orderedIDs []uuid.UUID) error {
	return m.bulkReorderFn(ctx, featureID, orderedIDs)
}
func (m *mockTaskSvc) Search(ctx context.Context, projectID *uuid.UUID, query string, limit, offset int) ([]*domain.TaskSearchResult, error) {
	return nil, nil
}

func newTaskRouter(svc *mockTaskSvc) http.Handler {
	h := handler.NewTaskHandler(svc)
	r := chi.NewRouter()
	r.Route("/features/{featureId}/tasks", h.NestedRoutes())
	r.Route("/tasks", h.StandaloneRoutes())
	return r
}

func TestHandleCreateTask(t *testing.T) {
	featureID := uuid.New()
	tests := []struct {
		name       string
		body       string
		mockFn     func(*mockTaskSvc)
		wantStatus int
		wantCode   string
	}{
		{
			name: "happy path",
			body: `{"name":"Write unit tests"}`,
			mockFn: func(m *mockTaskSvc) {
				m.createFn = func(_ context.Context, _ uuid.UUID, input domain.CreateTaskInput) (*domain.Task, error) {
					return &domain.Task{Name: input.Name}, nil
				}
			},
			wantStatus: http.StatusCreated,
		},
		{
			name:       "bad JSON",
			body:       `{bad}`,
			mockFn:     func(_ *mockTaskSvc) {},
			wantStatus: http.StatusBadRequest,
			wantCode:   "BAD_REQUEST",
		},
		{
			name:       "missing name",
			body:       `{}`,
			mockFn:     func(_ *mockTaskSvc) {},
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   "UNPROCESSABLE_ENTITY",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := &mockTaskSvc{}
			tc.mockFn(svc)
			router := newTaskRouter(svc)
			req := httptest.NewRequest(http.MethodPost, "/features/"+featureID.String()+"/tasks/", strings.NewReader(tc.body))
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			assert.Equal(t, tc.wantStatus, w.Code)
			if tc.wantCode != "" {
				var env map[string]any
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &env))
				errObj, _ := env["error"].(map[string]any)
				assert.Equal(t, tc.wantCode, errObj["code"])
			}
		})
	}
}

func TestHandleGetTask_NotFound(t *testing.T) {
	id := uuid.New()
	svc := &mockTaskSvc{
		getByIDFn: func(_ context.Context, _ uuid.UUID) (*domain.Task, error) {
			return nil, service.ErrNotFound
		},
	}
	router := newTaskRouter(svc)
	req := httptest.NewRequest(http.MethodGet, "/tasks/"+id.String(), nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestHandleUpdateTaskStatus(t *testing.T) {
	id := uuid.New()
	svc := &mockTaskSvc{
		updateStatusFn: func(_ context.Context, _ uuid.UUID, status domain.TaskStatus) (*domain.Task, error) {
			return &domain.Task{Status: status}, nil
		},
	}
	router := newTaskRouter(svc)
	req := httptest.NewRequest(http.MethodPatch, "/tasks/"+id.String()+"/status", strings.NewReader(`{"status":"completed"}`))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	var env map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &env))
	data := env["data"].(map[string]any)
	assert.Equal(t, "completed", data["status"])
}

func TestHandleBulkUpdateTaskStatus(t *testing.T) {
	id1, id2 := uuid.New(), uuid.New()

	tests := []struct {
		name       string
		body       string
		mockFn     func(*mockTaskSvc)
		wantStatus int
		wantCode   string
	}{
		{
			name: "happy path",
			body: `{"ids":["` + id1.String() + `","` + id2.String() + `"],"status":"completed"}`,
			mockFn: func(m *mockTaskSvc) {
				m.bulkUpdateStatusFn = func(_ context.Context, ids []uuid.UUID, status domain.TaskStatus) ([]*domain.Task, error) {
					tasks := make([]*domain.Task, len(ids))
					for i, id := range ids {
						tasks[i] = &domain.Task{ID: id, Status: status}
					}
					return tasks, nil
				}
			},
			wantStatus: http.StatusOK,
		},
		{
			name:       "missing status",
			body:       `{"ids":["` + id1.String() + `"]}`,
			mockFn:     func(_ *mockTaskSvc) {},
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   "UNPROCESSABLE_ENTITY",
		},
		{
			name:       "bad JSON",
			body:       `{bad}`,
			mockFn:     func(_ *mockTaskSvc) {},
			wantStatus: http.StatusBadRequest,
			wantCode:   "BAD_REQUEST",
		},
		{
			name: "invalid status",
			body: `{"ids":["` + id1.String() + `"],"status":"bogus"}`,
			mockFn: func(m *mockTaskSvc) {
				m.bulkUpdateStatusFn = func(_ context.Context, _ []uuid.UUID, _ domain.TaskStatus) ([]*domain.Task, error) {
					return nil, service.ErrInvalidStatus
				}
			},
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   "UNPROCESSABLE_ENTITY",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := &mockTaskSvc{}
			tc.mockFn(svc)
			router := newTaskRouter(svc)
			req := httptest.NewRequest(http.MethodPatch, "/tasks/status", strings.NewReader(tc.body))
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			assert.Equal(t, tc.wantStatus, w.Code)
			if tc.wantCode != "" {
				var env map[string]any
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &env))
				errObj, _ := env["error"].(map[string]any)
				assert.Equal(t, tc.wantCode, errObj["code"])
			}
		})
	}
}
