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

type mockTechStackSvc struct {
	createFn      func(ctx context.Context, projectID uuid.UUID, input domain.CreateTechStackInput) (*domain.TechStackEntry, error)
	getByIDFn     func(ctx context.Context, id uuid.UUID) (*domain.TechStackEntry, error)
	listFn        func(ctx context.Context, projectID uuid.UUID) ([]*domain.TechStackEntry, error)
	updateFn      func(ctx context.Context, id uuid.UUID, input domain.UpdateTechStackInput) (*domain.TechStackEntry, error)
	deleteFn      func(ctx context.Context, id uuid.UUID) error
	moveFn        func(ctx context.Context, id uuid.UUID, targetIndex int) error
	bulkReorderFn func(ctx context.Context, projectID uuid.UUID, orderedIDs []uuid.UUID) error
}

func (m *mockTechStackSvc) Create(ctx context.Context, projectID uuid.UUID, input domain.CreateTechStackInput) (*domain.TechStackEntry, error) {
	return m.createFn(ctx, projectID, input)
}
func (m *mockTechStackSvc) GetByID(ctx context.Context, id uuid.UUID) (*domain.TechStackEntry, error) {
	return m.getByIDFn(ctx, id)
}
func (m *mockTechStackSvc) ListByProject(ctx context.Context, projectID uuid.UUID) ([]*domain.TechStackEntry, error) {
	return m.listFn(ctx, projectID)
}
func (m *mockTechStackSvc) Update(ctx context.Context, id uuid.UUID, input domain.UpdateTechStackInput) (*domain.TechStackEntry, error) {
	return m.updateFn(ctx, id, input)
}
func (m *mockTechStackSvc) Delete(ctx context.Context, id uuid.UUID) error {
	return m.deleteFn(ctx, id)
}
func (m *mockTechStackSvc) Move(ctx context.Context, id uuid.UUID, targetIndex int) error {
	return m.moveFn(ctx, id, targetIndex)
}
func (m *mockTechStackSvc) BulkReorder(ctx context.Context, projectID uuid.UUID, orderedIDs []uuid.UUID) error {
	return m.bulkReorderFn(ctx, projectID, orderedIDs)
}

func newTechStackRouter(svc *mockTechStackSvc) http.Handler {
	h := handler.NewTechStackHandler(svc)
	r := chi.NewRouter()
	r.Route("/projects/{projectId}/techstack", h.NestedRoutes())
	r.Route("/techstack", h.StandaloneRoutes())
	return r
}

func TestHandleCreateTechStack(t *testing.T) {
	projectID := uuid.New()
	tests := []struct {
		name       string
		body       string
		mockFn     func(*mockTechStackSvc)
		wantStatus int
		wantCode   string
	}{
		{
			name: "happy path",
			body: `{"concern":"HTTP","choice":"chi"}`,
			mockFn: func(m *mockTechStackSvc) {
				m.createFn = func(_ context.Context, _ uuid.UUID, input domain.CreateTechStackInput) (*domain.TechStackEntry, error) {
					return &domain.TechStackEntry{Concern: input.Concern, Choice: input.Choice}, nil
				}
			},
			wantStatus: http.StatusCreated,
		},
		{
			name:       "bad JSON",
			body:       `{bad}`,
			mockFn:     func(_ *mockTechStackSvc) {},
			wantStatus: http.StatusBadRequest,
			wantCode:   "BAD_REQUEST",
		},
		{
			name:       "missing required fields",
			body:       `{}`,
			mockFn:     func(_ *mockTechStackSvc) {},
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   "UNPROCESSABLE_ENTITY",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := &mockTechStackSvc{}
			tc.mockFn(svc)
			router := newTechStackRouter(svc)
			req := httptest.NewRequest(http.MethodPost, "/projects/"+projectID.String()+"/techstack/", strings.NewReader(tc.body))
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

func TestHandleGetTechStack(t *testing.T) {
	id := uuid.New()
	svc := &mockTechStackSvc{
		getByIDFn: func(_ context.Context, _ uuid.UUID) (*domain.TechStackEntry, error) {
			return &domain.TechStackEntry{ID: id}, nil
		},
	}
	router := newTechStackRouter(svc)
	req := httptest.NewRequest(http.MethodGet, "/techstack/"+id.String(), nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestHandleGetTechStack_NotFound(t *testing.T) {
	id := uuid.New()
	svc := &mockTechStackSvc{
		getByIDFn: func(_ context.Context, _ uuid.UUID) (*domain.TechStackEntry, error) {
			return nil, service.ErrNotFound
		},
	}
	router := newTechStackRouter(svc)
	req := httptest.NewRequest(http.MethodGet, "/techstack/"+id.String(), nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusNotFound, w.Code)
}
