package tools_test

import (
	"context"

	"github.com/google/uuid"

	"github.com/karlf/project-mcp-tracker/internal/domain"
)

// --- testProjectRepo ---

type testProjectRepo struct {
	createFn              func(ctx context.Context, input domain.CreateProjectInput) (*domain.Project, error)
	getByIDFn             func(ctx context.Context, id uuid.UUID) (*domain.Project, error)
	listFn                func(ctx context.Context, status *domain.ProjectStatus, limit, offset int) ([]*domain.Project, error)
	updateFn              func(ctx context.Context, id uuid.UUID, input domain.UpdateProjectInput) (*domain.Project, error)
	deleteFn              func(ctx context.Context, id uuid.UUID) error
	updateStatusFn        func(ctx context.Context, id uuid.UUID, status domain.ProjectStatus) (*domain.Project, error)
	setWorkingBranchFn    func(ctx context.Context, id uuid.UUID, branch *string) (*domain.Project, error)
	updateWorkingBranchFn func(ctx context.Context, id uuid.UUID, branch *string) (*domain.Project, error)
}

func (r *testProjectRepo) Create(ctx context.Context, input domain.CreateProjectInput) (*domain.Project, error) {
	if r.createFn != nil {
		return r.createFn(ctx, input)
	}
	return &domain.Project{}, nil
}
func (r *testProjectRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Project, error) {
	if r.getByIDFn != nil {
		return r.getByIDFn(ctx, id)
	}
	return &domain.Project{ID: id}, nil
}
func (r *testProjectRepo) List(ctx context.Context, status *domain.ProjectStatus, limit, offset int) ([]*domain.Project, error) {
	if r.listFn != nil {
		return r.listFn(ctx, status, limit, offset)
	}
	return nil, nil
}
func (r *testProjectRepo) Update(ctx context.Context, id uuid.UUID, input domain.UpdateProjectInput) (*domain.Project, error) {
	if r.updateFn != nil {
		return r.updateFn(ctx, id, input)
	}
	return &domain.Project{ID: id}, nil
}
func (r *testProjectRepo) Delete(ctx context.Context, id uuid.UUID) error {
	if r.deleteFn != nil {
		return r.deleteFn(ctx, id)
	}
	return nil
}
func (r *testProjectRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.ProjectStatus) (*domain.Project, error) {
	if r.updateStatusFn != nil {
		return r.updateStatusFn(ctx, id, status)
	}
	return &domain.Project{ID: id}, nil
}
func (r *testProjectRepo) UpdateWorkingBranch(ctx context.Context, id uuid.UUID, branch *string) (*domain.Project, error) {
	if r.updateWorkingBranchFn != nil {
		return r.updateWorkingBranchFn(ctx, id, branch)
	}
	if r.setWorkingBranchFn != nil {
		return r.setWorkingBranchFn(ctx, id, branch)
	}
	return &domain.Project{ID: id, WorkingBranch: branch}, nil
}
func (r *testProjectRepo) ExistsByName(_ context.Context, _ string) (bool, error) { return false, nil }

// --- noopProjectRepo ---

type noopProjectRepo struct{}

func (noopProjectRepo) Create(_ context.Context, _ domain.CreateProjectInput) (*domain.Project, error) {
	return &domain.Project{}, nil
}
func (noopProjectRepo) GetByID(_ context.Context, id uuid.UUID) (*domain.Project, error) {
	return &domain.Project{ID: id}, nil
}
func (noopProjectRepo) List(_ context.Context, _ *domain.ProjectStatus, _, _ int) ([]*domain.Project, error) {
	return nil, nil
}
func (noopProjectRepo) Update(_ context.Context, id uuid.UUID, _ domain.UpdateProjectInput) (*domain.Project, error) {
	return &domain.Project{ID: id}, nil
}
func (noopProjectRepo) Delete(_ context.Context, _ uuid.UUID) error { return nil }
func (noopProjectRepo) UpdateStatus(_ context.Context, id uuid.UUID, _ domain.ProjectStatus) (*domain.Project, error) {
	return &domain.Project{ID: id}, nil
}
func (noopProjectRepo) UpdateWorkingBranch(_ context.Context, id uuid.UUID, branch *string) (*domain.Project, error) {
	return &domain.Project{ID: id, WorkingBranch: branch}, nil
}
func (noopProjectRepo) ExistsByName(_ context.Context, _ string) (bool, error) { return false, nil }

// --- testGoalRepo ---

