package handler

import (
	"context"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/karlf/project-mcp-tracker/internal/domain"
)

type backlogService interface {
	Add(ctx context.Context, projectID uuid.UUID, input domain.CreateBacklogInput) (*domain.BacklogItem, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.BacklogItem, error)
	ListByProject(ctx context.Context, projectID uuid.UUID, status *domain.BacklogStatus, btype *domain.BacklogType, priority *domain.Priority, limit, offset int) ([]*domain.BacklogItem, error)
	Update(ctx context.Context, id uuid.UUID, input domain.UpdateBacklogInput) (*domain.BacklogItem, error)
	Delete(ctx context.Context, id uuid.UUID) error
	UpdateStatus(ctx context.Context, id uuid.UUID, status domain.BacklogStatus) (*domain.BacklogItem, error)
	Promote(ctx context.Context, id uuid.UUID) (*domain.Feature, error)
}

type backlogHandler struct {
	svc backlogService
}

func NewBacklogHandler(svc backlogService) *backlogHandler {
	return &backlogHandler{svc: svc}
}

func (h *backlogHandler) NestedRoutes() func(r chi.Router) {
	return func(r chi.Router) {
		r.Post("/", h.handleAdd)
		r.Get("/", h.handleList)
	}
}

func (h *backlogHandler) StandaloneRoutes() func(r chi.Router) {
	return func(r chi.Router) {
		r.Get("/{id}", h.handleGet)
		r.Put("/{id}", h.handleUpdate)
		r.Delete("/{id}", h.handleDelete)
		r.Patch("/{id}/status", h.handleUpdateStatus)
		r.Post("/{id}/promote", h.handlePromote)
	}
}

func (h *backlogHandler) handleAdd(w http.ResponseWriter, r *http.Request) {
	projectID, err := uuid.Parse(chi.URLParam(r, "projectId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid project id")
		return
	}
	var input domain.CreateBacklogInput
	if err := bindJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", fmt.Sprintf("handler/backlog: handleAdd: decode: %v", err))
		return
	}
	if !validateStruct(w, &input) {
		return
	}
	item, err := h.svc.Add(r.Context(), projectID, input)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/backlog: handleAdd: Add: %w", err))
		return
	}
	writeJSON(w, http.StatusCreated, item)
}

func (h *backlogHandler) handleList(w http.ResponseWriter, r *http.Request) {
	projectID, err := uuid.Parse(chi.URLParam(r, "projectId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid project id")
		return
	}
	var statusPtr *domain.BacklogStatus
	if s := r.URL.Query().Get("status"); s != "" {
		st := domain.BacklogStatus(s)
		statusPtr = &st
	}
	var typePtr *domain.BacklogType
	if t := r.URL.Query().Get("type"); t != "" {
		bt := domain.BacklogType(t)
		typePtr = &bt
	}
	var priorityPtr *domain.Priority
	if p := r.URL.Query().Get("priority"); p != "" {
		pr := domain.Priority(p)
		priorityPtr = &pr
	}
	limit, offset := parsePagination(r)
	list, err := h.svc.ListByProject(r.Context(), projectID, statusPtr, typePtr, priorityPtr, limit, offset)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/backlog: handleList: ListByProject: %w", err))
		return
	}
	if list == nil {
		list = []*domain.BacklogItem{}
	}
	writeOK(w, list)
}

func (h *backlogHandler) handleGet(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid backlog item id")
		return
	}
	item, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/backlog: handleGet: GetByID: %w", err))
		return
	}
	writeOK(w, item)
}

func (h *backlogHandler) handleUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid backlog item id")
		return
	}
	var input domain.UpdateBacklogInput
	if err := bindJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", fmt.Sprintf("handler/backlog: handleUpdate: decode: %v", err))
		return
	}
	if !validateStruct(w, &input) {
		return
	}
	item, err := h.svc.Update(r.Context(), id, input)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/backlog: handleUpdate: Update: %w", err))
		return
	}
	writeOK(w, item)
}

func (h *backlogHandler) handleDelete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid backlog item id")
		return
	}
	if err := h.svc.Delete(r.Context(), id); err != nil {
		mapServiceError(w, fmt.Errorf("handler/backlog: handleDelete: Delete: %w", err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *backlogHandler) handleUpdateStatus(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid backlog item id")
		return
	}
	var body struct {
		Status domain.BacklogStatus `json:"status" validate:"required"`
	}
	if err := bindJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", fmt.Sprintf("handler/backlog: handleUpdateStatus: decode: %v", err))
		return
	}
	if !validateStruct(w, &body) {
		return
	}
	item, err := h.svc.UpdateStatus(r.Context(), id, body.Status)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/backlog: handleUpdateStatus: UpdateStatus: %w", err))
		return
	}
	writeOK(w, item)
}

func (h *backlogHandler) handlePromote(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid backlog item id")
		return
	}
	feature, err := h.svc.Promote(r.Context(), id)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/backlog: handlePromote: Promote: %w", err))
		return
	}
	writeJSON(w, http.StatusCreated, feature)
}
