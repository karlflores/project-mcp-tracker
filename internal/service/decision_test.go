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

type mockDecisionRepo struct {
	createFn        func(ctx context.Context, projectID uuid.UUID, input domain.CreateDecisionInput) (*domain.Decision, error)
	getByIDFn       func(ctx context.Context, id uuid.UUID) (*domain.Decision, error)
	listByProjectFn func(ctx context.Context, projectID uuid.UUID, status *domain.DecisionStatus) ([]*domain.Decision, error)
	updateFn        func(ctx context.Context, id uuid.UUID, input domain.CreateDecisionInput) (*domain.Decision, error)
	deleteFn        func(ctx context.Context, id uuid.UUID) error
	updateStatusFn  func(ctx context.Context, id uuid.UUID, status domain.DecisionStatus, outcome, rationale *string) (*domain.Decision, error)
}

func (m *mockDecisionRepo) Create(ctx context.Context, projectID uuid.UUID, input domain.CreateDecisionInput) (*domain.Decision, error) {
	return m.createFn(ctx, projectID, input)
}
func (m *mockDecisionRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Decision, error) {
	return m.getByIDFn(ctx, id)
}
func (m *mockDecisionRepo) ListByProject(ctx context.Context, projectID uuid.UUID, status *domain.DecisionStatus) ([]*domain.Decision, error) {
	return m.listByProjectFn(ctx, projectID, status)
}
func (m *mockDecisionRepo) Update(ctx context.Context, id uuid.UUID, input domain.CreateDecisionInput) (*domain.Decision, error) {
	return m.updateFn(ctx, id, input)
}
func (m *mockDecisionRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return m.deleteFn(ctx, id)
}
func (m *mockDecisionRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.DecisionStatus, outcome, rationale *string) (*domain.Decision, error) {
	return m.updateStatusFn(ctx, id, status, outcome, rationale)
}

// --- tests ---

func TestDecisionService_Create(t *testing.T) {
	ctx := context.Background()
	projectID := uuid.New()
	want := &domain.Decision{ID: uuid.New(), ProjectID: projectID}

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
			repo := &mockDecisionRepo{
				createFn: func(_ context.Context, _ uuid.UUID, _ domain.CreateDecisionInput) (*domain.Decision, error) {
					return want, tc.repoErr
				},
			}
			svc := service.NewDecisionService(repo, projRepo)
			got, err := svc.Create(ctx, projectID, domain.CreateDecisionInput{Title: "Decision"})
			if tc.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Equal(t, want, got)
			}
		})
	}
}

func TestDecisionService_GetByID(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()
	want := &domain.Decision{ID: id}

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
			repo := &mockDecisionRepo{
				getByIDFn: func(_ context.Context, _ uuid.UUID) (*domain.Decision, error) {
					if tc.repoErr != nil {
						return nil, tc.repoErr
					}
					return want, nil
				},
			}
			svc := service.NewDecisionService(repo, nil)
			got, err := svc.GetByID(ctx, id)
			if tc.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "service/decision: GetByID")
			} else {
				require.NoError(t, err)
				assert.Equal(t, want, got)
			}
		})
	}
}

func TestDecisionService_Resolve(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()

	openDecision := &domain.Decision{ID: id, Status: domain.DecisionStatusOpen}
	decidedDecision := &domain.Decision{ID: id, Status: domain.DecisionStatusDecided}
	deferredDecision := &domain.Decision{ID: id, Status: domain.DecisionStatusDeferred}

	tests := []struct {
		name        string
		getDecision *domain.Decision
		getErr      error
		updateErr   error
		wantErr     bool
		wantStatus  bool // true = check invalid status error
	}{
		{"happy path", openDecision, nil, nil, false, false},
		{"already decided", decidedDecision, nil, nil, true, true},
		{"already deferred", deferredDecision, nil, nil, true, true},
		{"get error", nil, errors.New("db error"), nil, true, false},
		{"update error", openDecision, nil, errors.New("db error"), true, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			resolved := &domain.Decision{ID: id, Status: domain.DecisionStatusDecided}
			repo := &mockDecisionRepo{
				getByIDFn: func(_ context.Context, _ uuid.UUID) (*domain.Decision, error) {
					return tc.getDecision, tc.getErr
				},
				updateStatusFn: func(_ context.Context, _ uuid.UUID, _ domain.DecisionStatus, _, _ *string) (*domain.Decision, error) {
					return resolved, tc.updateErr
				},
			}
			svc := service.NewDecisionService(repo, nil)
			got, err := svc.Resolve(ctx, id, "outcome", "rationale")
			if tc.wantErr {
				require.Error(t, err)
				if tc.wantStatus {
					assert.True(t, errors.Is(err, service.ErrInvalidStatus))
				}
			} else {
				require.NoError(t, err)
				assert.Equal(t, resolved, got)
			}
		})
	}
}

