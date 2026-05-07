package handler

import (
	"context"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/karlf/project-mcp-tracker/internal/domain"
)

type goalService interface {
	Create(ctx context.Context, projectID uuid.UUID, input domain.CreateGoalInput) (*domain.ProjectGoal, error)
	GetByID(ctx context.Context, projectID, id uuid.UUID) (*domain.ProjectGoal, error)
	ListByProject(ctx context.Context, projectID uuid.UUID) ([]*domain.ProjectGoal, error)
	Update(ctx context.Context, id uuid.UUID, input domain.UpdateGoalInput) (*domain.ProjectGoal, error)
	Delete(ctx context.Context, id uuid.UUID) error
	MarkAchieved(ctx context.Context, id uuid.UUID, achieved bool) (*domain.ProjectGoal, error)
	Move(ctx context.Context, id uuid.UUID, targetIndex int) error
	BulkReorder(ctx context.Context, projectID uuid.UUID, orderedIDs []uuid.UUID) error
}

type goalHandler struct {
	svc goalService
}

func NewGoalHandler(svc goalService) *goalHandler {
	return &goalHandler{svc: svc}
}

// NestedRoutes mounts goal sub-routes under /projects/{projectId}/goals.
func (h *goalHandler) NestedRoutes() func(r chi.Router) {
	return func(r chi.Router) {
		r.Post("/", h.handleCreateGoal)
		r.Get("/", h.handleListGoals)
		r.Put("/order", h.handleBulkReorderGoals)
	}
}

// StandaloneRoutes mounts goal sub-routes under /goals (with just /{id}).
func (h *goalHandler) StandaloneRoutes() func(r chi.Router) {
	return func(r chi.Router) {
		r.Get("/{id}", h.handleGetGoal)
		r.Put("/{id}", h.handleUpdateGoal)
		r.Delete("/{id}", h.handleDeleteGoal)
		r.Patch("/{id}/achieved", h.handleMarkGoalAchieved)
		r.Patch("/{id}/reorder", h.handleMoveGoal)
	}
}

func (h *goalHandler) handleCreateGoal(w http.ResponseWriter, r *http.Request) {
	projectID, err := uuid.Parse(chi.URLParam(r, "projectId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid project id")
		return
	}
	var input domain.CreateGoalInput
	if err := bindJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", fmt.Sprintf("handler/goal: handleCreateGoal: decode: %v", err))
		return
	}
	if !validateStruct(w, &input) {
		return
	}
	g, err := h.svc.Create(r.Context(), projectID, input)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/goal: handleCreateGoal: Create: %w", err))
		return
	}
	writeJSON(w, http.StatusCreated, g)
}

func (h *goalHandler) handleListGoals(w http.ResponseWriter, r *http.Request) {
	projectID, err := uuid.Parse(chi.URLParam(r, "projectId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid project id")
		return
	}
	list, err := h.svc.ListByProject(r.Context(), projectID)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/goal: handleListGoals: ListByProject: %w", err))
		return
	}
	if list == nil {
		list = []*domain.ProjectGoal{}
	}
	writeOK(w, list)
}

func (h *goalHandler) handleGetGoal(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid goal id")
		return
	}
	// For standalone routes, projectID is not in the path; pass uuid.Nil and let service handle ownership if needed.
	g, err := h.svc.GetByID(r.Context(), uuid.Nil, id)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/goal: handleGetGoal: GetByID: %w", err))
		return
	}
	writeOK(w, g)
}

func (h *goalHandler) handleUpdateGoal(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid goal id")
		return
	}
	var input domain.UpdateGoalInput
	if err := bindJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", fmt.Sprintf("handler/goal: handleUpdateGoal: decode: %v", err))
		return
	}
	if !validateStruct(w, &input) {
		return
	}
	g, err := h.svc.Update(r.Context(), id, input)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/goal: handleUpdateGoal: Update: %w", err))
		return
	}
	writeOK(w, g)
}

func (h *goalHandler) handleDeleteGoal(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid goal id")
		return
	}
	if err := h.svc.Delete(r.Context(), id); err != nil {
		mapServiceError(w, fmt.Errorf("handler/goal: handleDeleteGoal: Delete: %w", err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *goalHandler) handleMarkGoalAchieved(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid goal id")
		return
	}
	var body struct {
		Achieved bool `json:"achieved"`
	}
	if err := bindJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", fmt.Sprintf("handler/goal: handleMarkGoalAchieved: decode: %v", err))
		return
	}
	g, err := h.svc.MarkAchieved(r.Context(), id, body.Achieved)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/goal: handleMarkGoalAchieved: MarkAchieved: %w", err))
		return
	}
	writeOK(w, g)
}

func (h *goalHandler) handleMoveGoal(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid goal id")
		return
	}
	var body struct {
		OrderIndex int `json:"order_index"`
	}
	if err := bindJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", fmt.Sprintf("handler/goal: handleMoveGoal: decode: %v", err))
		return
	}
	if err := h.svc.Move(r.Context(), id, body.OrderIndex); err != nil {
		mapServiceError(w, fmt.Errorf("handler/goal: handleMoveGoal: Move: %w", err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *goalHandler) handleBulkReorderGoals(w http.ResponseWriter, r *http.Request) {
	projectID, err := uuid.Parse(chi.URLParam(r, "projectId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid project id")
		return
	}
	var body struct {
		IDs []uuid.UUID `json:"ids"`
	}
	if err := bindJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", fmt.Sprintf("handler/goal: handleBulkReorderGoals: decode: %v", err))
		return
	}
	if err := h.svc.BulkReorder(r.Context(), projectID, body.IDs); err != nil {
		mapServiceError(w, fmt.Errorf("handler/goal: handleBulkReorderGoals: BulkReorder: %w", err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
