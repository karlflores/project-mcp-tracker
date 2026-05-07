package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/karlf/project-mcp-tracker/internal/domain"
	"github.com/karlf/project-mcp-tracker/internal/repository"
)

// FeatureService handles business logic for features.
type FeatureService struct {
	repo        repository.FeatureRepository
	projectRepo repository.ProjectRepository
	epicRepo    repository.EpicRepository
}

// NewFeatureService creates a new FeatureService.
func NewFeatureService(repo repository.FeatureRepository, projectRepo repository.ProjectRepository, epicRepo repository.EpicRepository) *FeatureService {
	return &FeatureService{repo: repo, projectRepo: projectRepo, epicRepo: epicRepo}
}

func (s *FeatureService) Create(ctx context.Context, projectID uuid.UUID, input domain.CreateFeatureInput) (*domain.Feature, error) {
	if _, err := s.projectRepo.GetByID(ctx, projectID); err != nil {
		return nil, fmt.Errorf("service/feature: Create: project lookup: %w", err)
	}
	f, err := s.repo.Create(ctx, projectID, input)
	if err != nil {
		return nil, fmt.Errorf("service/feature: Create: %w", err)
	}
	return f, nil
}

func (s *FeatureService) GetByID(ctx context.Context, id uuid.UUID) (*domain.Feature, error) {
	f, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("service/feature: GetByID: %w", err)
	}
	return f, nil
}

func (s *FeatureService) ListByProject(ctx context.Context, projectID uuid.UUID, epicID *uuid.UUID, status *domain.FeatureStatus, ftype *domain.FeatureType) ([]*domain.Feature, error) {
	list, err := s.repo.ListByProject(ctx, projectID, epicID, status, ftype)
	if err != nil {
		return nil, fmt.Errorf("service/feature: ListByProject: %w", err)
	}
	return list, nil
}

func (s *FeatureService) Update(ctx context.Context, id uuid.UUID, input domain.UpdateFeatureInput) (*domain.Feature, error) {
	f, err := s.repo.Update(ctx, id, input)
	if err != nil {
		return nil, fmt.Errorf("service/feature: Update: %w", err)
	}
	return f, nil
}

func (s *FeatureService) Delete(ctx context.Context, id uuid.UUID) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("service/feature: Delete: %w", err)
	}
	return nil
}

func (s *FeatureService) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.FeatureStatus) (*domain.Feature, error) {
	if !status.Valid() {
		return nil, fmt.Errorf("service/feature: UpdateStatus: invalid status %q: %w", status, ErrInvalidStatus)
	}
	f, err := s.repo.UpdateStatus(ctx, id, status)
	if err != nil {
		return nil, fmt.Errorf("service/feature: UpdateStatus: %w", err)
	}
	return f, nil
}

func (s *FeatureService) Move(ctx context.Context, id uuid.UUID, projectID uuid.UUID, targetIndex int) error {
	if err := s.repo.Move(ctx, id, projectID, targetIndex); err != nil {
		return fmt.Errorf("service/feature: Move: %w", err)
	}
	return nil
}

func (s *FeatureService) BulkReorder(ctx context.Context, projectID uuid.UUID, orderedIDs []uuid.UUID) error {
	if err := s.repo.BulkReorder(ctx, projectID, orderedIDs); err != nil {
		return fmt.Errorf("service/feature: BulkReorder: %w", err)
	}
	return nil
}

func (s *FeatureService) Search(ctx context.Context, projectID *uuid.UUID, query string, limit, offset int) ([]*domain.Feature, error) {
	if query == "" {
		return nil, fmt.Errorf("service/feature: Search: query is required")
	}
	results, err := s.repo.Search(ctx, projectID, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("service/feature: Search: %w", err)
	}
	return results, nil
}
