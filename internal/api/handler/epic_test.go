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

type mockEpicSvc struct {
	createFn       func(ctx context.Context, projectID uuid.UUID, input domain.CreateEpicInput) (*domain.Epic, error)
	getByIDFn      func(ctx context.Context, id uuid.UUID) (*domain.Epic, error)
	listFn         func(ctx context.Context, projectID uuid.UUID) ([]*domain.Epic, error)
	updateFn       func(ctx context.Context, id uuid.UUID, input domain.UpdateEpicInput) (*domain.Epic, error)
	deleteFn       func(ctx context.Context, id uuid.UUID) error
	updateStatusFn func(ctx context.Context, id uuid.UUID, status domain.EpicStatus) (*domain.Epic, error)
	moveFn         func(ctx context.Context, id uuid.UUID, targetIndex int) error
	bulkReorderFn  func(ctx context.Context, projectID uuid.UUID, orderedIDs []uuid.UUID) error
}

func (m *mockEpicSvc) Create(ctx context.Context, projectID uuid.UUID, input domain.CreateEpicInput) (*domain.Epic, error) {
	return m.createFn(ctx, projectID, input)
}
func (m *mockEpicSvc) GetByID(ctx context.Context, id uuid.UUID) (*domain.Epic, error) {
	return m.getByIDFn(ctx, id)
}
func (m *mockEpicSvc) ListByProject(ctx context.Context, projectID uuid.UUID) ([]*domain.Epic, error) {
	return m.listFn(ctx, projectID)
}
func (m *mockEpicSvc) Update(ctx context.Context, id uuid.UUID, input domain.UpdateEpicInput) (*domain.Epic, error) {
	return m.updateFn(ctx, id, input)
}
func (m *mockEpicSvc) Delete(ctx context.Context, id uuid.UUID) error {
	return m.deleteFn(ctx, id)
}
func (m *mockEpicSvc) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.EpicStatus) (*domain.Epic, error) {
	if m.updateStatusFn != nil {
		return m.updateStatusFn(ctx, id, status)
	}
	return nil, nil
}
func (m *mockEpicSvc) Move(ctx context.Context, id uuid.UUID, targetIndex int) error {
	return m.moveFn(ctx, id, targetIndex)
}
func (m *mockEpicSvc) BulkReorder(ctx context.Context, projectID uuid.UUID, orderedIDs []uuid.UUID) error {
	return m.bulkReorderFn(ctx, projectID, orderedIDs)
}

func newEpicRouter(svc *mockEpicSvc) http.Handler {
	h := handler.NewEpicHandler(svc)
	r := chi.NewRouter()
	r.Route("/projects/{projectId}/epics", h.NestedRoutes())
	r.Route("/epics", h.StandaloneRoutes())
	return r
}

func TestHandleCreateEpic(t *testing.T) {
	projectID := uuid.New()
	tests := []struct {
		name       string
		body       string
		mockFn     func(*mockEpicSvc)
		wantStatus int
		wantCode   string
	}{
		{
			name: "happy path",
			body: `{"name":"Epic 1"}`,
			mockFn: func(m *mockEpicSvc) {
				m.createFn = func(_ context.Context, _ uuid.UUID, input domain.CreateEpicInput) (*domain.Epic, error) {
					return &domain.Epic{Name: input.Name}, nil
				}
			},
			wantStatus: http.StatusCreated,
		},
		{
			name:       "bad JSON",
			body:       `{bad}`,
			mockFn:     func(_ *mockEpicSvc) {},
			wantStatus: http.StatusBadRequest,
			wantCode:   "BAD_REQUEST",
		},
		{
			name:       "missing name",
			body:       `{}`,
			mockFn:     func(_ *mockEpicSvc) {},
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   "UNPROCESSABLE_ENTITY",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := &mockEpicSvc{}
			tc.mockFn(svc)
			router := newEpicRouter(svc)
			req := httptest.NewRequest(http.MethodPost, "/projects/"+projectID.String()+"/epics/", strings.NewReader(tc.body))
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

func TestHandleGetEpic_NotFound(t *testing.T) {
	id := uuid.New()
	svc := &mockEpicSvc{
		getByIDFn: func(_ context.Context, _ uuid.UUID) (*domain.Epic, error) {
			return nil, service.ErrNotFound
		},
	}
	router := newEpicRouter(svc)
	req := httptest.NewRequest(http.MethodGet, "/epics/"+id.String(), nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestHandleDeleteEpic(t *testing.T) {
	id := uuid.New()
	svc := &mockEpicSvc{
		deleteFn: func(_ context.Context, _ uuid.UUID) error { return nil },
	}
	router := newEpicRouter(svc)
	req := httptest.NewRequest(http.MethodDelete, "/epics/"+id.String(), nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusNoContent, w.Code)
}

func TestHandleUpdateEpicStatus(t *testing.T) {
	id := uuid.New()

	tests := []struct {
		name       string
		body       string
		mockFn     func(*mockEpicSvc)
		wantStatus int
		wantCode   string
	}{
		{
			name: "happy path",
			body: `{"status":"in_progress"}`,
			mockFn: func(m *mockEpicSvc) {
				m.updateStatusFn = func(_ context.Context, _ uuid.UUID, status domain.EpicStatus) (*domain.Epic, error) {
					return &domain.Epic{ID: id, Status: status}, nil
				}
			},
			wantStatus: http.StatusOK,
		},
		{
			name:       "missing status",
			body:       `{}`,
			mockFn:     func(_ *mockEpicSvc) {},
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   "UNPROCESSABLE_ENTITY",
		},
		{
			name:       "bad JSON",
			body:       `{bad}`,
			mockFn:     func(_ *mockEpicSvc) {},
			wantStatus: http.StatusBadRequest,
			wantCode:   "BAD_REQUEST",
		},
		{
			name: "invalid status",
			body: `{"status":"bogus"}`,
			mockFn: func(m *mockEpicSvc) {
				m.updateStatusFn = func(_ context.Context, _ uuid.UUID, _ domain.EpicStatus) (*domain.Epic, error) {
					return nil, service.ErrInvalidStatus
				}
			},
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   "UNPROCESSABLE_ENTITY",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := &mockEpicSvc{}
			tc.mockFn(svc)
			router := newEpicRouter(svc)
			req := httptest.NewRequest(http.MethodPatch, "/epics/"+id.String()+"/status", strings.NewReader(tc.body))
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
