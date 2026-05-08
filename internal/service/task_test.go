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

type mockTaskRepo struct {
	createFn             func(ctx context.Context, featureID uuid.UUID, input domain.CreateTaskInput) (*domain.Task, error)
	getByIDFn            func(ctx context.Context, id uuid.UUID) (*domain.Task, error)
	listByFeatureFn      func(ctx context.Context, featureID uuid.UUID) ([]*domain.Task, error)
	updateFn             func(ctx context.Context, id uuid.UUID, input domain.UpdateTaskInput) (*domain.Task, error)
	deleteFn             func(ctx context.Context, id uuid.UUID) error
	updateStatusFn       func(ctx context.Context, id uuid.UUID, status domain.TaskStatus) (*domain.Task, error)
	bulkUpdateStatusFn   func(ctx context.Context, ids []uuid.UUID, status domain.TaskStatus) ([]*domain.Task, error)
	moveFn               func(ctx context.Context, id uuid.UUID, featureID uuid.UUID, targetIndex int) error
	bulkReorderFn        func(ctx context.Context, featureID uuid.UUID, orderedIDs []uuid.UUID) error
	searchFn             func(ctx context.Context, projectID *uuid.UUID, query string, limit, offset int) ([]*domain.TaskSearchResult, error)
}

func (m *mockTaskRepo) Create(ctx context.Context, featureID uuid.UUID, input domain.CreateTaskInput) (*domain.Task, error) {
	return m.createFn(ctx, featureID, input)
}
func (m *mockTaskRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Task, error) {
	return m.getByIDFn(ctx, id)
}
func (m *mockTaskRepo) ListByFeature(ctx context.Context, featureID uuid.UUID) ([]*domain.Task, error) {
	return m.listByFeatureFn(ctx, featureID)
}
func (m *mockTaskRepo) Update(ctx context.Context, id uuid.UUID, input domain.UpdateTaskInput) (*domain.Task, error) {
	return m.updateFn(ctx, id, input)
}
func (m *mockTaskRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return m.deleteFn(ctx, id)
}
func (m *mockTaskRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.TaskStatus) (*domain.Task, error) {
	return m.updateStatusFn(ctx, id, status)
}
func (m *mockTaskRepo) BulkUpdateStatus(ctx context.Context, ids []uuid.UUID, status domain.TaskStatus) ([]*domain.Task, error) {
	return m.bulkUpdateStatusFn(ctx, ids, status)
}
func (m *mockTaskRepo) Move(ctx context.Context, id uuid.UUID, featureID uuid.UUID, targetIndex int) error {
	return m.moveFn(ctx, id, featureID, targetIndex)
}
func (m *mockTaskRepo) BulkReorder(ctx context.Context, featureID uuid.UUID, orderedIDs []uuid.UUID) error {
	return m.bulkReorderFn(ctx, featureID, orderedIDs)
}
func (m *mockTaskRepo) Search(ctx context.Context, projectID *uuid.UUID, query string, limit, offset int) ([]*domain.TaskSearchResult, error) {
	return m.searchFn(ctx, projectID, query, limit, offset)
}

// --- tests ---

func TestTaskService_Create(t *testing.T) {
	ctx := context.Background()
	featureID := uuid.New()
	want := &domain.Task{ID: uuid.New(), FeatureID: featureID}

	tests := []struct {
		name           string
		featureRepoErr error
		repoErr        error
		wantErr        bool
	}{
		{"happy path", nil, nil, false},
		{"feature not found", errors.New("not found"), nil, true},
		{"repo error", nil, errors.New("db error"), true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			featureRepo := &mockFeatureRepo{
				getByIDFn: func(_ context.Context, _ uuid.UUID) (*domain.Feature, error) {
					return &domain.Feature{ID: featureID}, tc.featureRepoErr
				},
			}
			repo := &mockTaskRepo{
				createFn: func(_ context.Context, _ uuid.UUID, _ domain.CreateTaskInput) (*domain.Task, error) {
					return want, tc.repoErr
				},
			}
			svc := service.NewTaskService(repo, featureRepo)
			got, err := svc.Create(ctx, featureID, domain.CreateTaskInput{Name: "task"})
			if tc.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Equal(t, want, got)
			}
		})
	}
}

