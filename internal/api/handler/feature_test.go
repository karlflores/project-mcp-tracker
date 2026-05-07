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

type mockFeatureSvc struct {
	createFn       func(ctx context.Context, projectID uuid.UUID, input domain.CreateFeatureInput) (*domain.Feature, error)
	getByIDFn      func(ctx context.Context, id uuid.UUID) (*domain.Feature, error)
	listFn         func(ctx context.Context, projectID uuid.UUID, epicID *uuid.UUID, status *domain.FeatureStatus, ftype *domain.FeatureType) ([]*domain.Feature, error)
	updateFn       func(ctx context.Context, id uuid.UUID, input domain.UpdateFeatureInput) (*domain.Feature, error)
	deleteFn       func(ctx context.Context, id uuid.UUID) error
	updateStatusFn func(ctx context.Context, id uuid.UUID, status domain.FeatureStatus) (*domain.Feature, error)
	moveFn         func(ctx context.Context, id uuid.UUID, projectID uuid.UUID, targetIndex int) error
	bulkReorderFn  func(ctx context.Context, projectID uuid.UUID, orderedIDs []uuid.UUID) error
}

func (m *mockFeatureSvc) Create(ctx context.Context, projectID uuid.UUID, input domain.CreateFeatureInput) (*domain.Feature, error) {
	return m.createFn(ctx, projectID, input)
}
func (m *mockFeatureSvc) GetByID(ctx context.Context, id uuid.UUID) (*domain.Feature, error) {
	return m.getByIDFn(ctx, id)
}
func (m *mockFeatureSvc) ListByProject(ctx context.Context, projectID uuid.UUID, epicID *uuid.UUID, status *domain.FeatureStatus, ftype *domain.FeatureType) ([]*domain.Feature, error) {
	return m.listFn(ctx, projectID, epicID, status, ftype)
}
func (m *mockFeatureSvc) Update(ctx context.Context, id uuid.UUID, input domain.UpdateFeatureInput) (*domain.Feature, error) {
	return m.updateFn(ctx, id, input)
}
func (m *mockFeatureSvc) Delete(ctx context.Context, id uuid.UUID) error {
	return m.deleteFn(ctx, id)
}
func (m *mockFeatureSvc) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.FeatureStatus) (*domain.Feature, error) {
	return m.updateStatusFn(ctx, id, status)
}
func (m *mockFeatureSvc) Move(ctx context.Context, id uuid.UUID, projectID uuid.UUID, targetIndex int) error {
	return m.moveFn(ctx, id, projectID, targetIndex)
}
func (m *mockFeatureSvc) BulkReorder(ctx context.Context, projectID uuid.UUID, orderedIDs []uuid.UUID) error {
	return m.bulkReorderFn(ctx, projectID, orderedIDs)
}
func (m *mockFeatureSvc) Search(ctx context.Context, projectID *uuid.UUID, query string, limit, offset int) ([]*domain.Feature, error) {
	return nil, nil
}

type mockFeatureRepo struct {
	updateBranchFn func(ctx context.Context, id uuid.UUID, branchName, baseBranch *string) (*domain.Feature, error)
	updateCommitFn func(ctx context.Context, id uuid.UUID, commitHash string) (*domain.Feature, error)
}

func (m *mockFeatureRepo) UpdateBranch(ctx context.Context, id uuid.UUID, branchName, baseBranch *string) (*domain.Feature, error) {
	return m.updateBranchFn(ctx, id, branchName, baseBranch)
}
func (m *mockFeatureRepo) UpdateCommit(ctx context.Context, id uuid.UUID, commitHash string) (*domain.Feature, error) {
	return m.updateCommitFn(ctx, id, commitHash)
}

func newFeatureRouter(svc *mockFeatureSvc, repo *mockFeatureRepo) http.Handler {
	h := handler.NewFeatureHandler(svc, repo)
	r := chi.NewRouter()
	r.Route("/projects/{projectId}/features", h.NestedRoutes())
	r.Route("/features", h.StandaloneRoutes())
	return r
}

