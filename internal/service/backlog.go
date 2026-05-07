package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/karlf/project-mcp-tracker/internal/domain"
	"github.com/karlf/project-mcp-tracker/internal/repository"
)

// BacklogService handles business logic for backlog items.
type BacklogService struct {
	repo        repository.BacklogRepository
	featureRepo repository.FeatureRepository
	projectRepo repository.ProjectRepository
}

// NewBacklogService creates a new BacklogService.
func NewBacklogService(repo repository.BacklogRepository, featureRepo repository.FeatureRepository, projectRepo repository.ProjectRepository) *BacklogService {
	return &BacklogService{repo: repo, featureRepo: featureRepo, projectRepo: projectRepo}
}

func (s *BacklogService) Add(ctx context.Context, projectID uuid.UUID, input domain.CreateBacklogInput) (*domain.BacklogItem, error) {
	if _, err := s.projectRepo.GetByID(ctx, projectID); err != nil {
		return nil, fmt.Errorf("service/backlog: Add: project lookup: %w", err)
	}
	item, err := s.repo.Create(ctx, projectID, input)
	if err != nil {
		return nil, fmt.Errorf("service/backlog: Add: %w", err)
	}
	return item, nil
}

func (s *BacklogService) GetByID(ctx context.Context, id uuid.UUID) (*domain.BacklogItem, error) {
	item, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("service/backlog: GetByID: %w", err)
	}
	return item, nil
}

func (s *BacklogService) ListByProject(ctx context.Context, projectID uuid.UUID, status *domain.BacklogStatus, btype *domain.BacklogType, priority *domain.Priority, limit, offset int) ([]*domain.BacklogItem, error) {
	list, err := s.repo.ListByProject(ctx, projectID, status, btype, priority, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("service/backlog: ListByProject: %w", err)
	}
	return list, nil
}

func (s *BacklogService) Update(ctx context.Context, id uuid.UUID, input domain.UpdateBacklogInput) (*domain.BacklogItem, error) {
	item, err := s.repo.Update(ctx, id, input)
	if err != nil {
		return nil, fmt.Errorf("service/backlog: Update: %w", err)
	}
	return item, nil
}

func (s *BacklogService) Delete(ctx context.Context, id uuid.UUID) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("service/backlog: Delete: %w", err)
	}
	return nil
}

func (s *BacklogService) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.BacklogStatus) (*domain.BacklogItem, error) {
	item, err := s.repo.UpdateStatus(ctx, id, status)
	if err != nil {
		return nil, fmt.Errorf("service/backlog: UpdateStatus: %w", err)
	}
	return item, nil
}

// Promote creates a Feature from the BacklogItem, marks the backlog item resolved, and returns the new Feature.
func (s *BacklogService) Promote(ctx context.Context, id uuid.UUID) (*domain.Feature, error) {
	item, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("service/backlog: Promote: %w", err)
	}

	featureInput := domain.CreateFeatureInput{
		Type:        domain.FeatureTypeFeature,
		Name:        item.Title,
		Description: item.Description,
	}
	feature, err := s.featureRepo.Create(ctx, item.ProjectID, featureInput)
	if err != nil {
		return nil, fmt.Errorf("service/backlog: Promote: create feature: %w", err)
	}

	if _, err := s.repo.UpdateStatus(ctx, id, domain.BacklogStatusResolved); err != nil {
		return nil, fmt.Errorf("service/backlog: Promote: update status: %w", err)
	}

	return feature, nil
}
