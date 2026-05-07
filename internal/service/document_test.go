package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/karlf/project-mcp-tracker/internal/domain"
	"github.com/karlf/project-mcp-tracker/internal/service"
)

// --- mock ---

type mockDocumentRepo struct {
	createFn        func(ctx context.Context, projectID uuid.UUID, input domain.CreateDocumentInput) (*domain.Document, error)
	getByIDFn       func(ctx context.Context, id uuid.UUID) (*domain.Document, error)
	listByProjectFn func(ctx context.Context, projectID uuid.UUID, docType *domain.DocumentType, tag *string, limit, offset int) ([]*domain.Document, error)
	updateFn        func(ctx context.Context, id uuid.UUID, input domain.UpdateDocumentInput) (*domain.Document, error)
	deleteFn        func(ctx context.Context, id uuid.UUID) error
	searchFn        func(ctx context.Context, projectID uuid.UUID, query string) ([]*domain.Document, error)
}

func (m *mockDocumentRepo) Create(ctx context.Context, projectID uuid.UUID, input domain.CreateDocumentInput) (*domain.Document, error) {
	return m.createFn(ctx, projectID, input)
}
func (m *mockDocumentRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Document, error) {
	return m.getByIDFn(ctx, id)
}
func (m *mockDocumentRepo) ListByProject(ctx context.Context, projectID uuid.UUID, docType *domain.DocumentType, tag *string, limit, offset int) ([]*domain.Document, error) {
	return m.listByProjectFn(ctx, projectID, docType, tag, limit, offset)
}
func (m *mockDocumentRepo) Update(ctx context.Context, id uuid.UUID, input domain.UpdateDocumentInput) (*domain.Document, error) {
	return m.updateFn(ctx, id, input)
}
func (m *mockDocumentRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return m.deleteFn(ctx, id)
}
func (m *mockDocumentRepo) Search(ctx context.Context, projectID uuid.UUID, query string) ([]*domain.Document, error) {
	return m.searchFn(ctx, projectID, query)
}

// --- tests ---

func TestDocumentService_Create(t *testing.T) {
	ctx := context.Background()
	projectID := uuid.New()
	want := &domain.Document{ID: uuid.New(), ProjectID: projectID}

	tests := []struct {
		name           string
		projectRepoErr error
		repoErr        error
		wantErr        bool
	}{
		{"happy path", nil, nil, false},
		{"project not found", errors.New("not found"), nil, true},
		{"repo error", nil, errors.New("db error"), true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			projRepo := &mockProjectRepo{
				getByIDFn: func(_ context.Context, _ uuid.UUID) (*domain.Project, error) {
					return &domain.Project{ID: projectID}, tc.projectRepoErr
				},
			}
			repo := &mockDocumentRepo{
				createFn: func(_ context.Context, _ uuid.UUID, _ domain.CreateDocumentInput) (*domain.Document, error) {
					return want, tc.repoErr
				},
			}
			svc := service.NewDocumentService(repo, projRepo)
			got, err := svc.Create(ctx, projectID, domain.CreateDocumentInput{Type: domain.DocumentTypeGeneral, Title: "doc"})
			if tc.wantErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Equal(t, want, got)
			}
		})
	}
}

func TestDocumentService_GetByID(t *testing.T) {
	ctx := context.Background()
	id := uuid.New()
	want := &domain.Document{ID: id}

	tests := []struct {
		name    string
		repoErr error
		wantErr bool
	}{
		{"happy path", nil, false},
		{"repo error", errors.New("db error"), true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := &mockDocumentRepo{
				getByIDFn: func(_ context.Context, _ uuid.UUID) (*domain.Document, error) {
					if tc.repoErr != nil {
						return nil, tc.repoErr
					}
					return want, nil
				},
			}
			svc := service.NewDocumentService(repo, nil)
			got, err := svc.GetByID(ctx, id)
			if tc.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "service/document: GetByID")
			} else {
				require.NoError(t, err)
				assert.Equal(t, want, got)
			}
		})
	}
}

func TestDocumentService_Search(t *testing.T) {
	ctx := context.Background()
	projectID := uuid.New()
	want := []*domain.Document{{ID: uuid.New()}}

	tests := []struct {
		name    string
		repoErr error
		wantErr bool
	}{
		{"happy path", nil, false},
		{"repo error", errors.New("db error"), true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := &mockDocumentRepo{
				searchFn: func(_ context.Context, _ uuid.UUID, _ string) ([]*domain.Document, error) {
					if tc.repoErr != nil {
						return nil, tc.repoErr
					}
					return want, nil
				},
			}
			svc := service.NewDocumentService(repo, nil)
			got, err := svc.Search(ctx, projectID, "query")
			if tc.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "service/document: Search")
			} else {
				require.NoError(t, err)
				assert.Equal(t, want, got)
			}
		})
	}
}

func TestDocumentService_ListByProject(t *testing.T) {
	ctx := context.Background()
	projectID := uuid.New()
	want := []*domain.Document{{ID: uuid.New()}}

	tests := []struct {
		name    string
		repoErr error
		wantErr bool
	}{
		{"happy path", nil, false},
		{"repo error", errors.New("db error"), true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := &mockDocumentRepo{
				listByProjectFn: func(_ context.Context, _ uuid.UUID, _ *domain.DocumentType, _ *string, _, _ int) ([]*domain.Document, error) {
					if tc.repoErr != nil {
						return nil, tc.repoErr
					}
					return want, nil
				},
			}
			svc := service.NewDocumentService(repo, nil)
			got, err := svc.ListByProject(ctx, projectID, nil, nil, 200, 0)
			if tc.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "service/document: ListByProject")
			} else {
				require.NoError(t, err)
				assert.Equal(t, want, got)
			}
		})
	}
}