func TestHandleCreateFeature(t *testing.T) {
	projectID := uuid.New()
	tests := []struct {
		name       string
		body       string
		mockFn     func(*mockFeatureSvc)
		wantStatus int
		wantCode   string
	}{
		{
			name: "happy path",
			body: `{"type":"feature","name":"Auth"}`,
			mockFn: func(m *mockFeatureSvc) {
				m.createFn = func(_ context.Context, _ uuid.UUID, input domain.CreateFeatureInput) (*domain.Feature, error) {
					return &domain.Feature{Name: input.Name, Type: input.Type}, nil
				}
			},
			wantStatus: http.StatusCreated,
		},
		{
			name:       "bad JSON",
			body:       `{bad}`,
			mockFn:     func(_ *mockFeatureSvc) {},
			wantStatus: http.StatusBadRequest,
			wantCode:   "BAD_REQUEST",
		},
		{
			name:       "missing required fields",
			body:       `{}`,
			mockFn:     func(_ *mockFeatureSvc) {},
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   "UNPROCESSABLE_ENTITY",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := &mockFeatureSvc{}
			tc.mockFn(svc)
			router := newFeatureRouter(svc, &mockFeatureRepo{})
			req := httptest.NewRequest(http.MethodPost, "/projects/"+projectID.String()+"/features/", strings.NewReader(tc.body))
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

func TestHandleGetFeature_NotFound(t *testing.T) {
	id := uuid.New()
	svc := &mockFeatureSvc{
		getByIDFn: func(_ context.Context, _ uuid.UUID) (*domain.Feature, error) {
			return nil, service.ErrNotFound
		},
	}
	router := newFeatureRouter(svc, &mockFeatureRepo{})
	req := httptest.NewRequest(http.MethodGet, "/features/"+id.String(), nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestHandleUpdateFeatureStatus(t *testing.T) {
	id := uuid.New()
	svc := &mockFeatureSvc{
		updateStatusFn: func(_ context.Context, _ uuid.UUID, status domain.FeatureStatus) (*domain.Feature, error) {
			return &domain.Feature{Status: status}, nil
		},
	}
	router := newFeatureRouter(svc, &mockFeatureRepo{})
	req := httptest.NewRequest(http.MethodPatch, "/features/"+id.String()+"/status", strings.NewReader(`{"status":"in_progress"}`))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
}

func TestHandleSetFeatureBranch(t *testing.T) {
	id := uuid.New()
	branch := "feat/auth"
	base := "main"
	repo := &mockFeatureRepo{
		updateBranchFn: func(_ context.Context, _ uuid.UUID, branchName, baseBranch *string) (*domain.Feature, error) {
			return &domain.Feature{BranchName: branchName, BaseBranch: baseBranch}, nil
		},
	}
	router := newFeatureRouter(&mockFeatureSvc{}, repo)
	body := `{"branch_name":"` + branch + `","base_branch":"` + base + `"}`
	req := httptest.NewRequest(http.MethodPatch, "/features/"+id.String()+"/branch", strings.NewReader(body))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
	var env map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &env))
	data := env["data"].(map[string]any)
	assert.Equal(t, branch, data["branch_name"])
}

func TestHandleSetFeatureCommit(t *testing.T) {
	id := uuid.New()
	repo := &mockFeatureRepo{
		updateCommitFn: func(_ context.Context, _ uuid.UUID, commitHash string) (*domain.Feature, error) {
			return &domain.Feature{CommitHash: &commitHash}, nil
		},
	}
	router := newFeatureRouter(&mockFeatureSvc{}, repo)
	req := httptest.NewRequest(http.MethodPatch, "/features/"+id.String()+"/commit", strings.NewReader(`{"commit_hash":"abc123"}`))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
}
