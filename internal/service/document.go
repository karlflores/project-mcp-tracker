package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/karlf/project-mcp-tracker/internal/domain"
	"github.com/karlf/project-mcp-tracker/internal/repository"
)

// DocumentService handles business logic for documents.
type DocumentService struct {
	repo        repository.DocumentRepository
	projectRepo repository.ProjectRepository
}

// NewDocumentService creates a new DocumentService.
func NewDocumentService(repo repository.DocumentRepository, projectRepo repository.ProjectRepository) *DocumentService {
	return &DocumentService{repo: repo, projectRepo: projectRepo}
}

func (s *DocumentService) Create(ctx context.Context, projectID uuid.UUID, input domain.CreateDocumentInput) (*domain.Document, error) {
	if _, err := s.projectRepo.GetByID(ctx, projectID); err != nil {
		return nil, fmt.Errorf("service/document: Create: project lookup: %w", err)
	}
	d, err := s.repo.Create(ctx, projectID, input)
	if err != nil {
		return nil, fmt.Errorf("service/document: Create: %w", err)
	}
	return d, nil
}

func (s *DocumentService) GetByID(ctx context.Context, id uuid.UUID) (*domain.Document, error) {
	d, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("service/document: GetByID: %w", err)
	}
	return d, nil
}

func (s *DocumentService) ListByProject(ctx context.Context, projectID uuid.UUID, docType *domain.DocumentType, tag *string, limit, offset int) ([]*domain.Document, error) {
	list, err := s.repo.ListByProject(ctx, projectID, docType, tag, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("service/document: ListByProject: %w", err)
	}
	return list, nil
}

func (s *DocumentService) Update(ctx context.Context, id uuid.UUID, input domain.UpdateDocumentInput) (*domain.Document, error) {
	d, err := s.repo.Update(ctx, id, input)
	if err != nil {
		return nil, fmt.Errorf("service/document: Update: %w", err)
	}
	return d, nil
}

func (s *DocumentService) Delete(ctx context.Context, id uuid.UUID) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("service/document: Delete: %w", err)
	}
	return nil
}

func (s *DocumentService) Search(ctx context.Context, projectID uuid.UUID, query string) ([]*domain.Document, error) {
	list, err := s.repo.Search(ctx, projectID, query)
	if err != nil {
		return nil, fmt.Errorf("service/document: Search: %w", err)
	}
	return list, nil
}
