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

type mockDecisionSvc struct {
	createFn  func(ctx context.Context, projectID uuid.UUID, input domain.CreateDecisionInput) (*domain.Decision, error)
	getByIDFn func(ctx context.Context, id uuid.UUID) (*domain.Decision, error)
	listFn    func(ctx context.Context, projectID uuid.UUID, status *domain.DecisionStatus) ([]*domain.Decision, error)
	updateFn  func(ctx context.Context, id uuid.UUID, input domain.CreateDecisionInput) (*domain.Decision, error)
	deleteFn  func(ctx context.Context, id uuid.UUID) error
	resolveFn func(ctx context.Context, id uuid.UUID, outcome, rationale string) (*domain.Decision, error)
	deferFn   func(ctx context.Context, id uuid.UUID) (*domain.Decision, error)
	reopenFn  func(ctx context.Context, id uuid.UUID) (*domain.Decision, error)
}

func (m *mockDecisionSvc) Create(ctx context.Context, projectID uuid.UUID, input domain.CreateDecisionInput) (*domain.Decision, error) {
	return m.createFn(ctx, projectID, input)
}
func (m *mockDecisionSvc) GetByID(ctx context.Context, id uuid.UUID) (*domain.Decision, error) {
	return m.getByIDFn(ctx, id)
}
func (m *mockDecisionSvc) ListByProject(ctx context.Context, projectID uuid.UUID, status *domain.DecisionStatus) ([]*domain.Decision, error) {
	return m.listFn(ctx, projectID, status)
}
func (m *mockDecisionSvc) Update(ctx context.Context, id uuid.UUID, input domain.CreateDecisionInput) (*domain.Decision, error) {
	return m.updateFn(ctx, id, input)
}
func (m *mockDecisionSvc) Delete(ctx context.Context, id uuid.UUID) error {
	return m.deleteFn(ctx, id)
}
func (m *mockDecisionSvc) Resolve(ctx context.Context, id uuid.UUID, outcome, rationale string) (*domain.Decision, error) {
	return m.resolveFn(ctx, id, outcome, rationale)
}
func (m *mockDecisionSvc) Defer(ctx context.Context, id uuid.UUID) (*domain.Decision, error) {
	return m.deferFn(ctx, id)
}
func (m *mockDecisionSvc) Reopen(ctx context.Context, id uuid.UUID) (*domain.Decision, error) {
	return m.reopenFn(ctx, id)
}

func newDecisionRouter(svc *mockDecisionSvc) http.Handler {
	h := handler.NewDecisionHandler(svc)
	r := chi.NewRouter()
	r.Route("/projects/{projectId}/decisions", h.NestedRoutes())
	r.Route("/decisions", h.StandaloneRoutes())
	return r
}

func TestHandleCreateDecision(t *testing.T) {
	projectID := uuid.New()
	tests := []struct {
		name       string
		body       string
		mockFn     func(*mockDecisionSvc)
		wantStatus int
		wantCode   string
	}{
		{
			name: "happy path",
			body: `{"title":"Use chi"}`,
			mockFn: func(m *mockDecisionSvc) {
				m.createFn = func(_ context.Context, _ uuid.UUID, input domain.CreateDecisionInput) (*domain.Decision, error) {
					return &domain.Decision{Title: input.Title}, nil
				}
			},
			wantStatus: http.StatusCreated,
		},
		{
			name:       "bad JSON",
			body:       `{bad}`,
			mockFn:     func(_ *mockDecisionSvc) {},
			wantStatus: http.StatusBadRequest,
			wantCode:   "BAD_REQUEST",
		},
		{
			name:       "missing title",
			body:       `{}`,
			mockFn:     func(_ *mockDecisionSvc) {},
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   "UNPROCESSABLE_ENTITY",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := &mockDecisionSvc{}
			tc.mockFn(svc)
			router := newDecisionRouter(svc)
			req := httptest.NewRequest(http.MethodPost, "/projects/"+projectID.String()+"/decisions/", strings.NewReader(tc.body))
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

func TestHandleResolveDecision(t *testing.T) {
	id := uuid.New()
	tests := []struct {
		name       string
		body       string
		mockFn     func(*mockDecisionSvc)
		wantStatus int
		wantCode   string
	}{
		{
			name: "happy path",
			body: `{"outcome":"Use chi","rationale":"lightweight"}`,
			mockFn: func(m *mockDecisionSvc) {
				m.resolveFn = func(_ context.Context, _ uuid.UUID, outcome, _ string) (*domain.Decision, error) {
					return &domain.Decision{Outcome: &outcome}, nil
				}
			},
			wantStatus: http.StatusOK,
		},
		{
			name:       "missing outcome",
			body:       `{}`,
			mockFn:     func(_ *mockDecisionSvc) {},
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   "UNPROCESSABLE_ENTITY",
		},
		{
			name: "invalid status transition",
			body: `{"outcome":"Use chi"}`,
			mockFn: func(m *mockDecisionSvc) {
				m.resolveFn = func(_ context.Context, _ uuid.UUID, _, _ string) (*domain.Decision, error) {
					return nil, service.ErrInvalidStatus
				}
			},
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   "UNPROCESSABLE_ENTITY",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := &mockDecisionSvc{}
			tc.mockFn(svc)
			router := newDecisionRouter(svc)
			req := httptest.NewRequest(http.MethodPatch, "/decisions/"+id.String()+"/resolve", strings.NewReader(tc.body))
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

func TestHandleDeferDecision(t *testing.T) {
	id := uuid.New()
	svc := &mockDecisionSvc{
		deferFn: func(_ context.Context, _ uuid.UUID) (*domain.Decision, error) {
			st := domain.DecisionStatusDeferred
			return &domain.Decision{Status: st}, nil
		},
	}
	router := newDecisionRouter(svc)
	req := httptest.NewRequest(http.MethodPatch, "/decisions/"+id.String()+"/defer", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestHandleReopenDecision(t *testing.T) {
	id := uuid.New()
	svc := &mockDecisionSvc{
		reopenFn: func(_ context.Context, _ uuid.UUID) (*domain.Decision, error) {
			return &domain.Decision{Status: domain.DecisionStatusOpen}, nil
		},
	}
	router := newDecisionRouter(svc)
	req := httptest.NewRequest(http.MethodPatch, "/decisions/"+id.String()+"/reopen", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
}
