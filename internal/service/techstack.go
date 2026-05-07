package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/karlf/project-mcp-tracker/internal/domain"
	"github.com/karlf/project-mcp-tracker/internal/repository"
)

// TechStackService handles business logic for tech stack entries.
type TechStackService struct {
	repo        repository.TechStackRepository
	projectRepo repository.ProjectRepository
}

// NewTechStackService creates a new TechStackService.
func NewTechStackService(repo repository.TechStackRepository, projectRepo repository.ProjectRepository) *TechStackService {
	return &TechStackService{repo: repo, projectRepo: projectRepo}
}

func (s *TechStackService) Create(ctx context.Context, projectID uuid.UUID, input domain.CreateTechStackInput) (*domain.TechStackEntry, error) {
	if _, err := s.projectRepo.GetByID(ctx, projectID); err != nil {
		return nil, fmt.Errorf("service/techstack: Create: project lookup: %w", err)
	}
	e, err := s.repo.Create(ctx, projectID, input)
	if err != nil {
		return nil, fmt.Errorf("service/techstack: Create: %w", err)
	}
	return e, nil
}

func (s *TechStackService) GetByID(ctx context.Context, id uuid.UUID) (*domain.TechStackEntry, error) {
	e, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("service/techstack: GetByID: %w", err)
	}
	return e, nil
}

func (s *TechStackService) ListByProject(ctx context.Context, projectID uuid.UUID) ([]*domain.TechStackEntry, error) {
	list, err := s.repo.ListByProject(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("service/techstack: ListByProject: %w", err)
	}
	return list, nil
}

func (s *TechStackService) Update(ctx context.Context, id uuid.UUID, input domain.UpdateTechStackInput) (*domain.TechStackEntry, error) {
	e, err := s.repo.Update(ctx, id, input)
	if err != nil {
		return nil, fmt.Errorf("service/techstack: Update: %w", err)
	}
	return e, nil
}

func (s *TechStackService) Delete(ctx context.Context, id uuid.UUID) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("service/techstack: Delete: %w", err)
	}
	return nil
}

func (s *TechStackService) Move(ctx context.Context, id uuid.UUID, targetIndex int) error {
	if err := s.repo.Move(ctx, id, targetIndex); err != nil {
		return fmt.Errorf("service/techstack: Move: %w", err)
	}
	return nil
}

func (s *TechStackService) BulkReorder(ctx context.Context, projectID uuid.UUID, orderedIDs []uuid.UUID) error {
	if err := s.repo.BulkReorder(ctx, projectID, orderedIDs); err != nil {
		return fmt.Errorf("service/techstack: BulkReorder: %w", err)
	}
	return nil
}
