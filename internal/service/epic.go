package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/karlf/project-mcp-tracker/internal/domain"
	"github.com/karlf/project-mcp-tracker/internal/repository"
)

// EpicService handles business logic for epics.
type EpicService struct {
	repo        repository.EpicRepository
	projectRepo repository.ProjectRepository
}

// NewEpicService creates a new EpicService.
func NewEpicService(repo repository.EpicRepository, projectRepo repository.ProjectRepository) *EpicService {
	return &EpicService{repo: repo, projectRepo: projectRepo}
}

func (s *EpicService) Create(ctx context.Context, projectID uuid.UUID, input domain.CreateEpicInput) (*domain.Epic, error) {
	if _, err := s.projectRepo.GetByID(ctx, projectID); err != nil {
		return nil, fmt.Errorf("service/epic: Create: project lookup: %w", err)
	}
	e, err := s.repo.Create(ctx, projectID, input)
	if err != nil {
		return nil, fmt.Errorf("service/epic: Create: %w", err)
	}
	return e, nil
}

func (s *EpicService) GetByID(ctx context.Context, id uuid.UUID) (*domain.Epic, error) {
	e, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("service/epic: GetByID: %w", err)
	}
	return e, nil
}

func (s *EpicService) ListByProject(ctx context.Context, projectID uuid.UUID) ([]*domain.Epic, error) {
	list, err := s.repo.ListByProject(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("service/epic: ListByProject: %w", err)
	}
	return list, nil
}

func (s *EpicService) Update(ctx context.Context, id uuid.UUID, input domain.UpdateEpicInput) (*domain.Epic, error) {
	e, err := s.repo.Update(ctx, id, input)
	if err != nil {
		return nil, fmt.Errorf("service/epic: Update: %w", err)
	}
	return e, nil
}

func (s *EpicService) Delete(ctx context.Context, id uuid.UUID) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("service/epic: Delete: %w", err)
	}
	return nil
}

func (s *EpicService) Move(ctx context.Context, id uuid.UUID, targetIndex int) error {
	if targetIndex < 1 {
		return fmt.Errorf("service/epic: Move: targetIndex must be >= 1: %w", ErrInvalidStatus)
	}
	if err := s.repo.Move(ctx, id, targetIndex); err != nil {
		return fmt.Errorf("service/epic: Move: %w", err)
	}
	return nil
}

func (s *EpicService) BulkReorder(ctx context.Context, projectID uuid.UUID, orderedIDs []uuid.UUID) error {
	if err := s.repo.BulkReorder(ctx, projectID, orderedIDs); err != nil {
		return fmt.Errorf("service/epic: BulkReorder: %w", err)
	}
	return nil
}

func (s *EpicService) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.EpicStatus) (*domain.Epic, error) {
	if !status.Valid() {
		return nil, fmt.Errorf("service/epic: UpdateStatus: invalid status %q: %w", status, ErrInvalidStatus)
	}
	e, err := s.repo.UpdateStatus(ctx, id, status)
	if err != nil {
		return nil, fmt.Errorf("service/epic: UpdateStatus: %w", err)
	}
	return e, nil
}