func TestDecisionService_Defer(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()

	openDecision := &domain.Decision{ID: id, Status: domain.DecisionStatusOpen}
	decidedDecision := &domain.Decision{ID: id, Status: domain.DecisionStatusDecided}

	tests := []struct {
		name        string
		getDecision *domain.Decision
		getErr      error
		updateErr   error
		wantErr     bool
		wantStatus  bool
	}{
		{"happy path", openDecision, nil, nil, false, false},
		{"already decided", decidedDecision, nil, nil, true, true},
		{"get error", nil, errors.New("db error"), nil, true, false},
		{"update error", openDecision, nil, errors.New("db error"), true, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			deferred := &domain.Decision{ID: id, Status: domain.DecisionStatusDeferred}
			repo := &mockDecisionRepo{
				getByIDFn: func(_ context.Context, _ uuid.UUID) (*domain.Decision, error) {
					return tc.getDecision, tc.getErr
				},
				updateStatusFn: func(_ context.Context, _ uuid.UUID, _ domain.DecisionStatus, _, _ *string) (*domain.Decision, error) {
					return deferred, tc.updateErr
				},
			}
			svc := service.NewDecisionService(repo, nil)
			got, err := svc.Defer(ctx, id)
			if tc.wantErr {
				require.Error(t, err)
				if tc.wantStatus {
					assert.True(t, errors.Is(err, service.ErrInvalidStatus))
				}
			} else {
				require.NoError(t, err)
				assert.Equal(t, deferred, got)
			}
		})
	}
}

func TestDecisionService_Reopen(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()

	openDecision := &domain.Decision{ID: id, Status: domain.DecisionStatusOpen}
	decidedDecision := &domain.Decision{ID: id, Status: domain.DecisionStatusDecided}
	deferredDecision := &domain.Decision{ID: id, Status: domain.DecisionStatusDeferred}

	tests := []struct {
		name        string
		getDecision *domain.Decision
		getErr      error
		updateErr   error
		wantErr     bool
		wantStatus  bool
	}{
		{"from decided", decidedDecision, nil, nil, false, false},
		{"from deferred", deferredDecision, nil, nil, false, false},
		{"already open", openDecision, nil, nil, true, true},
		{"get error", nil, errors.New("db error"), nil, true, false},
		{"update error", decidedDecision, nil, errors.New("db error"), true, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			reopened := &domain.Decision{ID: id, Status: domain.DecisionStatusOpen}
			repo := &mockDecisionRepo{
				getByIDFn: func(_ context.Context, _ uuid.UUID) (*domain.Decision, error) {
					return tc.getDecision, tc.getErr
				},
				updateStatusFn: func(_ context.Context, _ uuid.UUID, _ domain.DecisionStatus, _, _ *string) (*domain.Decision, error) {
					return reopened, tc.updateErr
				},
			}
			svc := service.NewDecisionService(repo, nil)
			got, err := svc.Reopen(ctx, id)
			if tc.wantErr {
				require.Error(t, err)
				if tc.wantStatus {
					assert.True(t, errors.Is(err, service.ErrInvalidStatus))
				}
			} else {
				require.NoError(t, err)
				assert.Equal(t, reopened, got)
			}
		})
	}
}
