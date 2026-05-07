package handler

import (
	"context"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/karlf/project-mcp-tracker/internal/domain"
)

type techStackService interface {
	Create(ctx context.Context, projectID uuid.UUID, input domain.CreateTechStackInput) (*domain.TechStackEntry, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.TechStackEntry, error)
	ListByProject(ctx context.Context, projectID uuid.UUID) ([]*domain.TechStackEntry, error)
	Update(ctx context.Context, id uuid.UUID, input domain.UpdateTechStackInput) (*domain.TechStackEntry, error)
	Delete(ctx context.Context, id uuid.UUID) error
	Move(ctx context.Context, id uuid.UUID, targetIndex int) error
	BulkReorder(ctx context.Context, projectID uuid.UUID, orderedIDs []uuid.UUID) error
}

type techStackHandler struct {
	svc techStackService
}

func NewTechStackHandler(svc techStackService) *techStackHandler {
	return &techStackHandler{svc: svc}
}

func (h *techStackHandler) NestedRoutes() func(r chi.Router) {
	return func(r chi.Router) {
		r.Post("/", h.handleCreate)
		r.Get("/", h.handleList)
		r.Put("/order", h.handleBulkReorder)
	}
}

func (h *techStackHandler) StandaloneRoutes() func(r chi.Router) {
	return func(r chi.Router) {
		r.Get("/{id}", h.handleGet)
		r.Put("/{id}", h.handleUpdate)
		r.Delete("/{id}", h.handleDelete)
		r.Patch("/{id}/reorder", h.handleMove)
	}
}

func (h *techStackHandler) handleCreate(w http.ResponseWriter, r *http.Request) {
	projectID, err := uuid.Parse(chi.URLParam(r, "projectId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid project id")
		return
	}
	var input domain.CreateTechStackInput
	if err := bindJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", fmt.Sprintf("handler/techstack: handleCreate: decode: %v", err))
		return
	}
	if !validateStruct(w, &input) {
		return
	}
	e, err := h.svc.Create(r.Context(), projectID, input)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/techstack: handleCreate: Create: %w", err))
		return
	}
	writeJSON(w, http.StatusCreated, e)
}

func (h *techStackHandler) handleList(w http.ResponseWriter, r *http.Request) {
	projectID, err := uuid.Parse(chi.URLParam(r, "projectId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid project id")
		return
	}
	list, err := h.svc.ListByProject(r.Context(), projectID)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/techstack: handleList: ListByProject: %w", err))
		return
	}
	if list == nil {
		list = []*domain.TechStackEntry{}
	}
	writeOK(w, list)
}

func (h *techStackHandler) handleGet(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid tech stack id")
		return
	}
	e, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/techstack: handleGet: GetByID: %w", err))
		return
	}
	writeOK(w, e)
}

func (h *techStackHandler) handleUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid tech stack id")
		return
	}
	var input domain.UpdateTechStackInput
	if err := bindJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", fmt.Sprintf("handler/techstack: handleUpdate: decode: %v", err))
		return
	}
	if !validateStruct(w, &input) {
		return
	}
	e, err := h.svc.Update(r.Context(), id, input)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/techstack: handleUpdate: Update: %w", err))
		return
	}
	writeOK(w, e)
}

func (h *techStackHandler) handleDelete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid tech stack id")
		return
	}
	if err := h.svc.Delete(r.Context(), id); err != nil {
		mapServiceError(w, fmt.Errorf("handler/techstack: handleDelete: Delete: %w", err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *techStackHandler) handleMove(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid tech stack id")
		return
	}
	var body struct {
		OrderIndex int `json:"order_index"`
	}
	if err := bindJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", fmt.Sprintf("handler/techstack: handleMove: decode: %v", err))
		return
	}
	if err := h.svc.Move(r.Context(), id, body.OrderIndex); err != nil {
		mapServiceError(w, fmt.Errorf("handler/techstack: handleMove: Move: %w", err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *techStackHandler) handleBulkReorder(w http.ResponseWriter, r *http.Request) {
	projectID, err := uuid.Parse(chi.URLParam(r, "projectId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid project id")
		return
	}
	var body struct {
		IDs []uuid.UUID `json:"ids"`
	}
	if err := bindJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", fmt.Sprintf("handler/techstack: handleBulkReorder: decode: %v", err))
		return
	}
	if err := h.svc.BulkReorder(r.Context(), projectID, body.IDs); err != nil {
		mapServiceError(w, fmt.Errorf("handler/techstack: handleBulkReorder: BulkReorder: %w", err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