func TestTaskService_UpdateStatus(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()
	want := &domain.Task{ID: id, Status: domain.TaskStatusInProgress}

	tests := []struct {
		name    string
		status  domain.TaskStatus
		repoErr error
		wantErr bool
	}{
		{"happy path", domain.TaskStatusInProgress, nil, false},
		{"invalid status", domain.TaskStatus("bogus"), nil, true},
		{"repo error", domain.TaskStatusCompleted, errors.New("db error"), true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := &mockTaskRepo{
				updateStatusFn: func(_ context.Context, _ uuid.UUID, _ domain.TaskStatus) (*domain.Task, error) {
					if tc.repoErr != nil {
						return nil, tc.repoErr
					}
					return want, nil
				},
			}
			svc := service.NewTaskService(repo, nil)
			got, err := svc.UpdateStatus(ctx, id, tc.status)
			if tc.wantErr {
				require.Error(t, err)
				if tc.status == domain.TaskStatus("bogus") {
					assert.True(t, errors.Is(err, service.ErrInvalidStatus))
				}
			} else {
				require.NoError(t, err)
				assert.Equal(t, want, got)
			}
		})
	}
}

func TestTaskService_GetByID(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()
	want := &domain.Task{ID: id}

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
			repo := &mockTaskRepo{
				getByIDFn: func(_ context.Context, _ uuid.UUID) (*domain.Task, error) {
					if tc.repoErr != nil {
						return nil, tc.repoErr
					}
					return want, nil
				},
			}
			svc := service.NewTaskService(repo, nil)
			got, err := svc.GetByID(ctx, id)
			if tc.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "service/task: GetByID")
			} else {
				require.NoError(t, err)
				assert.Equal(t, want, got)
			}
		})
	}
}

func TestTaskService_ListByFeature(t *testing.T) {
	ctx := context.Background()
	featureID := uuid.New()
	want := []*domain.Task{{ID: uuid.New()}}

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
			repo := &mockTaskRepo{
				listByFeatureFn: func(_ context.Context, _ uuid.UUID) ([]*domain.Task, error) {
					if tc.repoErr != nil {
						return nil, tc.repoErr
					}
					return want, nil
				},
			}
			svc := service.NewTaskService(repo, nil)
			got, err := svc.ListByFeature(ctx, featureID)
			if tc.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "service/task: ListByFeature")
			} else {
				require.NoError(t, err)
				assert.Equal(t, want, got)
			}
		})
	}
}

func TestTaskService_Move(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()
	featureID := uuid.New()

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
			repo := &mockTaskRepo{
				moveFn: func(_ context.Context, _ uuid.UUID, _ uuid.UUID, _ int) error {
					return tc.repoErr
				},
			}
			svc := service.NewTaskService(repo, nil)
			err := svc.Move(ctx, id, featureID, 1)
			if tc.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "service/task: Move")
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestTaskService_BulkReorder(t *testing.T) {
	ctx := context.Background()
	featureID := uuid.New()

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
			repo := &mockTaskRepo{
				bulkReorderFn: func(_ context.Context, _ uuid.UUID, _ []uuid.UUID) error {
					return tc.repoErr
				},
			}
			svc := service.NewTaskService(repo, nil)
			err := svc.BulkReorder(ctx, featureID, []uuid.UUID{uuid.New()})
			if tc.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "service/task: BulkReorder")
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestTaskService_BulkUpdateStatus(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()
	want := []*domain.Task{{ID: id, Status: domain.TaskStatusCompleted}}

	tests := []struct {
		name    string
		status  domain.TaskStatus
		repoErr error
		wantErr bool
	}{
		{"happy path", domain.TaskStatusCompleted, nil, false},
		{"invalid status", domain.TaskStatus("bogus"), nil, true},
		{"repo error", domain.TaskStatusCompleted, errors.New("db error"), true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := &mockTaskRepo{
				bulkUpdateStatusFn: func(_ context.Context, _ []uuid.UUID, _ domain.TaskStatus) ([]*domain.Task, error) {
					if tc.repoErr != nil {
						return nil, tc.repoErr
					}
					return want, nil
				},
			}
			svc := service.NewTaskService(repo, nil)
			got, err := svc.BulkUpdateStatus(ctx, []uuid.UUID{id}, tc.status)
			if tc.wantErr {
				require.Error(t, err)
				if tc.status == domain.TaskStatus("bogus") {
					assert.True(t, errors.Is(err, service.ErrInvalidStatus))
				}
			} else {
				require.NoError(t, err)
				assert.Equal(t, want, got)
			}
		})
	}
}
