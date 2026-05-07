package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/karlf/project-mcp-tracker/internal/repository"
)

// GitService handles git-related operations for features and projects.
type GitService struct {
	featureRepo repository.FeatureRepository
	projectRepo repository.ProjectRepository
}

// NewGitService creates a new GitService.
func NewGitService(featureRepo repository.FeatureRepository, projectRepo repository.ProjectRepository) *GitService {
	return &GitService{featureRepo: featureRepo, projectRepo: projectRepo}
}

// LinkBranch sets the branch name on a feature and updates the project working branch.
func (s *GitService) LinkBranch(ctx context.Context, featureID uuid.UUID, branchName, baseBranch string) error {
	if _, err := s.featureRepo.UpdateBranch(ctx, featureID, &branchName, &baseBranch); err != nil {
		return fmt.Errorf("service/git: LinkBranch: update feature branch: %w", err)
	}

	// Look up the feature to get the project ID.
	feature, err := s.featureRepo.GetByID(ctx, featureID)
	if err != nil {
		return fmt.Errorf("service/git: LinkBranch: get feature: %w", err)
	}

	if _, err := s.projectRepo.UpdateWorkingBranch(ctx, feature.ProjectID, &branchName); err != nil {
		return fmt.Errorf("service/git: LinkBranch: update project working branch: %w", err)
	}

	return nil
}

// SetCommit records a commit hash on a feature.
func (s *GitService) SetCommit(ctx context.Context, featureID uuid.UUID, commitHash string) error {
	if _, err := s.featureRepo.UpdateCommit(ctx, featureID, commitHash); err != nil {
		return fmt.Errorf("service/git: SetCommit: %w", err)
	}
	return nil
}
