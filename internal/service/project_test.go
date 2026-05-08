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

type mockProjectRepo struct {
	createFn              func(ctx context.Context, input domain.CreateProjectInput) (*domain.Project, error)
	getByIDFn             func(ctx context.Context, id uuid.UUID) (*domain.Project, error)
	listFn                func(ctx context.Context, status *domain.ProjectStatus, limit, offset int) ([]*domain.Project, error)
	updateFn              func(ctx context.Context, id uuid.UUID, input domain.UpdateProjectInput) (*domain.Project, error)
	deleteFn              func(ctx context.Context, id uuid.UUID) error
	updateStatusFn        func(ctx context.Context, id uuid.UUID, status domain.ProjectStatus) (*domain.Project, error)
	updateWorkingBranchFn func(ctx context.Context, id uuid.UUID, branch *string) (*domain.Project, error)
	existsByNameFn        func(ctx context.Context, name string) (bool, error)
}

func (m *mockProjectRepo) Create(ctx context.Context, input domain.CreateProjectInput) (*domain.Project, error) {
	return m.createFn(ctx, input)
}
func (m *mockProjectRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Project, error) {
	return m.getByIDFn(ctx, id)
}
func (m *mockProjectRepo) List(ctx context.Context, status *domain.ProjectStatus, limit, offset int) ([]*domain.Project, error) {
	return m.listFn(ctx, status, limit, offset)
}
func (m *mockProjectRepo) Update(ctx context.Context, id uuid.UUID, input domain.UpdateProjectInput) (*domain.Project, error) {
	return m.updateFn(ctx, id, input)
}
func (m *mockProjectRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return m.deleteFn(ctx, id)
}
func (m *mockProjectRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.ProjectStatus) (*domain.Project, error) {
	return m.updateStatusFn(ctx, id, status)
}
func (m *mockProjectRepo) UpdateWorkingBranch(ctx context.Context, id uuid.UUID, branch *string) (*domain.Project, error) {
	return m.updateWorkingBranchFn(ctx, id, branch)
}
func (m *mockProjectRepo) ExistsByName(ctx context.Context, name string) (bool, error) {
	if m.existsByNameFn != nil {
		return m.existsByNameFn(ctx, name)
	}
	return false, nil
}

// --- tests ---

func TestProjectService_Create(t *testing.T) {
	ctx := context.Background()
	want := &domain.Project{ID: uuid.New(), Name: "test"}

	tests := []struct {
		name        string
		nameExists  bool
		nameCheckErr error
		repoErr     error
		wantErr     bool
		wantSentinel error
	}{
		{"happy path", false, nil, nil, false, nil},
		{"duplicate name", true, nil, nil, true, service.ErrDuplicateProjectName},
		{"name check error", false, errors.New("db error"), nil, true, nil},
		{"create repo error", false, nil, errors.New("db error"), true, nil},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := &mockProjectRepo{
				existsByNameFn: func(_ context.Context, _ string) (bool, error) {
					return tc.nameExists, tc.nameCheckErr
				},
				createFn: func(_ context.Context, _ domain.CreateProjectInput) (*domain.Project, error) {
					if tc.repoErr != nil {
						return nil, tc.repoErr
					}
					return want, nil
				},
			}
			svc := service.NewProjectService(repo)
			got, err := svc.Create(ctx, domain.CreateProjectInput{Name: "test"})
			if tc.wantErr {
				require.Error(t, err)
				if tc.wantSentinel != nil {
					assert.True(t, errors.Is(err, tc.wantSentinel))
				}
			} else {
				require.NoError(t, err)
				assert.Equal(t, want, got)
			}
		})
	}
}

func TestProjectService_GetByID(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()
	want := &domain.Project{ID: id}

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
			repo := &mockProjectRepo{
				getByIDFn: func(_ context.Context, _ uuid.UUID) (*domain.Project, error) {
					if tc.repoErr != nil {
						return nil, tc.repoErr
					}
					return want, nil
				},
			}
			svc := service.NewProjectService(repo)
			got, err := svc.GetByID(ctx, id)
			if tc.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "service/project: GetByID")
			} else {
				require.NoError(t, err)
				assert.Equal(t, want, got)
			}
		})
	}
}

