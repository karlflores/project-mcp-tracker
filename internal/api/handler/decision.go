package handler

import (
	"context"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/karlf/project-mcp-tracker/internal/domain"
)

type decisionService interface {
	Create(ctx context.Context, projectID uuid.UUID, input domain.CreateDecisionInput) (*domain.Decision, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Decision, error)
	ListByProject(ctx context.Context, projectID uuid.UUID, status *domain.DecisionStatus) ([]*domain.Decision, error)
	Update(ctx context.Context, id uuid.UUID, input domain.CreateDecisionInput) (*domain.Decision, error)
	Delete(ctx context.Context, id uuid.UUID) error
	Resolve(ctx context.Context, id uuid.UUID, outcome, rationale string) (*domain.Decision, error)
	Defer(ctx context.Context, id uuid.UUID) (*domain.Decision, error)
	Reopen(ctx context.Context, id uuid.UUID) (*domain.Decision, error)
}

type decisionHandler struct {
	svc decisionService
}

func NewDecisionHandler(svc decisionService) *decisionHandler {
	return &decisionHandler{svc: svc}
}

func (h *decisionHandler) NestedRoutes() func(r chi.Router) {
	return func(r chi.Router) {
		r.Post("/", h.handleCreate)
		r.Get("/", h.handleList)
	}
}

func (h *decisionHandler) StandaloneRoutes() func(r chi.Router) {
	return func(r chi.Router) {
		r.Get("/{id}", h.handleGet)
		r.Put("/{id}", h.handleUpdate)
		r.Delete("/{id}", h.handleDelete)
		r.Patch("/{id}/resolve", h.handleResolve)
		r.Patch("/{id}/defer", h.handleDefer)
		r.Patch("/{id}/reopen", h.handleReopen)
	}
}

func (h *decisionHandler) handleCreate(w http.ResponseWriter, r *http.Request) {
	projectID, err := uuid.Parse(chi.URLParam(r, "projectId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid project id")
		return
	}
	var input domain.CreateDecisionInput
	if err := bindJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", fmt.Sprintf("handler/decision: handleCreate: decode: %v", err))
		return
	}
	if !validateStruct(w, &input) {
		return
	}
	d, err := h.svc.Create(r.Context(), projectID, input)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/decision: handleCreate: Create: %w", err))
		return
	}
	writeJSON(w, http.StatusCreated, d)
}

func (h *decisionHandler) handleList(w http.ResponseWriter, r *http.Request) {
	projectID, err := uuid.Parse(chi.URLParam(r, "projectId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid project id")
		return
	}
	var statusPtr *domain.DecisionStatus
	if s := r.URL.Query().Get("status"); s != "" {
		st := domain.DecisionStatus(s)
		statusPtr = &st
	}
	list, err := h.svc.ListByProject(r.Context(), projectID, statusPtr)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/decision: handleList: ListByProject: %w", err))
		return
	}
	if list == nil {
		list = []*domain.Decision{}
	}
	writeOK(w, list)
}

func (h *decisionHandler) handleGet(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid decision id")
		return
	}
	d, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/decision: handleGet: GetByID: %w", err))
		return
	}
	writeOK(w, d)
}

func (h *decisionHandler) handleUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid decision id")
		return
	}
	var input domain.CreateDecisionInput
	if err := bindJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", fmt.Sprintf("handler/decision: handleUpdate: decode: %v", err))
		return
	}
	if !validateStruct(w, &input) {
		return
	}
	d, err := h.svc.Update(r.Context(), id, input)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/decision: handleUpdate: Update: %w", err))
		return
	}
	writeOK(w, d)
}

func (h *decisionHandler) handleDelete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid decision id")
		return
	}
	if err := h.svc.Delete(r.Context(), id); err != nil {
		mapServiceError(w, fmt.Errorf("handler/decision: handleDelete: Delete: %w", err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *decisionHandler) handleResolve(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid decision id")
		return
	}
	var body domain.ResolveDecisionInput
	if err := bindJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", fmt.Sprintf("handler/decision: handleResolve: decode: %v", err))
		return
	}
	if !validateStruct(w, &body) {
		return
	}
	d, err := h.svc.Resolve(r.Context(), id, body.Outcome, body.Rationale)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/decision: handleResolve: Resolve: %w", err))
		return
	}
	writeOK(w, d)
}

func (h *decisionHandler) handleDefer(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid decision id")
		return
	}
	d, err := h.svc.Defer(r.Context(), id)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/decision: handleDefer: Defer: %w", err))
		return
	}
	writeOK(w, d)
}

func (h *decisionHandler) handleReopen(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid decision id")
		return
	}
	d, err := h.svc.Reopen(r.Context(), id)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/decision: handleReopen: Reopen: %w", err))
		return
	}
	writeOK(w, d)
}
