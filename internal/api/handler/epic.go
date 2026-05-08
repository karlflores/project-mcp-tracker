package handler

import (
	"context"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/karlf/project-mcp-tracker/internal/domain"
)

type epicService interface {
	Create(ctx context.Context, projectID uuid.UUID, input domain.CreateEpicInput) (*domain.Epic, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Epic, error)
	ListByProject(ctx context.Context, projectID uuid.UUID) ([]*domain.Epic, error)
	Update(ctx context.Context, id uuid.UUID, input domain.UpdateEpicInput) (*domain.Epic, error)
	Delete(ctx context.Context, id uuid.UUID) error
	UpdateStatus(ctx context.Context, id uuid.UUID, status domain.EpicStatus) (*domain.Epic, error)
	Move(ctx context.Context, id uuid.UUID, targetIndex int) error
	BulkReorder(ctx context.Context, projectID uuid.UUID, orderedIDs []uuid.UUID) error
}

type epicHandler struct {
	svc epicService
}

func NewEpicHandler(svc epicService) *epicHandler {
	return &epicHandler{svc: svc}
}

func (h *epicHandler) NestedRoutes() func(r chi.Router) {
	return func(r chi.Router) {
		r.Post("/", h.handleCreate)
		r.Get("/", h.handleList)
		r.Put("/order", h.handleBulkReorder)
	}
}

func (h *epicHandler) StandaloneRoutes() func(r chi.Router) {
	return func(r chi.Router) {
		r.Get("/{id}", h.handleGet)
		r.Put("/{id}", h.handleUpdate)
		r.Delete("/{id}", h.handleDelete)
		r.Patch("/{id}/status", h.handleUpdateStatus)
		r.Patch("/{id}/reorder", h.handleMove)
	}
}

func (h *epicHandler) handleCreate(w http.ResponseWriter, r *http.Request) {
	projectID, err := uuid.Parse(chi.URLParam(r, "projectId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid project id")
		return
	}
	var input domain.CreateEpicInput
	if err := bindJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", fmt.Sprintf("handler/epic: handleCreate: decode: %v", err))
		return
	}
	if !validateStruct(w, &input) {
		return
	}
	e, err := h.svc.Create(r.Context(), projectID, input)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/epic: handleCreate: Create: %w", err))
		return
	}
	writeJSON(w, http.StatusCreated, e)
}

func (h *epicHandler) handleList(w http.ResponseWriter, r *http.Request) {
	projectID, err := uuid.Parse(chi.URLParam(r, "projectId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid project id")
		return
	}
	list, err := h.svc.ListByProject(r.Context(), projectID)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/epic: handleList: ListByProject: %w", err))
		return
	}
	if list == nil {
		list = []*domain.Epic{}
	}
	writeOK(w, list)
}

func (h *epicHandler) handleGet(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid epic id")
		return
	}
	e, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/epic: handleGet: GetByID: %w", err))
		return
	}
	writeOK(w, e)
}

func (h *epicHandler) handleUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid epic id")
		return
	}
	var input domain.UpdateEpicInput
	if err := bindJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", fmt.Sprintf("handler/epic: handleUpdate: decode: %v", err))
		return
	}
	if !validateStruct(w, &input) {
		return
	}
	e, err := h.svc.Update(r.Context(), id, input)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/epic: handleUpdate: Update: %w", err))
		return
	}
	writeOK(w, e)
}

func (h *epicHandler) handleDelete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid epic id")
		return
	}
	if err := h.svc.Delete(r.Context(), id); err != nil {
		mapServiceError(w, fmt.Errorf("handler/epic: handleDelete: Delete: %w", err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *epicHandler) handleUpdateStatus(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid epic id")
		return
	}
	var body domain.UpdateEpicStatusInput
	if err := bindJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", fmt.Sprintf("handler/epic: handleUpdateStatus: decode: %v", err))
		return
	}
	if !validateStruct(w, &body) {
		return
	}
	e, err := h.svc.UpdateStatus(r.Context(), id, body.Status)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/epic: handleUpdateStatus: UpdateStatus: %w", err))
		return
	}
	writeOK(w, e)
}

func (h *epicHandler) handleMove(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid epic id")
		return
	}
	var body struct {
		OrderIndex int `json:"order_index"`
	}
	if err := bindJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", fmt.Sprintf("handler/epic: handleMove: decode: %v", err))
		return
	}
	if err := h.svc.Move(r.Context(), id, body.OrderIndex); err != nil {
		mapServiceError(w, fmt.Errorf("handler/epic: handleMove: Move: %w", err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *epicHandler) handleBulkReorder(w http.ResponseWriter, r *http.Request) {
	projectID, err := uuid.Parse(chi.URLParam(r, "projectId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid project id")
		return
	}
	var body struct {
		IDs []uuid.UUID `json:"ids"`
	}
	if err := bindJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", fmt.Sprintf("handler/epic: handleBulkReorder: decode: %v", err))
		return
	}
	if err := h.svc.BulkReorder(r.Context(), projectID, body.IDs); err != nil {
		mapServiceError(w, fmt.Errorf("handler/epic: handleBulkReorder: BulkReorder: %w", err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
