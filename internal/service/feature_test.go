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

type mockFeatureRepo struct {
	createFn        func(ctx context.Context, projectID uuid.UUID, input domain.CreateFeatureInput) (*domain.Feature, error)
	getByIDFn       func(ctx context.Context, id uuid.UUID) (*domain.Feature, error)
	listByProjectFn func(ctx context.Context, projectID uuid.UUID, epicID *uuid.UUID, status *domain.FeatureStatus, ftype *domain.FeatureType) ([]*domain.Feature, error)
	updateFn        func(ctx context.Context, id uuid.UUID, input domain.UpdateFeatureInput) (*domain.Feature, error)
	deleteFn        func(ctx context.Context, id uuid.UUID) error
	updateStatusFn  func(ctx context.Context, id uuid.UUID, status domain.FeatureStatus) (*domain.Feature, error)
	updateBranchFn  func(ctx context.Context, id uuid.UUID, branchName, baseBranch *string) (*domain.Feature, error)
	updateCommitFn  func(ctx context.Context, id uuid.UUID, commitHash string) (*domain.Feature, error)
	moveFn          func(ctx context.Context, id uuid.UUID, projectID uuid.UUID, targetIndex int) error
	bulkReorderFn   func(ctx context.Context, projectID uuid.UUID, orderedIDs []uuid.UUID) error
	searchFn        func(ctx context.Context, projectID *uuid.UUID, query string, limit, offset int) ([]*domain.Feature, error)
}

func (m *mockFeatureRepo) Create(ctx context.Context, projectID uuid.UUID, input domain.CreateFeatureInput) (*domain.Feature, error) {
	return m.createFn(ctx, projectID, input)
}
func (m *mockFeatureRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Feature, error) {
	return m.getByIDFn(ctx, id)
}
func (m *mockFeatureRepo) ListByProject(ctx context.Context, projectID uuid.UUID, epicID *uuid.UUID, status *domain.FeatureStatus, ftype *domain.FeatureType) ([]*domain.Feature, error) {
	return m.listByProjectFn(ctx, projectID, epicID, status, ftype)
}
func (m *mockFeatureRepo) Update(ctx context.Context, id uuid.UUID, input domain.UpdateFeatureInput) (*domain.Feature, error) {
	return m.updateFn(ctx, id, input)
}
func (m *mockFeatureRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return m.deleteFn(ctx, id)
}
func (m *mockFeatureRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.FeatureStatus) (*domain.Feature, error) {
	return m.updateStatusFn(ctx, id, status)
}
func (m *mockFeatureRepo) UpdateBranch(ctx context.Context, id uuid.UUID, branchName, baseBranch *string) (*domain.Feature, error) {
	return m.updateBranchFn(ctx, id, branchName, baseBranch)
}
func (m *mockFeatureRepo) UpdateCommit(ctx context.Context, id uuid.UUID, commitHash string) (*domain.Feature, error) {
	return m.updateCommitFn(ctx, id, commitHash)
}
func (m *mockFeatureRepo) Move(ctx context.Context, id uuid.UUID, projectID uuid.UUID, targetIndex int) error {
	return m.moveFn(ctx, id, projectID, targetIndex)
}
func (m *mockFeatureRepo) BulkReorder(ctx context.Context, projectID uuid.UUID, orderedIDs []uuid.UUID) error {
	return m.bulkReorderFn(ctx, projectID, orderedIDs)
}
func (m *mockFeatureRepo) Search(ctx context.Context, projectID *uuid.UUID, query string, limit, offset int) ([]*domain.Feature, error) {
	return m.searchFn(ctx, projectID, query, limit, offset)
}

// --- tests ---

func TestFeatureService_Create(t *testing.T) {
	ctx := context.Background()
	projectID := uuid.New()
	want := &domain.Feature{ID: uuid.New(), ProjectID: projectID}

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
			repo := &mockFeatureRepo{
				createFn: func(_ context.Context, _ uuid.UUID, _ domain.CreateFeatureInput) (*domain.Feature, error) {
					return want, tc.repoErr
				},
			}
			svc := service.NewFeatureService(repo, projRepo, nil)
			got, err := svc.Create(ctx, projectID, domain.CreateFeatureInput{Type: domain.FeatureTypeFeature, Name: "feat"})
			if tc.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Equal(t, want, got)
			}
		})
	}
}

func TestFeatureService_UpdateStatus(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()
	want := &domain.Feature{ID: id, Status: domain.FeatureStatusInProgress}

	tests := []struct {
		name    string
		status  domain.FeatureStatus
		repoErr error
		wantErr bool
	}{
		{"happy path", domain.FeatureStatusInProgress, nil, false},
		{"invalid status", domain.FeatureStatus("invalid"), nil, true},
		{"repo error", domain.FeatureStatusCompleted, errors.New("db error"), true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := &mockFeatureRepo{
				updateStatusFn: func(_ context.Context, _ uuid.UUID, _ domain.FeatureStatus) (*domain.Feature, error) {
					if tc.repoErr != nil {
						return nil, tc.repoErr
					}
					return want, nil
				},
			}
			svc := service.NewFeatureService(repo, nil, nil)
			got, err := svc.UpdateStatus(ctx, id, tc.status)
			if tc.wantErr {
				require.Error(t, err)
				if tc.status == domain.FeatureStatus("invalid") {
					assert.True(t, errors.Is(err, service.ErrInvalidStatus))
				}
			} else {
				require.NoError(t, err)
				assert.Equal(t, want, got)
			}
		})
	}
}

func TestFeatureService_GetByID(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()
	want := &domain.Feature{ID: id}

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
			repo := &mockFeatureRepo{
				getByIDFn: func(_ context.Context, _ uuid.UUID) (*domain.Feature, error) {
					if tc.repoErr != nil {
						return nil, tc.repoErr
					}
					return want, nil
				},
			}
			svc := service.NewFeatureService(repo, nil, nil)
			got, err := svc.GetByID(ctx, id)
			if tc.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "service/feature: GetByID")
			} else {
				require.NoError(t, err)
				assert.Equal(t, want, got)
			}
		})
	}
}

func TestFeatureService_Move(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()
	projectID := uuid.New()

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
			repo := &mockFeatureRepo{
				moveFn: func(_ context.Context, _ uuid.UUID, _ uuid.UUID, _ int) error {
					return tc.repoErr
				},
			}
			svc := service.NewFeatureService(repo, nil, nil)
			err := svc.Move(ctx, id, projectID, 1)
			if tc.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "service/feature: Move")
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestFeatureService_BulkReorder(t *testing.T) {
	ctx := context.Background()
	projectID := uuid.New()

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
			repo := &mockFeatureRepo{
				bulkReorderFn: func(_ context.Context, _ uuid.UUID, _ []uuid.UUID) error {
					return tc.repoErr
				},
			}
			svc := service.NewFeatureService(repo, nil, nil)
			err := svc.BulkReorder(ctx, projectID, []uuid.UUID{uuid.New()})
			if tc.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "service/feature: BulkReorder")
			} else {
				require.NoError(t, err)
			}
		})
	}
}
