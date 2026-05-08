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

type mockEpicRepo struct {
	createFn        func(ctx context.Context, projectID uuid.UUID, input domain.CreateEpicInput) (*domain.Epic, error)
	getByIDFn       func(ctx context.Context, id uuid.UUID) (*domain.Epic, error)
	listByProjectFn func(ctx context.Context, projectID uuid.UUID) ([]*domain.Epic, error)
	updateFn        func(ctx context.Context, id uuid.UUID, input domain.UpdateEpicInput) (*domain.Epic, error)
	deleteFn        func(ctx context.Context, id uuid.UUID) error
	updateStatusFn  func(ctx context.Context, id uuid.UUID, status domain.EpicStatus) (*domain.Epic, error)
	moveFn          func(ctx context.Context, id uuid.UUID, targetIndex int) error
	bulkReorderFn   func(ctx context.Context, projectID uuid.UUID, orderedIDs []uuid.UUID) error
}

func (m *mockEpicRepo) Create(ctx context.Context, projectID uuid.UUID, input domain.CreateEpicInput) (*domain.Epic, error) {
	return m.createFn(ctx, projectID, input)
}
func (m *mockEpicRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Epic, error) {
	return m.getByIDFn(ctx, id)
}
func (m *mockEpicRepo) ListByProject(ctx context.Context, projectID uuid.UUID) ([]*domain.Epic, error) {
	return m.listByProjectFn(ctx, projectID)
}
func (m *mockEpicRepo) Update(ctx context.Context, id uuid.UUID, input domain.UpdateEpicInput) (*domain.Epic, error) {
	return m.updateFn(ctx, id, input)
}
func (m *mockEpicRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return m.deleteFn(ctx, id)
}
func (m *mockEpicRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.EpicStatus) (*domain.Epic, error) {
	return m.updateStatusFn(ctx, id, status)
}
func (m *mockEpicRepo) Move(ctx context.Context, id uuid.UUID, targetIndex int) error {
	return m.moveFn(ctx, id, targetIndex)
}
func (m *mockEpicRepo) BulkReorder(ctx context.Context, projectID uuid.UUID, orderedIDs []uuid.UUID) error {
	return m.bulkReorderFn(ctx, projectID, orderedIDs)
}

// --- tests ---

func TestEpicService_Create(t *testing.T) {
	ctx := context.Background()
	projectID := uuid.New()
	want := &domain.Epic{ID: uuid.New(), ProjectID: projectID}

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
			repo := &mockEpicRepo{
				createFn: func(_ context.Context, _ uuid.UUID, _ domain.CreateEpicInput) (*domain.Epic, error) {
					return want, tc.repoErr
				},
			}
			svc := service.NewEpicService(repo, projRepo)
			got, err := svc.Create(ctx, projectID, domain.CreateEpicInput{Name: "epic"})
			if tc.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Equal(t, want, got)
			}
		})
	}
}

func TestEpicService_Move(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()

	tests := []struct {
		name        string
		targetIndex int
		repoErr     error
		wantErr     bool
	}{
		{"happy path", 1, nil, false},
		{"invalid index zero", 0, nil, true},
		{"invalid index negative", -1, nil, true},
		{"repo error", 2, errors.New("db error"), true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := &mockEpicRepo{
				moveFn: func(_ context.Context, _ uuid.UUID, _ int) error {
					return tc.repoErr
				},
			}
			svc := service.NewEpicService(repo, nil)
			err := svc.Move(ctx, id, tc.targetIndex)
			if tc.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestEpicService_GetByID(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()
	want := &domain.Epic{ID: id}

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
			repo := &mockEpicRepo{
				getByIDFn: func(_ context.Context, _ uuid.UUID) (*domain.Epic, error) {
					if tc.repoErr != nil {
						return nil, tc.repoErr
					}
					return want, nil
				},
			}
			svc := service.NewEpicService(repo, nil)
			got, err := svc.GetByID(ctx, id)
			if tc.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "service/epic: GetByID")
			} else {
				require.NoError(t, err)
				assert.Equal(t, want, got)
			}
		})
	}
}

func TestEpicService_BulkReorder(t *testing.T) {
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
			repo := &mockEpicRepo{
				bulkReorderFn: func(_ context.Context, _ uuid.UUID, _ []uuid.UUID) error {
					return tc.repoErr
				},
			}
			svc := service.NewEpicService(repo, nil)
			err := svc.BulkReorder(ctx, projectID, []uuid.UUID{uuid.New()})
			if tc.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "service/epic: BulkReorder")
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestEpicService_UpdateStatus(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()
	want := &domain.Epic{ID: id, Status: domain.EpicStatusInProgress}

	tests := []struct {
		name    string
		status  domain.EpicStatus
		repoErr error
		wantErr bool
	}{
		{"happy path", domain.EpicStatusInProgress, nil, false},
		{"invalid status", domain.EpicStatus("bogus"), nil, true},
		{"repo error", domain.EpicStatusCompleted, errors.New("db error"), true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := &mockEpicRepo{
				updateStatusFn: func(_ context.Context, _ uuid.UUID, _ domain.EpicStatus) (*domain.Epic, error) {
					if tc.repoErr != nil {
						return nil, tc.repoErr
					}
					return want, nil
				},
			}
			svc := service.NewEpicService(repo, nil)
			got, err := svc.UpdateStatus(ctx, id, tc.status)
			if tc.wantErr {
				require.Error(t, err)
				if tc.status == domain.EpicStatus("bogus") {
					assert.True(t, errors.Is(err, service.ErrInvalidStatus))
				}
			} else {
				require.NoError(t, err)
				assert.Equal(t, want, got)
			}
		})
	}
}
