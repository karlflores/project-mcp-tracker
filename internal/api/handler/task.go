package handler

import (
	"context"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/karlf/project-mcp-tracker/internal/domain"
)

type taskService interface {
	Create(ctx context.Context, featureID uuid.UUID, input domain.CreateTaskInput) (*domain.Task, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Task, error)
	ListByFeature(ctx context.Context, featureID uuid.UUID) ([]*domain.Task, error)
	Search(ctx context.Context, projectID *uuid.UUID, query string, limit, offset int) ([]*domain.TaskSearchResult, error)
	Update(ctx context.Context, id uuid.UUID, input domain.UpdateTaskInput) (*domain.Task, error)
	Delete(ctx context.Context, id uuid.UUID) error
	UpdateStatus(ctx context.Context, id uuid.UUID, status domain.TaskStatus) (*domain.Task, error)
	BulkUpdateStatus(ctx context.Context, ids []uuid.UUID, status domain.TaskStatus) ([]*domain.Task, error)
	Move(ctx context.Context, id uuid.UUID, featureID uuid.UUID, targetIndex int) error
	BulkReorder(ctx context.Context, featureID uuid.UUID, orderedIDs []uuid.UUID) error
}

type taskHandler struct {
	svc taskService
}

func NewTaskHandler(svc taskService) *taskHandler {
	return &taskHandler{svc: svc}
}

func (h *taskHandler) NestedRoutes() func(r chi.Router) {
	return func(r chi.Router) {
		r.Post("/", h.handleCreate)
		r.Get("/", h.handleList)
		r.Put("/order", h.handleBulkReorder)
	}
}

func (h *taskHandler) StandaloneRoutes() func(r chi.Router) {
	return func(r chi.Router) {
		r.Get("/search", h.handleSearch)
		r.Patch("/status", h.handleBulkUpdateStatus)
		r.Get("/{id}", h.handleGet)
		r.Put("/{id}", h.handleUpdate)
		r.Delete("/{id}", h.handleDelete)
		r.Patch("/{id}/status", h.handleUpdateStatus)
		r.Patch("/{id}/reorder", h.handleMove)
	}
}

func (h *taskHandler) handleCreate(w http.ResponseWriter, r *http.Request) {
	featureID, err := uuid.Parse(chi.URLParam(r, "featureId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid feature id")
		return
	}
	var input domain.CreateTaskInput
	if err := bindJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", fmt.Sprintf("handler/task: handleCreate: decode: %v", err))
		return
	}
	if !validateStruct(w, &input) {
		return
	}
	t, err := h.svc.Create(r.Context(), featureID, input)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/task: handleCreate: Create: %w", err))
		return
	}
	writeJSON(w, http.StatusCreated, t)
}

func (h *taskHandler) handleList(w http.ResponseWriter, r *http.Request) {
	featureID, err := uuid.Parse(chi.URLParam(r, "featureId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid feature id")
		return
	}
	list, err := h.svc.ListByFeature(r.Context(), featureID)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/task: handleList: ListByFeature: %w", err))
		return
	}
	if list == nil {
		list = []*domain.Task{}
	}
	writeOK(w, list)
}

func (h *taskHandler) handleGet(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid task id")
		return
	}
	t, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/task: handleGet: GetByID: %w", err))
		return
	}
	writeOK(w, t)
}

func (h *taskHandler) handleUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid task id")
		return
	}
	var input domain.UpdateTaskInput
	if err := bindJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", fmt.Sprintf("handler/task: handleUpdate: decode: %v", err))
		return
	}
	if !validateStruct(w, &input) {
		return
	}
	t, err := h.svc.Update(r.Context(), id, input)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/task: handleUpdate: Update: %w", err))
		return
	}
	writeOK(w, t)
}

func (h *taskHandler) handleDelete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid task id")
		return
	}
	if err := h.svc.Delete(r.Context(), id); err != nil {
		mapServiceError(w, fmt.Errorf("handler/task: handleDelete: Delete: %w", err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *taskHandler) handleUpdateStatus(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid task id")
		return
	}
	var body struct {
		Status domain.TaskStatus `json:"status" validate:"required"`
	}
	if err := bindJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", fmt.Sprintf("handler/task: handleUpdateStatus: decode: %v", err))
		return
	}
	if !validateStruct(w, &body) {
		return
	}
	t, err := h.svc.UpdateStatus(r.Context(), id, body.Status)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/task: handleUpdateStatus: UpdateStatus: %w", err))
		return
	}
	writeOK(w, t)
}

func (h *taskHandler) handleMove(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid task id")
		return
	}
	var body struct {
		OrderIndex int       `json:"order_index"`
		FeatureID  uuid.UUID `json:"feature_id"`
	}
	if err := bindJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", fmt.Sprintf("handler/task: handleMove: decode: %v", err))
		return
	}
	if err := h.svc.Move(r.Context(), id, body.FeatureID, body.OrderIndex); err != nil {
		mapServiceError(w, fmt.Errorf("handler/task: handleMove: Move: %w", err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *taskHandler) handleSearch(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	if q == "" {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "q is required")
		return
	}
	var projectID *uuid.UUID
	if raw := r.URL.Query().Get("project_id"); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid project_id")
			return
		}
		projectID = &id
	}
	limit, offset := parsePagination(r)
	results, err := h.svc.Search(r.Context(), projectID, q, limit, offset)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/task: handleSearch: %w", err))
		return
	}
	writeJSON(w, http.StatusOK, results)
}

func (h *taskHandler) handleBulkUpdateStatus(w http.ResponseWriter, r *http.Request) {
	var body struct {
		IDs    []uuid.UUID       `json:"ids"    validate:"required"`
		Status domain.TaskStatus `json:"status" validate:"required"`
	}
	if err := bindJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", fmt.Sprintf("handler/task: handleBulkUpdateStatus: decode: %v", err))
		return
	}
	if !validateStruct(w, &body) {
		return
	}
	tasks, err := h.svc.BulkUpdateStatus(r.Context(), body.IDs, body.Status)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/task: handleBulkUpdateStatus: %w", err))
		return
	}
	if tasks == nil {
		tasks = []*domain.Task{}
	}
	writeOK(w, tasks)
}

func (h *taskHandler) handleBulkReorder(w http.ResponseWriter, r *http.Request) {
	featureID, err := uuid.Parse(chi.URLParam(r, "featureId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid feature id")
		return
	}
	var body struct {
		IDs []uuid.UUID `json:"ids"`
	}
	if err := bindJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", fmt.Sprintf("handler/task: handleBulkReorder: decode: %v", err))
		return
	}
	if err := h.svc.BulkReorder(r.Context(), featureID, body.IDs); err != nil {
		mapServiceError(w, fmt.Errorf("handler/task: handleBulkReorder: BulkReorder: %w", err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
