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

func TestGitService_LinkBranch(t *testing.T) {
	ctx := context.Background()
	featureID := uuid.New()
	projectID := uuid.New()
	feature := &domain.Feature{ID: featureID, ProjectID: projectID}
	branchName := "feature/login"
	baseBranch := "main"

	tests := []struct {
		name            string
		updateBranchErr error
		getByIDErr      error
		updateProjErr   error
		wantErr         bool
	}{
		{"happy path", nil, nil, nil, false},
		{"update branch error", errors.New("db error"), nil, nil, true},
		{"get feature error", nil, errors.New("db error"), nil, true},
		{"update project error", nil, nil, errors.New("db error"), true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var updateBranchCalled bool
			var updateProjectCalled bool

			featureRepo := &mockFeatureRepo{
				updateBranchFn: func(_ context.Context, _ uuid.UUID, _, _ *string) (*domain.Feature, error) {
					updateBranchCalled = true
					return feature, tc.updateBranchErr
				},
				getByIDFn: func(_ context.Context, _ uuid.UUID) (*domain.Feature, error) {
					return feature, tc.getByIDErr
				},
			}
			projRepo := &mockProjectRepo{
				updateWorkingBranchFn: func(_ context.Context, _ uuid.UUID, _ *string) (*domain.Project, error) {
					updateProjectCalled = true
					return &domain.Project{ID: projectID}, tc.updateProjErr
				},
			}

			svc := service.NewGitService(featureRepo, projRepo)
			err := svc.LinkBranch(ctx, featureID, branchName, baseBranch)

			if tc.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "service/git: LinkBranch")
			} else {
				require.NoError(t, err)
				assert.True(t, updateBranchCalled, "feature branch update should be called")
				assert.True(t, updateProjectCalled, "project working branch update should be called")
			}
		})
	}
}

func TestGitService_SetCommit(t *testing.T) {
	ctx := context.Background()
	featureID := uuid.New()
	commitHash := "abc123"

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
			featureRepo := &mockFeatureRepo{
				updateCommitFn: func(_ context.Context, _ uuid.UUID, _ string) (*domain.Feature, error) {
					if tc.repoErr != nil {
						return nil, tc.repoErr
					}
					return &domain.Feature{ID: featureID}, nil
				},
			}

			svc := service.NewGitService(featureRepo, nil)
			err := svc.SetCommit(ctx, featureID, commitHash)
			if tc.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "service/git: SetCommit")
			} else {
				require.NoError(t, err)
			}
		})
	}
}
