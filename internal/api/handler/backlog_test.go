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

type mockBacklogSvc struct {
	addFn          func(ctx context.Context, projectID uuid.UUID, input domain.CreateBacklogInput) (*domain.BacklogItem, error)
	getByIDFn      func(ctx context.Context, id uuid.UUID) (*domain.BacklogItem, error)
	listFn         func(ctx context.Context, projectID uuid.UUID, status *domain.BacklogStatus, btype *domain.BacklogType, priority *domain.Priority, limit, offset int) ([]*domain.BacklogItem, error)
	updateFn       func(ctx context.Context, id uuid.UUID, input domain.UpdateBacklogInput) (*domain.BacklogItem, error)
	deleteFn       func(ctx context.Context, id uuid.UUID) error
	updateStatusFn func(ctx context.Context, id uuid.UUID, status domain.BacklogStatus) (*domain.BacklogItem, error)
	promoteFn      func(ctx context.Context, id uuid.UUID) (*domain.Feature, error)
}

func (m *mockBacklogSvc) Add(ctx context.Context, projectID uuid.UUID, input domain.CreateBacklogInput) (*domain.BacklogItem, error) {
	return m.addFn(ctx, projectID, input)
}
func (m *mockBacklogSvc) GetByID(ctx context.Context, id uuid.UUID) (*domain.BacklogItem, error) {
	return m.getByIDFn(ctx, id)
}
func (m *mockBacklogSvc) ListByProject(ctx context.Context, projectID uuid.UUID, status *domain.BacklogStatus, btype *domain.BacklogType, priority *domain.Priority, limit, offset int) ([]*domain.BacklogItem, error) {
	return m.listFn(ctx, projectID, status, btype, priority, limit, offset)
}
func (m *mockBacklogSvc) Update(ctx context.Context, id uuid.UUID, input domain.UpdateBacklogInput) (*domain.BacklogItem, error) {
	return m.updateFn(ctx, id, input)
}
func (m *mockBacklogSvc) Delete(ctx context.Context, id uuid.UUID) error {
	return m.deleteFn(ctx, id)
}
func (m *mockBacklogSvc) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.BacklogStatus) (*domain.BacklogItem, error) {
	return m.updateStatusFn(ctx, id, status)
}
func (m *mockBacklogSvc) Promote(ctx context.Context, id uuid.UUID) (*domain.Feature, error) {
	return m.promoteFn(ctx, id)
}

func newBacklogRouter(svc *mockBacklogSvc) http.Handler {
	h := handler.NewBacklogHandler(svc)
	r := chi.NewRouter()
	r.Route("/projects/{projectId}/backlog", h.NestedRoutes())
	r.Route("/backlog", h.StandaloneRoutes())
	return r
}

func TestHandleAddBacklog(t *testing.T) {
	projectID := uuid.New()
	tests := []struct {
		name       string
		body       string
		mockFn     func(*mockBacklogSvc)
		wantStatus int
		wantCode   string
	}{
		{
			name: "happy path",
			body: `{"title":"Fix login bug"}`,
			mockFn: func(m *mockBacklogSvc) {
				m.addFn = func(_ context.Context, _ uuid.UUID, input domain.CreateBacklogInput) (*domain.BacklogItem, error) {
					return &domain.BacklogItem{Title: input.Title}, nil
				}
			},
			wantStatus: http.StatusCreated,
		},
		{
			name:       "bad JSON",
			body:       `{bad}`,
			mockFn:     func(_ *mockBacklogSvc) {},
			wantStatus: http.StatusBadRequest,
			wantCode:   "BAD_REQUEST",
		},
		{
			name:       "missing title",
			body:       `{}`,
			mockFn:     func(_ *mockBacklogSvc) {},
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   "UNPROCESSABLE_ENTITY",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := &mockBacklogSvc{}
			tc.mockFn(svc)
			router := newBacklogRouter(svc)
			req := httptest.NewRequest(http.MethodPost, "/projects/"+projectID.String()+"/backlog/", strings.NewReader(tc.body))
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

func TestHandleGetBacklog_NotFound(t *testing.T) {
	id := uuid.New()
	svc := &mockBacklogSvc{
		getByIDFn: func(_ context.Context, _ uuid.UUID) (*domain.BacklogItem, error) {
			return nil, service.ErrNotFound
		},
	}
	router := newBacklogRouter(svc)
	req := httptest.NewRequest(http.MethodGet, "/backlog/"+id.String(), nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestHandlePromoteBacklog(t *testing.T) {
	id := uuid.New()
	svc := &mockBacklogSvc{
		promoteFn: func(_ context.Context, _ uuid.UUID) (*domain.Feature, error) {
			return &domain.Feature{Name: "Auth feature"}, nil
		},
	}
	router := newBacklogRouter(svc)
	req := httptest.NewRequest(http.MethodPost, "/backlog/"+id.String()+"/promote", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusCreated, w.Code)
}

func TestHandleBacklogList_WithFilters(t *testing.T) {
	projectID := uuid.New()
	svc := &mockBacklogSvc{
		listFn: func(_ context.Context, _ uuid.UUID, status *domain.BacklogStatus, _ *domain.BacklogType, _ *domain.Priority, _, _ int) ([]*domain.BacklogItem, error) {
			assert.NotNil(t, status)
			assert.Equal(t, domain.BacklogStatusOpen, *status)
			return []*domain.BacklogItem{}, nil
		},
	}
	router := newBacklogRouter(svc)
	req := httptest.NewRequest(http.MethodGet, "/projects/"+projectID.String()+"/backlog/?status=open", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
}
