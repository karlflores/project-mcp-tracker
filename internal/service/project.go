package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/karlf/project-mcp-tracker/internal/domain"
	"github.com/karlf/project-mcp-tracker/internal/repository"
)

// ProjectService handles business logic for projects.
type ProjectService struct {
	repo repository.ProjectRepository
}

// NewProjectService creates a new ProjectService.
func NewProjectService(repo repository.ProjectRepository) *ProjectService {
	return &ProjectService{repo: repo}
}

func (s *ProjectService) Create(ctx context.Context, input domain.CreateProjectInput) (*domain.Project, error) {
	exists, err := s.repo.ExistsByName(ctx, input.Name)
	if err != nil {
		return nil, fmt.Errorf("service/project: Create: name check: %w", err)
	}
	if exists {
		return nil, fmt.Errorf("service/project: Create: %w", ErrDuplicateProjectName)
	}
	p, err := s.repo.Create(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("service/project: Create: %w", err)
	}
	return p, nil
}

func (s *ProjectService) GetByID(ctx context.Context, id uuid.UUID) (*domain.Project, error) {
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("service/project: GetByID: %w", err)
	}
	return p, nil
}

func (s *ProjectService) List(ctx context.Context, status *domain.ProjectStatus, limit, offset int) ([]*domain.Project, error) {
	list, err := s.repo.List(ctx, status, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("service/project: List: %w", err)
	}
	return list, nil
}

func (s *ProjectService) Update(ctx context.Context, id uuid.UUID, input domain.UpdateProjectInput) (*domain.Project, error) {
	p, err := s.repo.Update(ctx, id, input)
	if err != nil {
		return nil, fmt.Errorf("service/project: Update: %w", err)
	}
	return p, nil
}

func (s *ProjectService) Delete(ctx context.Context, id uuid.UUID) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("service/project: Delete: %w", err)
	}
	return nil
}

func (s *ProjectService) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.ProjectStatus) (*domain.Project, error) {
	p, err := s.repo.UpdateStatus(ctx, id, status)
	if err != nil {
		return nil, fmt.Errorf("service/project: UpdateStatus: %w", err)
	}
	return p, nil
}

func (s *ProjectService) SetWorkingBranch(ctx context.Context, id uuid.UUID, branch *string) (*domain.Project, error) {
	p, err := s.repo.UpdateWorkingBranch(ctx, id, branch)
	if err != nil {
		return nil, fmt.Errorf("service/project: SetWorkingBranch: %w", err)
	}
	return p, nil
}

func (s *ProjectService) GetWorkingBranch(ctx context.Context, id uuid.UUID) (string, error) {
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return "", fmt.Errorf("service/project: GetWorkingBranch: %w", err)
	}
	if p.WorkingBranch == nil {
		return "", nil
	}
	return *p.WorkingBranch, nil
}