func TestProjectService_List(t *testing.T) {
	ctx := context.Background()
	want := []*domain.Project{{ID: uuid.New()}}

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
			repo := &mockProjectRepo{
				listFn: func(_ context.Context, _ *domain.ProjectStatus, _, _ int) ([]*domain.Project, error) {
					if tc.repoErr != nil {
						return nil, tc.repoErr
					}
					return want, nil
				},
			}
			svc := service.NewProjectService(repo)
			got, err := svc.List(ctx, nil, 200, 0)
			if tc.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "service/project: List")
			} else {
				require.NoError(t, err)
				assert.Equal(t, want, got)
			}
		})
	}
}

func TestProjectService_Update(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()
	want := &domain.Project{ID: id, Name: "updated"}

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
			repo := &mockProjectRepo{
				updateFn: func(_ context.Context, _ uuid.UUID, _ domain.UpdateProjectInput) (*domain.Project, error) {
					if tc.repoErr != nil {
						return nil, tc.repoErr
					}
					return want, nil
				},
			}
			svc := service.NewProjectService(repo)
			got, err := svc.Update(ctx, id, domain.UpdateProjectInput{Name: "updated"})
			if tc.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "service/project: Update")
			} else {
				require.NoError(t, err)
				assert.Equal(t, want, got)
			}
		})
	}
}

func TestProjectService_Delete(t *testing.T) {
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
			repo := &mockProjectRepo{
				deleteFn: func(_ context.Context, _ uuid.UUID) error {
					return tc.repoErr
				},
			}
			svc := service.NewProjectService(repo)
			err := svc.Delete(ctx, id)
			if tc.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "service/project: Delete")
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestProjectService_UpdateStatus(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()
	want := &domain.Project{ID: id, Status: domain.ProjectStatusActive}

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
			repo := &mockProjectRepo{
				updateStatusFn: func(_ context.Context, _ uuid.UUID, _ domain.ProjectStatus) (*domain.Project, error) {
					if tc.repoErr != nil {
						return nil, tc.repoErr
					}
					return want, nil
				},
			}
			svc := service.NewProjectService(repo)
			got, err := svc.UpdateStatus(ctx, id, domain.ProjectStatusActive)
			if tc.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "service/project: UpdateStatus")
			} else {
				require.NoError(t, err)
				assert.Equal(t, want, got)
			}
		})
	}
}

func TestProjectService_SetWorkingBranch(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()
	branch := "main"
	want := &domain.Project{ID: id, WorkingBranch: &branch}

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
			repo := &mockProjectRepo{
				updateWorkingBranchFn: func(_ context.Context, _ uuid.UUID, _ *string) (*domain.Project, error) {
					if tc.repoErr != nil {
						return nil, tc.repoErr
					}
					return want, nil
				},
			}
			svc := service.NewProjectService(repo)
			got, err := svc.SetWorkingBranch(ctx, id, &branch)
			if tc.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "service/project: SetWorkingBranch")
			} else {
				require.NoError(t, err)
				assert.Equal(t, want, got)
			}
		})
	}
}

func TestProjectService_GetWorkingBranch(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()
	branch := "feature/x"

	tests := []struct {
		name    string
		project *domain.Project
		repoErr error
		want    string
		wantErr bool
	}{
		{"with branch", &domain.Project{ID: id, WorkingBranch: &branch}, nil, branch, false},
		{"nil branch", &domain.Project{ID: id, WorkingBranch: nil}, nil, "", false},
		{"repo error", nil, errors.New("db error"), "", true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := &mockProjectRepo{
				getByIDFn: func(_ context.Context, _ uuid.UUID) (*domain.Project, error) {
					if tc.repoErr != nil {
						return nil, tc.repoErr
					}
					return tc.project, nil
				},
			}
			svc := service.NewProjectService(repo)
			got, err := svc.GetWorkingBranch(ctx, id)
			if tc.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "service/project: GetWorkingBranch")
			} else {
				require.NoError(t, err)
				assert.Equal(t, tc.want, got)
			}
		})
	}
}
