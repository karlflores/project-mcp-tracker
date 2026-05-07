package handler_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/karlf/project-mcp-tracker/internal/api/handler"
	"github.com/karlf/project-mcp-tracker/internal/domain"
	"github.com/karlf/project-mcp-tracker/internal/service"
)

type mockDocumentSvc struct {
	createFn  func(ctx context.Context, projectID uuid.UUID, input domain.CreateDocumentInput) (*domain.Document, error)
	getByIDFn func(ctx context.Context, id uuid.UUID) (*domain.Document, error)
	listFn    func(ctx context.Context, projectID uuid.UUID, docType *domain.DocumentType, tag *string, limit, offset int) ([]*domain.Document, error)
	updateFn  func(ctx context.Context, id uuid.UUID, input domain.UpdateDocumentInput) (*domain.Document, error)
	deleteFn  func(ctx context.Context, id uuid.UUID) error
}

func (m *mockDocumentSvc) Create(ctx context.Context, projectID uuid.UUID, input domain.CreateDocumentInput) (*domain.Document, error) {
	return m.createFn(ctx, projectID, input)
}
func (m *mockDocumentSvc) GetByID(ctx context.Context, id uuid.UUID) (*domain.Document, error) {
	return m.getByIDFn(ctx, id)
}
func (m *mockDocumentSvc) ListByProject(ctx context.Context, projectID uuid.UUID, docType *domain.DocumentType, tag *string, limit, offset int) ([]*domain.Document, error) {
	return m.listFn(ctx, projectID, docType, tag, limit, offset)
}
func (m *mockDocumentSvc) Update(ctx context.Context, id uuid.UUID, input domain.UpdateDocumentInput) (*domain.Document, error) {
	return m.updateFn(ctx, id, input)
}
func (m *mockDocumentSvc) Delete(ctx context.Context, id uuid.UUID) error {
	return m.deleteFn(ctx, id)
}

func newDocumentRouter(svc *mockDocumentSvc) http.Handler {
	h := handler.NewDocumentHandler(svc)
	r := chi.NewRouter()
	r.Route("/projects/{projectId}/documents", h.NestedRoutes())
	r.Route("/documents", h.StandaloneRoutes())
	return r
}

func TestHandleCreateDocument(t *testing.T) {
	projectID := uuid.New()
	tests := []struct {
		name       string
		body       string
		mockFn     func(*mockDocumentSvc)
		wantStatus int
		wantCode   string
	}{
		{
			name: "happy path",
			body: `{"type":"architecture","title":"Architecture Overview"}`,
			mockFn: func(m *mockDocumentSvc) {
				m.createFn = func(_ context.Context, _ uuid.UUID, input domain.CreateDocumentInput) (*domain.Document, error) {
					return &domain.Document{Title: input.Title, Type: input.Type}, nil
				}
			},
			wantStatus: http.StatusCreated,
		},
		{
			name:       "bad JSON",
			body:       `{bad}`,
			mockFn:     func(_ *mockDocumentSvc) {},
			wantStatus: http.StatusBadRequest,
			wantCode:   "BAD_REQUEST",
		},
		{
			name:       "missing required fields",
			body:       `{}`,
			mockFn:     func(_ *mockDocumentSvc) {},
			wantStatus: http.StatusUnprocessableEntity,
			wantCode:   "UNPROCESSABLE_ENTITY",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svc := &mockDocumentSvc{}
			tc.mockFn(svc)
			router := newDocumentRouter(svc)
			req := httptest.NewRequest(http.MethodPost, "/projects/"+projectID.String()+"/documents/", strings.NewReader(tc.body))
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			assert.Equal(t, tc.wantStatus, w.Code)
			if tc.wantCode != "" {
				var env map[string]any
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &env))
				errObj, _ := env["error"].(map[string]any)
				assert.Equal(t, tc.wantCode, errObj["code"])
			}
		})
	}
}

func TestHandleGetDocument_NotFound(t *testing.T) {
	id := uuid.New()
	svc := &mockDocumentSvc{
		getByIDFn: func(_ context.Context, _ uuid.UUID) (*domain.Document, error) {
			return nil, service.ErrNotFound
		},
	}
	router := newDocumentRouter(svc)
	req := httptest.NewRequest(http.MethodGet, "/documents/"+id.String(), nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestHandleListDocuments_WithFilters(t *testing.T) {
	projectID := uuid.New()
	svc := &mockDocumentSvc{
		listFn: func(_ context.Context, _ uuid.UUID, docType *domain.DocumentType, tag *string, _, _ int) ([]*domain.Document, error) {
			assert.NotNil(t, docType)
			assert.Equal(t, domain.DocumentTypeArchitecture, *docType)
			assert.NotNil(t, tag)
			assert.Equal(t, "backend", *tag)
			return []*domain.Document{}, nil
		},
	}
	router := newDocumentRouter(svc)
	req := httptest.NewRequest(http.MethodGet, "/projects/"+projectID.String()+"/documents/?type=architecture&tag=backend", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	assert.Equal(t, http.StatusOK, w.Code)
}