type testGoalRepo struct {
	listByProjectFn func(ctx context.Context, projectID uuid.UUID) ([]*domain.ProjectGoal, error)
	markAchievedFn  func(ctx context.Context, id uuid.UUID, achieved bool) (*domain.ProjectGoal, error)
}

func (r *testGoalRepo) Create(_ context.Context, _ uuid.UUID, _ domain.CreateGoalInput) (*domain.ProjectGoal, error) {
	return &domain.ProjectGoal{}, nil
}
func (r *testGoalRepo) GetByID(_ context.Context, id uuid.UUID) (*domain.ProjectGoal, error) {
	return &domain.ProjectGoal{ID: id}, nil
}
func (r *testGoalRepo) ListByProject(ctx context.Context, projectID uuid.UUID) ([]*domain.ProjectGoal, error) {
	if r.listByProjectFn != nil {
		return r.listByProjectFn(ctx, projectID)
	}
	return nil, nil
}
func (r *testGoalRepo) Update(_ context.Context, id uuid.UUID, _ domain.UpdateGoalInput) (*domain.ProjectGoal, error) {
	return &domain.ProjectGoal{ID: id}, nil
}
func (r *testGoalRepo) Delete(_ context.Context, _ uuid.UUID) error { return nil }
func (r *testGoalRepo) MarkAchieved(ctx context.Context, id uuid.UUID, achieved bool) (*domain.ProjectGoal, error) {
	if r.markAchievedFn != nil {
		return r.markAchievedFn(ctx, id, achieved)
	}
	return &domain.ProjectGoal{ID: id, Achieved: achieved}, nil
}
func (r *testGoalRepo) Move(_ context.Context, _ uuid.UUID, _ int) error                { return nil }
func (r *testGoalRepo) BulkReorder(_ context.Context, _ uuid.UUID, _ []uuid.UUID) error { return nil }

// --- noopEpicRepo ---

type noopEpicRepo struct{}

func (noopEpicRepo) Create(_ context.Context, _ uuid.UUID, _ domain.CreateEpicInput) (*domain.Epic, error) {
	return &domain.Epic{}, nil
}
func (noopEpicRepo) GetByID(_ context.Context, id uuid.UUID) (*domain.Epic, error) {
	return &domain.Epic{ID: id}, nil
}
func (noopEpicRepo) ListByProject(_ context.Context, _ uuid.UUID) ([]*domain.Epic, error) {
	return nil, nil
}
func (noopEpicRepo) Update(_ context.Context, id uuid.UUID, _ domain.UpdateEpicInput) (*domain.Epic, error) {
	return &domain.Epic{ID: id}, nil
}
func (noopEpicRepo) Delete(_ context.Context, _ uuid.UUID) error { return nil }
func (noopEpicRepo) UpdateStatus(_ context.Context, id uuid.UUID, status domain.EpicStatus) (*domain.Epic, error) {
	return &domain.Epic{ID: id, Status: status}, nil
}
func (noopEpicRepo) Move(_ context.Context, _ uuid.UUID, _ int) error                { return nil }
func (noopEpicRepo) BulkReorder(_ context.Context, _ uuid.UUID, _ []uuid.UUID) error { return nil }

// --- noopFeatureRepo ---

type noopFeatureRepo struct{}

func (noopFeatureRepo) Create(_ context.Context, _ uuid.UUID, _ domain.CreateFeatureInput) (*domain.Feature, error) {
	return &domain.Feature{}, nil
}
func (noopFeatureRepo) GetByID(_ context.Context, id uuid.UUID) (*domain.Feature, error) {
	return &domain.Feature{ID: id}, nil
}
func (noopFeatureRepo) ListByProject(_ context.Context, _ uuid.UUID, _ *uuid.UUID, _ *domain.FeatureStatus, _ *domain.FeatureType) ([]*domain.Feature, error) {
	return nil, nil
}
func (noopFeatureRepo) Update(_ context.Context, id uuid.UUID, _ domain.UpdateFeatureInput) (*domain.Feature, error) {
	return &domain.Feature{ID: id}, nil
}
func (noopFeatureRepo) Delete(_ context.Context, _ uuid.UUID) error { return nil }
func (noopFeatureRepo) UpdateStatus(_ context.Context, id uuid.UUID, status domain.FeatureStatus) (*domain.Feature, error) {
	return &domain.Feature{ID: id, Status: status}, nil
}
func (noopFeatureRepo) UpdateBranch(_ context.Context, id uuid.UUID, branchName, baseBranch *string) (*domain.Feature, error) {
	return &domain.Feature{ID: id, BranchName: branchName, BaseBranch: baseBranch}, nil
}
func (noopFeatureRepo) UpdateCommit(_ context.Context, id uuid.UUID, commitHash string) (*domain.Feature, error) {
	return &domain.Feature{ID: id, CommitHash: &commitHash}, nil
}
func (noopFeatureRepo) Move(_ context.Context, _ uuid.UUID, _ uuid.UUID, _ int) error   { return nil }
func (noopFeatureRepo) BulkReorder(_ context.Context, _ uuid.UUID, _ []uuid.UUID) error { return nil }
func (noopFeatureRepo) Search(_ context.Context, _ *uuid.UUID, _ string, _, _ int) ([]*domain.Feature, error) {
	return nil, nil
}

