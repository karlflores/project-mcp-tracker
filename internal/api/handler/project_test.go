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

// --- mocks ---

type mockProjectSvc struct {
	createFn       func(ctx context.Context, input domain.CreateProjectInput) (*domain.Project, error)
	getByIDFn      func(ctx context.Context, id uuid.UUID) (*domain.Project, error)
	listFn         func(ctx context.Context, status *domain.ProjectStatus, limit, offset int) ([]*domain.Project, error)
	updateFn       func(ctx context.Context, id uuid.UUID, input domain.UpdateProjectInput) (*domain.Project, error)
	deleteFn       func(ctx context.Context, id uuid.UUID) error
	updateStatusFn func(ctx context.Context, id uuid.UUID, status domain.ProjectStatus) (*domain.Project, error)
	setWorkingBrFn func(ctx context.Context, id uuid.UUID, branch *string) (*domain.Project, error)
}

func (m *mockProjectSvc) Create(ctx context.Context, input domain.CreateProjectInput) (*domain.Project, error) {
	return m.createFn(ctx, input)
}
func (m *mockProjectSvc) GetByID(ctx context.Context, id uuid.UUID) (*domain.Project, error) {
	return m.getByIDFn(ctx, id)
}
func (m *mockProjectSvc) List(ctx context.Context, status *domain.ProjectStatus, limit, offset int) ([]*domain.Project, error) {
	return m.listFn(ctx, status, limit, offset)
}
func (m *mockProjectSvc) Update(ctx context.Context, id uuid.UUID, input domain.UpdateProjectInput) (*domain.Project, error) {
	return m.updateFn(ctx, id, input)
}
func (m *mockProjectSvc) Delete(ctx context.Context, id uuid.UUID) error {
	return m.deleteFn(ctx, id)
}
func (m *mockProjectSvc) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.ProjectStatus) (*domain.Project, error) {
	return m.updateStatusFn(ctx, id, status)
}
func (m *mockProjectSvc) SetWorkingBranch(ctx context.Context, id uuid.UUID, branch *string) (*domain.Project, error) {
	return m.setWorkingBrFn(ctx, id, branch)
}

type mockRoadmapSvc struct {
	getRoadmapFn func(ctx context.Context, projectID uuid.UUID) (*service.RoadmapView, error)
}

func (m *mockRoadmapSvc) GetRoadmap(ctx context.Context, projectID uuid.UUID) (*service.RoadmapView, error) {
	return m.getRoadmapFn(ctx, projectID)
}

type mockExportSvc struct {
	exportFn func(ctx context.Context, projectID uuid.UUID) (string, error)
}

func (m *mockExportSvc) ExportProject(ctx context.Context, projectID uuid.UUID) (string, error) {
	return m.exportFn(ctx, projectID)
}

func newProjectHandlerRouter(psvc *mockProjectSvc, rsvc *mockRoadmapSvc, esvc *mockExportSvc) http.Handler {
	h := handler.NewProjectHandler(psvc, rsvc, esvc)
	r := chi.NewRouter()
	r.Route("/projects", h.Routes())
	return r
}

// --- tests ---

