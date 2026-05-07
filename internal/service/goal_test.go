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

type mockGoalRepo struct {
	createFn        func(ctx context.Context, projectID uuid.UUID, input domain.CreateGoalInput) (*domain.ProjectGoal, error)
	getByIDFn       func(ctx context.Context, id uuid.UUID) (*domain.ProjectGoal, error)
	listByProjectFn func(ctx context.Context, projectID uuid.UUID) ([]*domain.ProjectGoal, error)
	updateFn        func(ctx context.Context, id uuid.UUID, input domain.UpdateGoalInput) (*domain.ProjectGoal, error)
	deleteFn        func(ctx context.Context, id uuid.UUID) error
	markAchievedFn  func(ctx context.Context, id uuid.UUID, achieved bool) (*domain.ProjectGoal, error)
	moveFn          func(ctx context.Context, id uuid.UUID, targetIndex int) error
	bulkReorderFn   func(ctx context.Context, projectID uuid.UUID, orderedIDs []uuid.UUID) error
}

func (m *mockGoalRepo) Create(ctx context.Context, projectID uuid.UUID, input domain.CreateGoalInput) (*domain.ProjectGoal, error) {
	return m.createFn(ctx, projectID, input)
}
func (m *mockGoalRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.ProjectGoal, error) {
	return m.getByIDFn(ctx, id)
}
func (m *mockGoalRepo) ListByProject(ctx context.Context, projectID uuid.UUID) ([]*domain.ProjectGoal, error) {
	return m.listByProjectFn(ctx, projectID)
}
func (m *mockGoalRepo) Update(ctx context.Context, id uuid.UUID, input domain.UpdateGoalInput) (*domain.ProjectGoal, error) {
	return m.updateFn(ctx, id, input)
}
func (m *mockGoalRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return m.deleteFn(ctx, id)
}
func (m *mockGoalRepo) MarkAchieved(ctx context.Context, id uuid.UUID, achieved bool) (*domain.ProjectGoal, error) {
	return m.markAchievedFn(ctx, id, achieved)
}
func (m *mockGoalRepo) Move(ctx context.Context, id uuid.UUID, targetIndex int) error {
	return m.moveFn(ctx, id, targetIndex)
}
func (m *mockGoalRepo) BulkReorder(ctx context.Context, projectID uuid.UUID, orderedIDs []uuid.UUID) error {
	return m.bulkReorderFn(ctx, projectID, orderedIDs)
}

// --- tests ---

func TestGoalService_Create(t *testing.T) {
	ctx := context.Background()
	projectID := uuid.New()
	want := &domain.ProjectGoal{ID: uuid.New(), ProjectID: projectID}

	tests := []struct {
		name           string
		projectRepoErr error
		goalRepoErr    error
		wantErr        bool
	}{
		{"happy path", nil, nil, false},
		{"project not found", errors.New("not found"), nil, true},
		{"goal repo error", nil, errors.New("db error"), true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			projRepo := &mockProjectRepo{
				getByIDFn: func(_ context.Context, _ uuid.UUID) (*domain.Project, error) {
					return &domain.Project{ID: projectID}, tc.projectRepoErr
				},
			}
			goalRepo := &mockGoalRepo{
				createFn: func(_ context.Context, _ uuid.UUID, _ domain.CreateGoalInput) (*domain.ProjectGoal, error) {
					return want, tc.goalRepoErr
				},
			}
			svc := service.NewGoalService(goalRepo, projRepo)
			got, err := svc.Create(ctx, projectID, domain.CreateGoalInput{Description: "goal"})
			if tc.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Equal(t, want, got)
			}
		})
	}
}

func TestGoalService_GetByID(t *testing.T) {
	ctx := context.Background()
	projectID := uuid.New()
	otherProjectID := uuid.New()
	id := uuid.New()
	want := &domain.ProjectGoal{ID: id, ProjectID: projectID}

	tests := []struct {
		name      string
		projectID uuid.UUID
		goal      *domain.ProjectGoal
		repoErr   error
		wantErr   bool
	}{
		{"happy path", projectID, want, nil, false},
		{"wrong project", otherProjectID, want, nil, true},
		{"repo error", projectID, nil, errors.New("db error"), true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			goalRepo := &mockGoalRepo{
				getByIDFn: func(_ context.Context, _ uuid.UUID) (*domain.ProjectGoal, error) {
					return tc.goal, tc.repoErr
				},
			}
			svc := service.NewGoalService(goalRepo, nil)
			got, err := svc.GetByID(ctx, tc.projectID, id)
			if tc.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Equal(t, want, got)
			}
		})
	}
}

func TestGoalService_ListByProject(t *testing.T) {
	ctx := context.Background()
	projectID := uuid.New()
	want := []*domain.ProjectGoal{{ID: uuid.New(), ProjectID: projectID}}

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
			goalRepo := &mockGoalRepo{
				listByProjectFn: func(_ context.Context, _ uuid.UUID) ([]*domain.ProjectGoal, error) {
					if tc.repoErr != nil {
						return nil, tc.repoErr
					}
					return want, nil
				},
			}
			svc := service.NewGoalService(goalRepo, nil)
			got, err := svc.ListByProject(ctx, projectID)
			if tc.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "service/goal: ListByProject")
			} else {
				require.NoError(t, err)
				assert.Equal(t, want, got)
			}
		})
	}
}

func TestGoalService_MarkAchieved(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()
	want := &domain.ProjectGoal{ID: id, Achieved: true}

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
			goalRepo := &mockGoalRepo{
				markAchievedFn: func(_ context.Context, _ uuid.UUID, _ bool) (*domain.ProjectGoal, error) {
					if tc.repoErr != nil {
						return nil, tc.repoErr
					}
					return want, nil
				},
			}
			svc := service.NewGoalService(goalRepo, nil)
			got, err := svc.MarkAchieved(ctx, id, true)
			if tc.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "service/goal: MarkAchieved")
			} else {
				require.NoError(t, err)
				assert.Equal(t, want, got)
			}
		})
	}
}

func TestGoalService_Move(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()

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
			goalRepo := &mockGoalRepo{
				moveFn: func(_ context.Context, _ uuid.UUID, _ int) error {
					return tc.repoErr
				},
			}
			svc := service.NewGoalService(goalRepo, nil)
			err := svc.Move(ctx, id, 2)
			if tc.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "service/goal: Move")
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestGoalService_BulkReorder(t *testing.T) {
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
			goalRepo := &mockGoalRepo{
				bulkReorderFn: func(_ context.Context, _ uuid.UUID, _ []uuid.UUID) error {
					return tc.repoErr
				},
			}
			svc := service.NewGoalService(goalRepo, nil)
			err := svc.BulkReorder(ctx, projectID, []uuid.UUID{uuid.New()})
			if tc.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "service/goal: BulkReorder")
			} else {
				require.NoError(t, err)
			}
		})
	}
}
