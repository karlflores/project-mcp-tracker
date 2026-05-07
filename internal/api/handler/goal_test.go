package handler_test

import (
	"context"
	"encoding/json"
	"errors"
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

type mockGoalSvc struct {
	createFn       func(ctx context.Context, projectID uuid.UUID, input domain.CreateGoalInput) (*domain.ProjectGoal, error)
	getByIDFn      func(ctx context.Context, projectID, id uuid.UUID) (*domain.ProjectGoal, error)
	listFn         func(ctx context.Context, projectID uuid.UUID) ([]*domain.ProjectGoal, error)
	updateFn       func(ctx context.Context, id uuid.UUID, input domain.UpdateGoalInput) (*domain.ProjectGoal, error)
	deleteFn       func(ctx context.Context, id uuid.UUID) error
	markAchievedFn func(ctx context.Context, id uuid.UUID, achieved bool) (*domain.ProjectGoal, error)
	moveFn         func(ctx context.Context, id uuid.UUID, targetIndex int) error
	bulkReorderFn  func(ctx context.Context, projectID uuid.UUID, orderedIDs []uuid.UUID) error
}

func (m *mockGoalSvc) Create(ctx context.Context, projectID uuid.UUID, input domain.CreateGoalInput) (*domain.ProjectGoal, error) {
	return m.createFn(ctx, projectID, input)
}
func (m *mockGoalSvc) GetByID(ctx context.Context, projectID, id uuid.UUID) (*domain.ProjectGoal, error) {
	return m.getByIDFn(ctx, projectID, id)
}
func (m *mockGoalSvc) ListByProject(ctx context.Context, projectID uuid.UUID) ([]*domain.ProjectGoal, error) {
	return m.listFn(ctx, projectID)
}
func (m *mockGoalSvc) Update(ctx context.Context, id uuid.UUID, input domain.UpdateGoalInput) (*domain.ProjectGoal, error) {
	return m.updateFn(ctx, id, input)
}
func (m *mockGoalSvc) Delete(ctx context.Context, id uuid.UUID) error {
	return m.deleteFn(ctx, id)
}
func (m *mockGoalSvc) MarkAchieved(ctx context.Context, id uuid.UUID, achieved bool) (*domain.ProjectGoal, error) {
	return m.markAchievedFn(ctx, id, achieved)
}
func (m *mockGoalSvc) Move(ctx context.Context, id uuid.UUID, targetIndex int) error {
	return m.moveFn(ctx, id, targetIndex)
}
func (m *mockGoalSvc) BulkReorder(ctx context.Context, projectID uuid.UUID, orderedIDs []uuid.UUID) error {
	return m.bulkReorderFn(ctx, projectID, orderedIDs)
}

func newGoalRouter(svc *mockGoalSvc) http.Handler {
	h := handler.NewGoalHandler(svc)
	r := chi.NewRouter()
	r.Route("/projects/{projectId}/goals", h.NestedRoutes())
	r.Route("/goals", h.StandaloneRoutes())
	return r
}

func TestHandleCreateGoal(t *testing.T) {
	projectID := uuid.New()
	tests := []struct {
		name       string
		body       string
		mockFn     func(*mockGoalSvc)
		wantStatus int
		wantCode   string
	}{
		{
			name: "happy path",
			body: `{"description":"Goal 1"}`,
			mockFn: func(m *mockGoalSvc) {
				m.createFn = func(_ context.Context, _ uuid.UUID, input domain.CreateGoalInput) (*domain.ProjectGoal, error) {
					return &domain.ProjectGoal{Description: input.Description}, nil
				}
			},
			wantStatus: http.StatusCreated,
		},
		{
			name:       "bad JSON",
			body:       `{bad}`,
			mockFn:     func(_ *mockGoalSvc) {},
			wantStatus: http.StatusBadRequest,
			wantCode:   "BAD_REQUEST",
		},
		{
			name:       "missing description",
			body:       `{}`,
			mockFn:     func(_ *mockGoalSvc) {},
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   "UNPROCESSABLE_ENTITY",
		},
		{
			name: "service error",
			body: `{"description":"Goal"}`,
			mockFn: func(m *mockGoalSvc) {
				m.createFn = func(_ context.Context, _ uuid.UUID, _ domain.CreateGoalInput) (*domain.ProjectGoal, error) {
					return nil, errors.New("db error")
				}
			},
			wantStatus: http.StatusInternalServerError,
			wantCode:   "INTERNAL_ERROR",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := &mockGoalSvc{}
			tc.mockFn(svc)
			router := newGoalRouter(svc)
			req := httptest.NewRequest(http.MethodPost, "/projects/"+projectID.String()+"/goals/", strings.NewReader(tc.body))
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

func TestHandleGetGoal(t *testing.T) {
	goalID := uuid.New()
	tests := []struct {
		name       string
		id         string
		mockFn     func(*mockGoalSvc)
		wantStatus int
		wantCode   string
	}{
		{
			name: "happy path",
			id:   goalID.String(),
			mockFn: func(m *mockGoalSvc) {
				m.getByIDFn = func(_ context.Context, _, _ uuid.UUID) (*domain.ProjectGoal, error) {
					return &domain.ProjectGoal{ID: goalID}, nil
				}
			},
			wantStatus: http.StatusOK,
		},
		{
			name:       "invalid uuid",
			id:         "not-a-uuid",
			mockFn:     func(_ *mockGoalSvc) {},
			wantStatus: http.StatusBadRequest,
			wantCode:   "BAD_REQUEST",
		},
		{
			name: "not found",
			id:   goalID.String(),
			mockFn: func(m *mockGoalSvc) {
				m.getByIDFn = func(_ context.Context, _, _ uuid.UUID) (*domain.ProjectGoal, error) {
					return nil, service.ErrNotFound
				}
			},
			wantStatus: http.StatusNotFound,
			wantCode:   "NOT_FOUND",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := &mockGoalSvc{}
			tc.mockFn(svc)
			router := newGoalRouter(svc)
			req := httptest.NewRequest(http.MethodGet, "/goals/"+tc.id, nil)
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

func TestHandleMarkGoalAchieved(t *testing.T) {
	goalID := uuid.New()
	svc := &mockGoalSvc{
		markAchievedFn: func(_ context.Context, id uuid.UUID, achieved bool) (*domain.ProjectGoal, error) {
			return &domain.ProjectGoal{ID: id, Achieved: achieved}, nil
		},
	}
	router := newGoalRouter(svc)
	req := httptest.NewRequest(http.MethodPatch, "/goals/"+goalID.String()+"/achieved", strings.NewReader(`{"achieved":true}`))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
}
