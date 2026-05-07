package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/karlf/project-mcp-tracker/internal/domain"
	"github.com/karlf/project-mcp-tracker/internal/service"
)

// --- mock ---

type mockBacklogRepo struct {
	createFn        func(ctx context.Context, projectID uuid.UUID, input domain.CreateBacklogInput) (*domain.BacklogItem, error)
	getByIDFn       func(ctx context.Context, id uuid.UUID) (*domain.BacklogItem, error)
	listByProjectFn func(ctx context.Context, projectID uuid.UUID, status *domain.BacklogStatus, btype *domain.BacklogType, priority *domain.Priority, limit, offset int) ([]*domain.BacklogItem, error)
	updateFn        func(ctx context.Context, id uuid.UUID, input domain.UpdateBacklogInput) (*domain.BacklogItem, error)
	deleteFn        func(ctx context.Context, id uuid.UUID) error
	updateStatusFn  func(ctx context.Context, id uuid.UUID, status domain.BacklogStatus) (*domain.BacklogItem, error)
}

func (m *mockBacklogRepo) Create(ctx context.Context, projectID uuid.UUID, input domain.CreateBacklogInput) (*domain.BacklogItem, error) {
	return m.createFn(ctx, projectID, input)
}
func (m *mockBacklogRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.BacklogItem, error) {
	return m.getByIDFn(ctx, id)
}
func (m *mockBacklogRepo) ListByProject(ctx context.Context, projectID uuid.UUID, status *domain.BacklogStatus, btype *domain.BacklogType, priority *domain.Priority, limit, offset int) ([]*domain.BacklogItem, error) {
	return m.listByProjectFn(ctx, projectID, status, btype, priority, limit, offset)
}
func (m *mockBacklogRepo) Update(ctx context.Context, id uuid.UUID, input domain.UpdateBacklogInput) (*domain.BacklogItem, error) {
	return m.updateFn(ctx, id, input)
}
func (m *mockBacklogRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return m.deleteFn(ctx, id)
}
func (m *mockBacklogRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.BacklogStatus) (*domain.BacklogItem, error) {
	return m.updateStatusFn(ctx, id, status)
}

// --- tests ---

func TestBacklogService_Add(t *testing.T) {
	ctx := context.Background()
	projectID := uuid.New()
	want := &domain.BacklogItem{ID: uuid.New(), ProjectID: projectID}

	tests := []struct {
		name           string
		projectRepoErr error
		repoErr        error
		wantErr        bool
	}{
		{"happy path", nil, nil, false},
		{"project not found", errors.New("not found"), nil, true},
		{"repo error", nil, errors.New("db error"), true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			projRepo := &mockProjectRepo{
				getByIDFn: func(_ context.Context, _ uuid.UUID) (*domain.Project, error) {
					return &domain.Project{ID: projectID}, tc.projectRepoErr
				},
			}
			repo := &mockBacklogRepo{
				createFn: func(_ context.Context, _ uuid.UUID, _ domain.CreateBacklogInput) (*domain.BacklogItem, error) {
					return want, tc.repoErr
				},
			}
			svc := service.NewBacklogService(repo, nil, projRepo)
			got, err := svc.Add(ctx, projectID, domain.CreateBacklogInput{Title: "bug"})
			if tc.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Equal(t, want, got)
			}
		})
	}
}

func TestBacklogService_GetByID(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()
	want := &domain.BacklogItem{ID: id}

	tests := []struct {
		name    string
		repoErr error
		wantErr bool
	}{
		{"happy path", nil, false},
		{"repo error", errors.New("db error"), true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := &mockBacklogRepo{
				getByIDFn: func(_ context.Context, _ uuid.UUID) (*domain.BacklogItem, error) {
					if tc.repoErr != nil {
						return nil, tc.repoErr
					}
					return want, nil
				},
			}
			svc := service.NewBacklogService(repo, nil, nil)
			got, err := svc.GetByID(ctx, id)
			if tc.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "service/backlog: GetByID")
			} else {
				require.NoError(t, err)
				assert.Equal(t, want, got)
			}
		})
	}
}

func TestBacklogService_Promote(t *testing.T) {
	ctx := context.Background()
	projectID := uuid.New()
	itemID := uuid.New()
	featureID := uuid.New()

	backlogItem := &domain.BacklogItem{
		ID:          itemID,
		ProjectID:   projectID,
		Title:       "Add login",
		Description: "Login feature",
	}
	createdFeature := &domain.Feature{
		ID:        featureID,
		ProjectID: projectID,
		Name:      "Add login",
	}

	var featureCreateCalled bool
	var statusUpdateCalled bool

	tests := []struct {
		name       string
		getErr     error
		featureErr error
		statusErr  error
		wantErr    bool
	}{
		{"happy path", nil, nil, nil, false},
		{"get backlog error", errors.New("not found"), nil, nil, true},
		{"feature create error", nil, errors.New("db error"), nil, true},
		{"status update error", nil, nil, errors.New("db error"), true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			featureCreateCalled = false
			statusUpdateCalled = false

			repo := &mockBacklogRepo{
				getByIDFn: func(_ context.Context, _ uuid.UUID) (*domain.BacklogItem, error) {
					return backlogItem, tc.getErr
				},
				updateStatusFn: func(_ context.Context, _ uuid.UUID, _ domain.BacklogStatus) (*domain.BacklogItem, error) {
					statusUpdateCalled = true
					return backlogItem, tc.statusErr
				},
			}
			featureRepo := &mockFeatureRepo{
				createFn: func(_ context.Context, _ uuid.UUID, _ domain.CreateFeatureInput) (*domain.Feature, error) {
					featureCreateCalled = true
					return createdFeature, tc.featureErr
				},
			}
			svc := service.NewBacklogService(repo, featureRepo, nil)
			got, err := svc.Promote(ctx, itemID)
			if tc.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Equal(t, createdFeature, got)
				assert.True(t, featureCreateCalled, "feature create should be called")
				assert.True(t, statusUpdateCalled, "status update should be called")
			}
		})
	}
}
