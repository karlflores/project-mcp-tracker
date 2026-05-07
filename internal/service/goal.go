package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/karlf/project-mcp-tracker/internal/domain"
	"github.com/karlf/project-mcp-tracker/internal/repository"
)

// GoalService handles business logic for project goals.
type GoalService struct {
	repo        repository.GoalRepository
	projectRepo repository.ProjectRepository
}

// NewGoalService creates a new GoalService.
func NewGoalService(repo repository.GoalRepository, projectRepo repository.ProjectRepository) *GoalService {
	return &GoalService{repo: repo, projectRepo: projectRepo}
}

func (s *GoalService) Create(ctx context.Context, projectID uuid.UUID, input domain.CreateGoalInput) (*domain.ProjectGoal, error) {
	if _, err := s.projectRepo.GetByID(ctx, projectID); err != nil {
		return nil, fmt.Errorf("service/goal: Create: project lookup: %w", err)
	}
	g, err := s.repo.Create(ctx, projectID, input)
	if err != nil {
		return nil, fmt.Errorf("service/goal: Create: %w", err)
	}
	return g, nil
}

func (s *GoalService) GetByID(ctx context.Context, projectID, id uuid.UUID) (*domain.ProjectGoal, error) {
	g, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("service/goal: GetByID: %w", err)
	}
	if g.ProjectID != projectID {
		return nil, fmt.Errorf("service/goal: GetByID: %w", ErrNotFound)
	}
	return g, nil
}

func (s *GoalService) ListByProject(ctx context.Context, projectID uuid.UUID) ([]*domain.ProjectGoal, error) {
	list, err := s.repo.ListByProject(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("service/goal: ListByProject: %w", err)
	}
	return list, nil
}

func (s *GoalService) Update(ctx context.Context, id uuid.UUID, input domain.UpdateGoalInput) (*domain.ProjectGoal, error) {
	g, err := s.repo.Update(ctx, id, input)
	if err != nil {
		return nil, fmt.Errorf("service/goal: Update: %w", err)
	}
	return g, nil
}

func (s *GoalService) Delete(ctx context.Context, id uuid.UUID) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("service/goal: Delete: %w", err)
	}
	return nil
}

func (s *GoalService) MarkAchieved(ctx context.Context, id uuid.UUID, achieved bool) (*domain.ProjectGoal, error) {
	g, err := s.repo.MarkAchieved(ctx, id, achieved)
	if err != nil {
		return nil, fmt.Errorf("service/goal: MarkAchieved: %w", err)
	}
	return g, nil
}

func (s *GoalService) Move(ctx context.Context, id uuid.UUID, targetIndex int) error {
	if err := s.repo.Move(ctx, id, targetIndex); err != nil {
		return fmt.Errorf("service/goal: Move: %w", err)
	}
	return nil
}

func (s *GoalService) BulkReorder(ctx context.Context, projectID uuid.UUID, orderedIDs []uuid.UUID) error {
	if err := s.repo.BulkReorder(ctx, projectID, orderedIDs); err != nil {
		return fmt.Errorf("service/goal: BulkReorder: %w", err)
	}
	return nil
}
