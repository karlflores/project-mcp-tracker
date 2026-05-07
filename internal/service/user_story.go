package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/karlf/project-mcp-tracker/internal/domain"
	"github.com/karlf/project-mcp-tracker/internal/repository"
)

// UserStoryService handles business logic for user stories.
type UserStoryService struct {
	repo        repository.UserStoryRepository
	featureRepo repository.FeatureRepository
}

// NewUserStoryService creates a new UserStoryService.
func NewUserStoryService(repo repository.UserStoryRepository, featureRepo repository.FeatureRepository) *UserStoryService {
	return &UserStoryService{repo: repo, featureRepo: featureRepo}
}

func (s *UserStoryService) Create(ctx context.Context, featureID uuid.UUID, input domain.CreateUserStoryInput) (*domain.UserStory, error) {
	if _, err := s.featureRepo.GetByID(ctx, featureID); err != nil {
		return nil, fmt.Errorf("service/user_story: Create: feature lookup: %w", err)
	}
	us, err := s.repo.Create(ctx, featureID, input)
	if err != nil {
		return nil, fmt.Errorf("service/user_story: Create: %w", err)
	}
	return us, nil
}

func (s *UserStoryService) GetByID(ctx context.Context, id uuid.UUID) (*domain.UserStory, error) {
	us, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("service/user_story: GetByID: %w", err)
	}
	return us, nil
}

func (s *UserStoryService) ListByFeature(ctx context.Context, featureID uuid.UUID) ([]*domain.UserStory, error) {
	list, err := s.repo.ListByFeature(ctx, featureID)
	if err != nil {
		return nil, fmt.Errorf("service/user_story: ListByFeature: %w", err)
	}
	return list, nil
}

func (s *UserStoryService) Update(ctx context.Context, id uuid.UUID, input domain.UpdateUserStoryInput) (*domain.UserStory, error) {
	us, err := s.repo.Update(ctx, id, input)
	if err != nil {
		return nil, fmt.Errorf("service/user_story: Update: %w", err)
	}
	return us, nil
}

func (s *UserStoryService) Delete(ctx context.Context, id uuid.UUID) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("service/user_story: Delete: %w", err)
	}
	return nil
}

func (s *UserStoryService) Move(ctx context.Context, id uuid.UUID, targetIndex int) error {
	if err := s.repo.Move(ctx, id, targetIndex); err != nil {
		return fmt.Errorf("service/user_story: Move: %w", err)
	}
	return nil
}

func (s *UserStoryService) BulkReorder(ctx context.Context, featureID uuid.UUID, orderedIDs []uuid.UUID) error {
	if err := s.repo.BulkReorder(ctx, featureID, orderedIDs); err != nil {
		return fmt.Errorf("service/user_story: BulkReorder: %w", err)
	}
	return nil
}