func TestHandleCreateProject(t *testing.T) {
	projectID := uuid.New()
	tests := []struct {
		name       string
		body       string
		mockFn     func(*mockProjectSvc)
		wantStatus int
		wantCode   string
	}{
		{
			name: "happy path",
			body: `{"name":"My Project"}`,
			mockFn: func(m *mockProjectSvc) {
				m.createFn = func(_ context.Context, input domain.CreateProjectInput) (*domain.Project, error) {
					return &domain.Project{ID: projectID, Name: input.Name}, nil
				}
			},
			wantStatus: http.StatusCreated,
		},
		{
			name:       "bad JSON",
			body:       `{bad}`,
			mockFn:     func(_ *mockProjectSvc) {},
			wantStatus: http.StatusBadRequest,
			wantCode:   "BAD_REQUEST",
		},
		{
			name:       "missing required field",
			body:       `{}`,
			mockFn:     func(_ *mockProjectSvc) {},
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   "UNPROCESSABLE_ENTITY",
		},
		{
			name: "service error",
			body: `{"name":"X"}`,
			mockFn: func(m *mockProjectSvc) {
				m.createFn = func(_ context.Context, _ domain.CreateProjectInput) (*domain.Project, error) {
					return nil, errors.New("db error")
				}
			},
			wantStatus: http.StatusInternalServerError,
			wantCode:   "INTERNAL_ERROR",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := &mockProjectSvc{}
			tc.mockFn(svc)
			router := newProjectHandlerRouter(svc, &mockRoadmapSvc{}, &mockExportSvc{})
			req := httptest.NewRequest(http.MethodPost, "/projects/", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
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

func TestHandleGetProject(t *testing.T) {
	projectID := uuid.New()
	tests := []struct {
		name       string
		id         string
		mockFn     func(*mockProjectSvc)
		wantStatus int
		wantCode   string
	}{
		{
			name: "happy path",
			id:   projectID.String(),
			mockFn: func(m *mockProjectSvc) {
				m.getByIDFn = func(_ context.Context, id uuid.UUID) (*domain.Project, error) {
					return &domain.Project{ID: id, Name: "Test"}, nil
				}
			},
			wantStatus: http.StatusOK,
		},
		{
			name:       "invalid uuid",
			id:         "not-a-uuid",
			mockFn:     func(_ *mockProjectSvc) {},
			wantStatus: http.StatusBadRequest,
			wantCode:   "BAD_REQUEST",
		},
		{
			name: "not found",
			id:   projectID.String(),
			mockFn: func(m *mockProjectSvc) {
				m.getByIDFn = func(_ context.Context, _ uuid.UUID) (*domain.Project, error) {
					return nil, service.ErrNotFound
				}
			},
			wantStatus: http.StatusNotFound,
			wantCode:   "NOT_FOUND",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := &mockProjectSvc{}
			tc.mockFn(svc)
			router := newProjectHandlerRouter(svc, &mockRoadmapSvc{}, &mockExportSvc{})
			req := httptest.NewRequest(http.MethodGet, "/projects/"+tc.id, nil)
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

func TestHandleListProjects(t *testing.T) {
	tests := []struct {
		name       string
		query      string
		mockFn     func(*mockProjectSvc)
		wantStatus int
	}{
		{
			name: "happy path no filter",
			mockFn: func(m *mockProjectSvc) {
				m.listFn = func(_ context.Context, _ *domain.ProjectStatus, _, _ int) ([]*domain.Project, error) {
					return []*domain.Project{{Name: "P1"}}, nil
				}
			},
			wantStatus: http.StatusOK,
		},
		{
			name:  "with status filter",
			query: "?status=active",
			mockFn: func(m *mockProjectSvc) {
				m.listFn = func(_ context.Context, status *domain.ProjectStatus, _, _ int) ([]*domain.Project, error) {
					require.NotNil(t, status)
					assert.Equal(t, domain.ProjectStatusActive, *status)
					return []*domain.Project{}, nil
				}
			},
			wantStatus: http.StatusOK,
		},
		{
			name: "service error",
			mockFn: func(m *mockProjectSvc) {
				m.listFn = func(_ context.Context, _ *domain.ProjectStatus, _, _ int) ([]*domain.Project, error) {
					return nil, errors.New("db fail")
				}
			},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := &mockProjectSvc{}
			tc.mockFn(svc)
			router := newProjectHandlerRouter(svc, &mockRoadmapSvc{}, &mockExportSvc{})
			req := httptest.NewRequest(http.MethodGet, "/projects/"+tc.query, nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			assert.Equal(t, tc.wantStatus, w.Code)
		})
	}
}

func TestHandleDeleteProject(t *testing.T) {
	projectID := uuid.New()
	tests := []struct {
		name       string
		id         string
		mockFn     func(*mockProjectSvc)
		wantStatus int
	}{
		{
			name: "happy path",
			id:   projectID.String(),
			mockFn: func(m *mockProjectSvc) {
				m.deleteFn = func(_ context.Context, _ uuid.UUID) error { return nil }
			},
			wantStatus: http.StatusNoContent,
		},
		{
			name: "not found",
			id:   projectID.String(),
			mockFn: func(m *mockProjectSvc) {
				m.deleteFn = func(_ context.Context, _ uuid.UUID) error { return service.ErrNotFound }
			},
			wantStatus: http.StatusNotFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := &mockProjectSvc{}
			tc.mockFn(svc)
			router := newProjectHandlerRouter(svc, &mockRoadmapSvc{}, &mockExportSvc{})
			req := httptest.NewRequest(http.MethodDelete, "/projects/"+tc.id, nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			assert.Equal(t, tc.wantStatus, w.Code)
		})
	}
}

func TestHandleUpdateProjectStatus(t *testing.T) {
	projectID := uuid.New()
	tests := []struct {
		name       string
		body       string
		mockFn     func(*mockProjectSvc)
		wantStatus int
		wantCode   string
	}{
		{
			name: "happy path",
			body: `{"status":"active"}`,
			mockFn: func(m *mockProjectSvc) {
				m.updateStatusFn = func(_ context.Context, _ uuid.UUID, s domain.ProjectStatus) (*domain.Project, error) {
					return &domain.Project{Status: s}, nil
				}
			},
			wantStatus: http.StatusOK,
		},
		{
			name:       "bad json",
			body:       `{bad}`,
			mockFn:     func(_ *mockProjectSvc) {},
			wantStatus: http.StatusBadRequest,
			wantCode:   "BAD_REQUEST",
		},
		{
			name: "invalid status",
			body: `{"status":"bad"}`,
			mockFn: func(m *mockProjectSvc) {
				m.updateStatusFn = func(_ context.Context, _ uuid.UUID, _ domain.ProjectStatus) (*domain.Project, error) {
					return nil, service.ErrInvalidStatus
				}
			},
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   "UNPROCESSABLE_ENTITY",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := &mockProjectSvc{}
			tc.mockFn(svc)
			router := newProjectHandlerRouter(svc, &mockRoadmapSvc{}, &mockExportSvc{})
			req := httptest.NewRequest(http.MethodPatch, "/projects/"+projectID.String()+"/status", strings.NewReader(tc.body))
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

func TestHandleGetRoadmap(t *testing.T) {
	projectID := uuid.New()
	svc := &mockProjectSvc{}
	rsvc := &mockRoadmapSvc{
		getRoadmapFn: func(_ context.Context, _ uuid.UUID) (*service.RoadmapView, error) {
			return &service.RoadmapView{ProjectName: "Test"}, nil
		},
	}
	router := newProjectHandlerRouter(svc, rsvc, &mockExportSvc{})
	req := httptest.NewRequest(http.MethodGet, "/projects/"+projectID.String()+"/roadmap", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestHandleExportProject(t *testing.T) {
	projectID := uuid.New()
	svc := &mockProjectSvc{}
	esvc := &mockExportSvc{
		exportFn: func(_ context.Context, _ uuid.UUID) (string, error) {
			return "# Project\n", nil
		},
	}
	router := newProjectHandlerRouter(svc, &mockRoadmapSvc{}, esvc)
	req := httptest.NewRequest(http.MethodGet, "/projects/"+projectID.String()+"/export", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	var env map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &env))
	assert.Equal(t, "# Project\n", env["data"])
}
