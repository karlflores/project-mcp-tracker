package handler

import (
	"context"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/karlf/project-mcp-tracker/internal/domain"
)

type documentService interface {
	Create(ctx context.Context, projectID uuid.UUID, input domain.CreateDocumentInput) (*domain.Document, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Document, error)
	ListByProject(ctx context.Context, projectID uuid.UUID, docType *domain.DocumentType, tag *string, limit, offset int) ([]*domain.Document, error)
	Update(ctx context.Context, id uuid.UUID, input domain.UpdateDocumentInput) (*domain.Document, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type documentHandler struct {
	svc documentService
}

func NewDocumentHandler(svc documentService) *documentHandler {
	return &documentHandler{svc: svc}
}

func (h *documentHandler) NestedRoutes() func(r chi.Router) {
	return func(r chi.Router) {
		r.Post("/", h.handleCreate)
		r.Get("/", h.handleList)
	}
}

func (h *documentHandler) StandaloneRoutes() func(r chi.Router) {
	return func(r chi.Router) {
		r.Get("/{id}", h.handleGet)
		r.Put("/{id}", h.handleUpdate)
		r.Delete("/{id}", h.handleDelete)
	}
}

func (h *documentHandler) handleCreate(w http.ResponseWriter, r *http.Request) {
	projectID, err := uuid.Parse(chi.URLParam(r, "projectId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid project id")
		return
	}
	var input domain.CreateDocumentInput
	if err := bindJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", fmt.Sprintf("handler/document: handleCreate: decode: %v", err))
		return
	}
	if !validateStruct(w, &input) {
		return
	}
	d, err := h.svc.Create(r.Context(), projectID, input)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/document: handleCreate: Create: %w", err))
		return
	}
	writeJSON(w, http.StatusCreated, d)
}

func (h *documentHandler) handleList(w http.ResponseWriter, r *http.Request) {
	projectID, err := uuid.Parse(chi.URLParam(r, "projectId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid project id")
		return
	}
	var typePtr *domain.DocumentType
	if t := r.URL.Query().Get("type"); t != "" {
		dt := domain.DocumentType(t)
		typePtr = &dt
	}
	var tagPtr *string
	if t := r.URL.Query().Get("tag"); t != "" {
		tagPtr = &t
	}
	limit, offset := parsePagination(r)
	list, err := h.svc.ListByProject(r.Context(), projectID, typePtr, tagPtr, limit, offset)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/document: handleList: ListByProject: %w", err))
		return
	}
	if list == nil {
		list = []*domain.Document{}
	}
	writeOK(w, list)
}

func (h *documentHandler) handleGet(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid document id")
		return
	}
	d, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/document: handleGet: GetByID: %w", err))
		return
	}
	writeOK(w, d)
}

func (h *documentHandler) handleUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid document id")
		return
	}
	var input domain.UpdateDocumentInput
	if err := bindJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", fmt.Sprintf("handler/document: handleUpdate: decode: %v", err))
		return
	}
	if !validateStruct(w, &input) {
		return
	}
	d, err := h.svc.Update(r.Context(), id, input)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/document: handleUpdate: Update: %w", err))
		return
	}
	writeOK(w, d)
}

func (h *documentHandler) handleDelete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid document id")
		return
	}
	if err := h.svc.Delete(r.Context(), id); err != nil {
		mapServiceError(w, fmt.Errorf("handler/document: handleDelete: Delete: %w", err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
