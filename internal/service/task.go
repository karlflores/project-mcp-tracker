package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/karlf/project-mcp-tracker/internal/domain"
	"github.com/karlf/project-mcp-tracker/internal/repository"
)

// TaskService handles business logic for tasks.
type TaskService struct {
	repo        repository.TaskRepository
	featureRepo repository.FeatureRepository
}

// NewTaskService creates a new TaskService.
func NewTaskService(repo repository.TaskRepository, featureRepo repository.FeatureRepository) *TaskService {
	return &TaskService{repo: repo, featureRepo: featureRepo}
}

func (s *TaskService) Create(ctx context.Context, featureID uuid.UUID, input domain.CreateTaskInput) (*domain.Task, error) {
	if _, err := s.featureRepo.GetByID(ctx, featureID); err != nil {
		return nil, fmt.Errorf("service/task: Create: feature lookup: %w", err)
	}
	t, err := s.repo.Create(ctx, featureID, input)
	if err != nil {
		return nil, fmt.Errorf("service/task: Create: %w", err)
	}
	return t, nil
}

func (s *TaskService) GetByID(ctx context.Context, id uuid.UUID) (*domain.Task, error) {
	t, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("service/task: GetByID: %w", err)
	}
	return t, nil
}

func (s *TaskService) ListByFeature(ctx context.Context, featureID uuid.UUID) ([]*domain.Task, error) {
	list, err := s.repo.ListByFeature(ctx, featureID)
	if err != nil {
		return nil, fmt.Errorf("service/task: ListByFeature: %w", err)
	}
	return list, nil
}

func (s *TaskService) Update(ctx context.Context, id uuid.UUID, input domain.UpdateTaskInput) (*domain.Task, error) {
	t, err := s.repo.Update(ctx, id, input)
	if err != nil {
		return nil, fmt.Errorf("service/task: Update: %w", err)
	}
	return t, nil
}

func (s *TaskService) Delete(ctx context.Context, id uuid.UUID) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("service/task: Delete: %w", err)
	}
	return nil
}

func (s *TaskService) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.TaskStatus) (*domain.Task, error) {
	if !status.Valid() {
		return nil, fmt.Errorf("service/task: UpdateStatus: invalid status %q: %w", status, ErrInvalidStatus)
	}
	t, err := s.repo.UpdateStatus(ctx, id, status)
	if err != nil {
		return nil, fmt.Errorf("service/task: UpdateStatus: %w", err)
	}
	return t, nil
}

func (s *TaskService) BulkUpdateStatus(ctx context.Context, ids []uuid.UUID, status domain.TaskStatus) ([]*domain.Task, error) {
	if !status.Valid() {
		return nil, fmt.Errorf("service/task: BulkUpdateStatus: invalid status %q: %w", status, ErrInvalidStatus)
	}
	tasks, err := s.repo.BulkUpdateStatus(ctx, ids, status)
	if err != nil {
		return nil, fmt.Errorf("service/task: BulkUpdateStatus: %w", err)
	}
	return tasks, nil
}

func (s *TaskService) Move(ctx context.Context, id uuid.UUID, featureID uuid.UUID, targetIndex int) error {
	if err := s.repo.Move(ctx, id, featureID, targetIndex); err != nil {
		return fmt.Errorf("service/task: Move: %w", err)
	}
	return nil
}

func (s *TaskService) BulkReorder(ctx context.Context, featureID uuid.UUID, orderedIDs []uuid.UUID) error {
	if err := s.repo.BulkReorder(ctx, featureID, orderedIDs); err != nil {
		return fmt.Errorf("service/task: BulkReorder: %w", err)
	}
	return nil
}

func (s *TaskService) Search(ctx context.Context, projectID *uuid.UUID, query string, limit, offset int) ([]*domain.TaskSearchResult, error) {
	if query == "" {
		return nil, fmt.Errorf("service/task: Search: query is required")
	}
	results, err := s.repo.Search(ctx, projectID, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("service/task: Search: %w", err)
	}
	return results, nil
}
