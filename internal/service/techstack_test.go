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

type mockTechStackRepo struct {
	createFn        func(ctx context.Context, projectID uuid.UUID, input domain.CreateTechStackInput) (*domain.TechStackEntry, error)
	getByIDFn       func(ctx context.Context, id uuid.UUID) (*domain.TechStackEntry, error)
	listByProjectFn func(ctx context.Context, projectID uuid.UUID) ([]*domain.TechStackEntry, error)
	updateFn        func(ctx context.Context, id uuid.UUID, input domain.UpdateTechStackInput) (*domain.TechStackEntry, error)
	deleteFn        func(ctx context.Context, id uuid.UUID) error
	moveFn          func(ctx context.Context, id uuid.UUID, targetIndex int) error
	bulkReorderFn   func(ctx context.Context, projectID uuid.UUID, orderedIDs []uuid.UUID) error
}

func (m *mockTechStackRepo) Create(ctx context.Context, projectID uuid.UUID, input domain.CreateTechStackInput) (*domain.TechStackEntry, error) {
	return m.createFn(ctx, projectID, input)
}
func (m *mockTechStackRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.TechStackEntry, error) {
	return m.getByIDFn(ctx, id)
}
func (m *mockTechStackRepo) ListByProject(ctx context.Context, projectID uuid.UUID) ([]*domain.TechStackEntry, error) {
	return m.listByProjectFn(ctx, projectID)
}
func (m *mockTechStackRepo) Update(ctx context.Context, id uuid.UUID, input domain.UpdateTechStackInput) (*domain.TechStackEntry, error) {
	return m.updateFn(ctx, id, input)
}
func (m *mockTechStackRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return m.deleteFn(ctx, id)
}
func (m *mockTechStackRepo) Move(ctx context.Context, id uuid.UUID, targetIndex int) error {
	return m.moveFn(ctx, id, targetIndex)
}
func (m *mockTechStackRepo) BulkReorder(ctx context.Context, projectID uuid.UUID, orderedIDs []uuid.UUID) error {
	return m.bulkReorderFn(ctx, projectID, orderedIDs)
}

// --- tests ---

func TestTechStackService_Create(t *testing.T) {
	ctx := context.Background()
	projectID := uuid.New()
	want := &domain.TechStackEntry{ID: uuid.New(), ProjectID: projectID}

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
			repo := &mockTechStackRepo{
				createFn: func(_ context.Context, _ uuid.UUID, _ domain.CreateTechStackInput) (*domain.TechStackEntry, error) {
					return want, tc.repoErr
				},
			}
			svc := service.NewTechStackService(repo, projRepo)
			got, err := svc.Create(ctx, projectID, domain.CreateTechStackInput{Concern: "db", Choice: "postgres"})
			if tc.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Equal(t, want, got)
			}
		})
	}
}

func TestTechStackService_GetByID(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()
	want := &domain.TechStackEntry{ID: id}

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
			repo := &mockTechStackRepo{
				getByIDFn: func(_ context.Context, _ uuid.UUID) (*domain.TechStackEntry, error) {
					if tc.repoErr != nil {
						return nil, tc.repoErr
					}
					return want, nil
				},
			}
			svc := service.NewTechStackService(repo, nil)
			got, err := svc.GetByID(ctx, id)
			if tc.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "service/techstack: GetByID")
			} else {
				require.NoError(t, err)
				assert.Equal(t, want, got)
			}
		})
	}
}

func TestTechStackService_ListByProject(t *testing.T) {
	ctx := context.Background()
	projectID := uuid.New()
	want := []*domain.TechStackEntry{{ID: uuid.New()}}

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
			repo := &mockTechStackRepo{
				listByProjectFn: func(_ context.Context, _ uuid.UUID) ([]*domain.TechStackEntry, error) {
					if tc.repoErr != nil {
						return nil, tc.repoErr
					}
					return want, nil
				},
			}
			svc := service.NewTechStackService(repo, nil)
			got, err := svc.ListByProject(ctx, projectID)
			if tc.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Equal(t, want, got)
			}
		})
	}
}

func TestTechStackService_Move(t *testing.T) {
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
			repo := &mockTechStackRepo{
				moveFn: func(_ context.Context, _ uuid.UUID, _ int) error {
					return tc.repoErr
				},
			}
			svc := service.NewTechStackService(repo, nil)
			err := svc.Move(ctx, id, 2)
			if tc.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "service/techstack: Move")
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestTechStackService_BulkReorder(t *testing.T) {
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
			repo := &mockTechStackRepo{
				bulkReorderFn: func(_ context.Context, _ uuid.UUID, _ []uuid.UUID) error {
					return tc.repoErr
				},
			}
			svc := service.NewTechStackService(repo, nil)
			err := svc.BulkReorder(ctx, projectID, []uuid.UUID{uuid.New()})
			if tc.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "service/techstack: BulkReorder")
			} else {
				require.NoError(t, err)
			}
		})
	}
}