// --- noopTaskRepo ---

type noopTaskRepo struct{}

func (noopTaskRepo) Create(_ context.Context, _ uuid.UUID, _ domain.CreateTaskInput) (*domain.Task, error) {
	return &domain.Task{}, nil
}
func (noopTaskRepo) GetByID(_ context.Context, id uuid.UUID) (*domain.Task, error) {
	return &domain.Task{ID: id}, nil
}
func (noopTaskRepo) ListByFeature(_ context.Context, _ uuid.UUID) ([]*domain.Task, error) {
	return nil, nil
}
func (noopTaskRepo) Update(_ context.Context, id uuid.UUID, _ domain.UpdateTaskInput) (*domain.Task, error) {
	return &domain.Task{ID: id}, nil
}
func (noopTaskRepo) Delete(_ context.Context, _ uuid.UUID) error { return nil }
func (noopTaskRepo) UpdateStatus(_ context.Context, id uuid.UUID, status domain.TaskStatus) (*domain.Task, error) {
	return &domain.Task{ID: id, Status: status}, nil
}
func (noopTaskRepo) BulkUpdateStatus(_ context.Context, _ []uuid.UUID, status domain.TaskStatus) ([]*domain.Task, error) {
	return nil, nil
}
func (noopTaskRepo) Move(_ context.Context, _ uuid.UUID, _ uuid.UUID, _ int) error   { return nil }
func (noopTaskRepo) BulkReorder(_ context.Context, _ uuid.UUID, _ []uuid.UUID) error { return nil }
func (noopTaskRepo) Search(_ context.Context, _ *uuid.UUID, _ string, _, _ int) ([]*domain.TaskSearchResult, error) {
	return nil, nil
}

// --- testDecisionRepo ---

type testDecisionRepo struct {
	getByIDFn       func(ctx context.Context, id uuid.UUID) (*domain.Decision, error)
	listByProjectFn func(ctx context.Context, projectID uuid.UUID, status *domain.DecisionStatus) ([]*domain.Decision, error)
	updateStatusFn  func(ctx context.Context, id uuid.UUID, status domain.DecisionStatus, outcome, rationale *string) (*domain.Decision, error)
}

func (r *testDecisionRepo) Create(_ context.Context, _ uuid.UUID, _ domain.CreateDecisionInput) (*domain.Decision, error) {
	return &domain.Decision{}, nil
}
func (r *testDecisionRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Decision, error) {
	if r.getByIDFn != nil {
		return r.getByIDFn(ctx, id)
	}
	return &domain.Decision{ID: id, Status: domain.DecisionStatusOpen}, nil
}
func (r *testDecisionRepo) ListByProject(ctx context.Context, projectID uuid.UUID, status *domain.DecisionStatus) ([]*domain.Decision, error) {
	if r.listByProjectFn != nil {
		return r.listByProjectFn(ctx, projectID, status)
	}
	return nil, nil
}
func (r *testDecisionRepo) Update(_ context.Context, id uuid.UUID, _ domain.CreateDecisionInput) (*domain.Decision, error) {
	return &domain.Decision{ID: id}, nil
}
func (r *testDecisionRepo) Delete(_ context.Context, _ uuid.UUID) error { return nil }
func (r *testDecisionRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.DecisionStatus, outcome, rationale *string) (*domain.Decision, error) {
	if r.updateStatusFn != nil {
		return r.updateStatusFn(ctx, id, status, outcome, rationale)
	}
	return &domain.Decision{ID: id, Status: status, Outcome: outcome, Rationale: rationale}, nil
}
