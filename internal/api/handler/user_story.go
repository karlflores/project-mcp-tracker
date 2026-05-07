package handler

import (
	"context"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/karlf/project-mcp-tracker/internal/domain"
)

type userStoryService interface {
	Create(ctx context.Context, featureID uuid.UUID, input domain.CreateUserStoryInput) (*domain.UserStory, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.UserStory, error)
	ListByFeature(ctx context.Context, featureID uuid.UUID) ([]*domain.UserStory, error)
	Update(ctx context.Context, id uuid.UUID, input domain.UpdateUserStoryInput) (*domain.UserStory, error)
	Delete(ctx context.Context, id uuid.UUID) error
	Move(ctx context.Context, id uuid.UUID, targetIndex int) error
	BulkReorder(ctx context.Context, featureID uuid.UUID, orderedIDs []uuid.UUID) error
}

type userStoryHandler struct {
	svc userStoryService
}

func NewUserStoryHandler(svc userStoryService) *userStoryHandler {
	return &userStoryHandler{svc: svc}
}

func (h *userStoryHandler) NestedRoutes() func(r chi.Router) {
	return func(r chi.Router) {
		r.Post("/", h.handleCreate)
		r.Get("/", h.handleList)
		r.Put("/order", h.handleBulkReorder)
	}
}

func (h *userStoryHandler) StandaloneRoutes() func(r chi.Router) {
	return func(r chi.Router) {
		r.Get("/{id}", h.handleGet)
		r.Put("/{id}", h.handleUpdate)
		r.Delete("/{id}", h.handleDelete)
		r.Patch("/{id}/reorder", h.handleMove)
	}
}

func (h *userStoryHandler) handleCreate(w http.ResponseWriter, r *http.Request) {
	featureID, err := uuid.Parse(chi.URLParam(r, "featureId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid feature id")
		return
	}
	var input domain.CreateUserStoryInput
	if err := bindJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", fmt.Sprintf("handler/user_story: handleCreate: decode: %v", err))
		return
	}
	if !validateStruct(w, &input) {
		return
	}
	us, err := h.svc.Create(r.Context(), featureID, input)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/user_story: handleCreate: Create: %w", err))
		return
	}
	writeJSON(w, http.StatusCreated, us)
}

func (h *userStoryHandler) handleList(w http.ResponseWriter, r *http.Request) {
	featureID, err := uuid.Parse(chi.URLParam(r, "featureId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid feature id")
		return
	}
	list, err := h.svc.ListByFeature(r.Context(), featureID)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/user_story: handleList: ListByFeature: %w", err))
		return
	}
	if list == nil {
		list = []*domain.UserStory{}
	}
	writeOK(w, list)
}

func (h *userStoryHandler) handleGet(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid user story id")
		return
	}
	us, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/user_story: handleGet: GetByID: %w", err))
		return
	}
	writeOK(w, us)
}

func (h *userStoryHandler) handleUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid user story id")
		return
	}
	var input domain.UpdateUserStoryInput
	if err := bindJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", fmt.Sprintf("handler/user_story: handleUpdate: decode: %v", err))
		return
	}
	if !validateStruct(w, &input) {
		return
	}
	us, err := h.svc.Update(r.Context(), id, input)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/user_story: handleUpdate: Update: %w", err))
		return
	}
	writeOK(w, us)
}

func (h *userStoryHandler) handleDelete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid user story id")
		return
	}
	if err := h.svc.Delete(r.Context(), id); err != nil {
		mapServiceError(w, fmt.Errorf("handler/user_story: handleDelete: Delete: %w", err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *userStoryHandler) handleMove(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid user story id")
		return
	}
	var body struct {
		OrderIndex int `json:"order_index"`
	}
	if err := bindJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", fmt.Sprintf("handler/user_story: handleMove: decode: %v", err))
		return
	}
	if err := h.svc.Move(r.Context(), id, body.OrderIndex); err != nil {
		mapServiceError(w, fmt.Errorf("handler/user_story: handleMove: Move: %w", err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *userStoryHandler) handleBulkReorder(w http.ResponseWriter, r *http.Request) {
	featureID, err := uuid.Parse(chi.URLParam(r, "featureId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid feature id")
		return
	}
	var body struct {
		IDs []uuid.UUID `json:"ids"`
	}
	if err := bindJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", fmt.Sprintf("handler/user_story: handleBulkReorder: decode: %v", err))
		return
	}
	if err := h.svc.BulkReorder(r.Context(), featureID, body.IDs); err != nil {
		mapServiceError(w, fmt.Errorf("handler/user_story: handleBulkReorder: BulkReorder: %w", err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
