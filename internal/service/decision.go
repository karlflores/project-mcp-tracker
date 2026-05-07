package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/karlf/project-mcp-tracker/internal/domain"
	"github.com/karlf/project-mcp-tracker/internal/repository"
)

// DecisionService handles business logic for decisions.
type DecisionService struct {
	repo        repository.DecisionRepository
	projectRepo repository.ProjectRepository
}

// NewDecisionService creates a new DecisionService.
func NewDecisionService(repo repository.DecisionRepository, projectRepo repository.ProjectRepository) *DecisionService {
	return &DecisionService{repo: repo, projectRepo: projectRepo}
}

func (s *DecisionService) Create(ctx context.Context, projectID uuid.UUID, input domain.CreateDecisionInput) (*domain.Decision, error) {
	if _, err := s.projectRepo.GetByID(ctx, projectID); err != nil {
		return nil, fmt.Errorf("service/decision: Create: project lookup: %w", err)
	}
	d, err := s.repo.Create(ctx, projectID, input)
	if err != nil {
		return nil, fmt.Errorf("service/decision: Create: %w", err)
	}
	return d, nil
}

func (s *DecisionService) GetByID(ctx context.Context, id uuid.UUID) (*domain.Decision, error) {
	d, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("service/decision: GetByID: %w", err)
	}
	return d, nil
}

func (s *DecisionService) ListByProject(ctx context.Context, projectID uuid.UUID, status *domain.DecisionStatus) ([]*domain.Decision, error) {
	list, err := s.repo.ListByProject(ctx, projectID, status)
	if err != nil {
		return nil, fmt.Errorf("service/decision: ListByProject: %w", err)
	}
	return list, nil
}

func (s *DecisionService) Update(ctx context.Context, id uuid.UUID, input domain.CreateDecisionInput) (*domain.Decision, error) {
	d, err := s.repo.Update(ctx, id, input)
	if err != nil {
		return nil, fmt.Errorf("service/decision: Update: %w", err)
	}
	return d, nil
}

func (s *DecisionService) Delete(ctx context.Context, id uuid.UUID) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("service/decision: Delete: %w", err)
	}
	return nil
}

// Resolve transitions an open decision to decided. Returns an error if already decided or deferred.
func (s *DecisionService) Resolve(ctx context.Context, id uuid.UUID, outcome, rationale string) (*domain.Decision, error) {
	d, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("service/decision: Resolve: %w", err)
	}
	if d.Status != domain.DecisionStatusOpen {
		return nil, fmt.Errorf("service/decision: Resolve: decision is not open (current status: %s): %w", d.Status, ErrInvalidStatus)
	}
	updated, err := s.repo.UpdateStatus(ctx, id, domain.DecisionStatusDecided, &outcome, &rationale)
	if err != nil {
		return nil, fmt.Errorf("service/decision: Resolve: %w", err)
	}
	return updated, nil
}

// Defer transitions an open decision to deferred.
func (s *DecisionService) Defer(ctx context.Context, id uuid.UUID) (*domain.Decision, error) {
	d, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("service/decision: Defer: %w", err)
	}
	if d.Status != domain.DecisionStatusOpen {
		return nil, fmt.Errorf("service/decision: Defer: decision is not open (current status: %s): %w", d.Status, ErrInvalidStatus)
	}
	updated, err := s.repo.UpdateStatus(ctx, id, domain.DecisionStatusDeferred, nil, nil)
	if err != nil {
		return nil, fmt.Errorf("service/decision: Defer: %w", err)
	}
	return updated, nil
}

// Reopen transitions a decided or deferred decision back to open.
func (s *DecisionService) Reopen(ctx context.Context, id uuid.UUID) (*domain.Decision, error) {
	d, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("service/decision: Reopen: %w", err)
	}
	if d.Status == domain.DecisionStatusOpen {
		return nil, fmt.Errorf("service/decision: Reopen: decision is already open: %w", ErrInvalidStatus)
	}
	updated, err := s.repo.UpdateStatus(ctx, id, domain.DecisionStatusOpen, nil, nil)
	if err != nil {
		return nil, fmt.Errorf("service/decision: Reopen: %w", err)
	}
	return updated, nil
}
