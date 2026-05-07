package handler

import (
	"context"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/karlf/project-mcp-tracker/internal/domain"
)

type gapService interface {
	Create(ctx context.Context, projectID uuid.UUID, in domain.CreateGapInput) (*domain.Gap, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Gap, error)
	ListByProject(ctx context.Context, projectID uuid.UUID, filter domain.GapFilter, limit, offset int) ([]*domain.Gap, error)
	Update(ctx context.Context, id uuid.UUID, in domain.UpdateGapInput) (*domain.Gap, error)
	Delete(ctx context.Context, id uuid.UUID) error
	Acknowledge(ctx context.Context, id uuid.UUID) (*domain.Gap, error)
	Resolve(ctx context.Context, id uuid.UUID) (*domain.Gap, error)
}

type gapHandler struct{ svc gapService }

func NewGapHandler(svc gapService) *gapHandler {
	return &gapHandler{svc: svc}
}

// NestedRoutes returns routes mounted under /projects/{projectId}/gaps.
func (h *gapHandler) NestedRoutes() func(r chi.Router) {
	return func(r chi.Router) {
		r.Post("/", h.handleCreate)
		r.Get("/", h.handleList)
	}
}

// StandaloneRoutes returns routes mounted under /gaps/{gapId}.
func (h *gapHandler) StandaloneRoutes() func(r chi.Router) {
	return func(r chi.Router) {
		r.Get("/{gapId}", h.handleGet)
		r.Put("/{gapId}", h.handleUpdate)
		r.Delete("/{gapId}", h.handleDelete)
		r.Patch("/{gapId}/acknowledge", h.handleAcknowledge)
		r.Patch("/{gapId}/resolve", h.handleResolve)
	}
}

func (h *gapHandler) handleCreate(w http.ResponseWriter, r *http.Request) {
	projectID, err := uuid.Parse(chi.URLParam(r, "projectId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid project id")
		return
	}
	var input domain.CreateGapInput
	if err := bindJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", fmt.Sprintf("handler/gap: handleCreate: decode: %v", err))
		return
	}
	g, err := h.svc.Create(r.Context(), projectID, input)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/gap: handleCreate: %w", err))
		return
	}
	writeJSON(w, http.StatusCreated, g)
}

func (h *gapHandler) handleList(w http.ResponseWriter, r *http.Request) {
	projectID, err := uuid.Parse(chi.URLParam(r, "projectId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid project id")
		return
	}
	var filter domain.GapFilter
	if s := r.URL.Query().Get("status"); s != "" {
		v := domain.GapStatus(s)
		filter.Status = &v
	}
	if s := r.URL.Query().Get("kind"); s != "" {
		v := domain.GapKind(s)
		filter.Kind = &v
	}
	if s := r.URL.Query().Get("priority"); s != "" {
		v := domain.GapPriority(s)
		filter.Priority = &v
	}
	if s := r.URL.Query().Get("feature_id"); s != "" {
		id, err := uuid.Parse(s)
		if err != nil {
			writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid feature_id")
			return
		}
		filter.FeatureID = &id
	}
	if s := r.URL.Query().Get("epic_id"); s != "" {
		id, err := uuid.Parse(s)
		if err != nil {
			writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid epic_id")
			return
		}
		filter.EpicID = &id
	}
	limit, offset := parsePagination(r)
	gaps, err := h.svc.ListByProject(r.Context(), projectID, filter, limit, offset)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/gap: handleList: %w", err))
		return
	}
	if gaps == nil {
		gaps = []*domain.Gap{}
	}
	writeOK(w, gaps)
}

func (h *gapHandler) handleGet(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "gapId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid gap id")
		return
	}
	g, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/gap: handleGet: %w", err))
		return
	}
	writeOK(w, g)
}

func (h *gapHandler) handleUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "gapId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid gap id")
		return
	}
	var input domain.UpdateGapInput
	if err := bindJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", fmt.Sprintf("handler/gap: handleUpdate: decode: %v", err))
		return
	}
	g, err := h.svc.Update(r.Context(), id, input)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/gap: handleUpdate: %w", err))
		return
	}
	writeOK(w, g)
}

func (h *gapHandler) handleDelete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "gapId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid gap id")
		return
	}
	if err := h.svc.Delete(r.Context(), id); err != nil {
		mapServiceError(w, fmt.Errorf("handler/gap: handleDelete: %w", err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *gapHandler) handleAcknowledge(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "gapId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid gap id")
		return
	}
	g, err := h.svc.Acknowledge(r.Context(), id)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/gap: handleAcknowledge: %w", err))
		return
	}
	writeOK(w, g)
}

func (h *gapHandler) handleResolve(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "gapId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid gap id")
		return
	}
	g, err := h.svc.Resolve(r.Context(), id)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/gap: handleResolve: %w", err))
		return
	}
	writeOK(w, g)
}
