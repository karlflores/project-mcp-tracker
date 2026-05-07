package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/karlf/project-mcp-tracker/internal/domain"
	"github.com/karlf/project-mcp-tracker/internal/repository"
)

type GapService struct {
	repo        repository.GapRepository
	projectRepo repository.ProjectRepository
}

func NewGapService(repo repository.GapRepository, projectRepo repository.ProjectRepository) *GapService {
	return &GapService{repo: repo, projectRepo: projectRepo}
}

func (s *GapService) Create(ctx context.Context, projectID uuid.UUID, in domain.CreateGapInput) (*domain.Gap, error) {
	if in.Title == "" {
		return nil, fmt.Errorf("service/gap: Create: title is required")
	}
	if _, err := s.projectRepo.GetByID(ctx, projectID); err != nil {
		return nil, fmt.Errorf("service/gap: Create: project lookup: %w", err)
	}
	g, err := s.repo.Create(ctx, projectID, in)
	if err != nil {
		return nil, fmt.Errorf("service/gap: Create: %w", err)
	}
	return g, nil
}

func (s *GapService) GetByID(ctx context.Context, id uuid.UUID) (*domain.Gap, error) {
	g, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("service/gap: GetByID: %w", err)
	}
	return g, nil
}

func (s *GapService) ListByProject(ctx context.Context, projectID uuid.UUID, filter domain.GapFilter, limit, offset int) ([]*domain.Gap, error) {
	gaps, err := s.repo.ListByProject(ctx, projectID, filter, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("service/gap: ListByProject: %w", err)
	}
	return gaps, nil
}

func (s *GapService) Update(ctx context.Context, id uuid.UUID, in domain.UpdateGapInput) (*domain.Gap, error) {
	if in.Title == "" {
		return nil, fmt.Errorf("service/gap: Update: title is required")
	}
	g, err := s.repo.Update(ctx, id, in)
	if err != nil {
		return nil, fmt.Errorf("service/gap: Update: %w", err)
	}
	return g, nil
}

func (s *GapService) Delete(ctx context.Context, id uuid.UUID) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("service/gap: Delete: %w", err)
	}
	return nil
}

func (s *GapService) Acknowledge(ctx context.Context, id uuid.UUID) (*domain.Gap, error) {
	g, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("service/gap: Acknowledge: %w", err)
	}
	in := domain.UpdateGapInput{
		Title: g.Title, Description: g.Description,
		Kind: g.Kind, Priority: g.Priority, Status: domain.GapStatusAcknowledged,
		FeatureID: g.FeatureID, TaskID: g.TaskID, UserStoryID: g.UserStoryID, EpicID: g.EpicID,
	}
	updated, err := s.repo.Update(ctx, id, in)
	if err != nil {
		return nil, fmt.Errorf("service/gap: Acknowledge: %w", err)
	}
	return updated, nil
}

func (s *GapService) Resolve(ctx context.Context, id uuid.UUID) (*domain.Gap, error) {
	g, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("service/gap: Resolve: %w", err)
	}
	in := domain.UpdateGapInput{
		Title: g.Title, Description: g.Description,
		Kind: g.Kind, Priority: g.Priority, Status: domain.GapStatusResolved,
		FeatureID: g.FeatureID, TaskID: g.TaskID, UserStoryID: g.UserStoryID, EpicID: g.EpicID,
	}
	updated, err := s.repo.Update(ctx, id, in)
	if err != nil {
		return nil, fmt.Errorf("service/gap: Resolve: %w", err)
	}
	return updated, nil
}
