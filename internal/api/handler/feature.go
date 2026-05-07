package handler

import (
	"context"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/karlf/project-mcp-tracker/internal/domain"
)

type featureService interface {
	Create(ctx context.Context, projectID uuid.UUID, input domain.CreateFeatureInput) (*domain.Feature, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Feature, error)
	ListByProject(ctx context.Context, projectID uuid.UUID, epicID *uuid.UUID, status *domain.FeatureStatus, ftype *domain.FeatureType) ([]*domain.Feature, error)
	Search(ctx context.Context, projectID *uuid.UUID, query string, limit, offset int) ([]*domain.Feature, error)
	Update(ctx context.Context, id uuid.UUID, input domain.UpdateFeatureInput) (*domain.Feature, error)
	Delete(ctx context.Context, id uuid.UUID) error
	UpdateStatus(ctx context.Context, id uuid.UUID, status domain.FeatureStatus) (*domain.Feature, error)
	Move(ctx context.Context, id uuid.UUID, projectID uuid.UUID, targetIndex int) error
	BulkReorder(ctx context.Context, projectID uuid.UUID, orderedIDs []uuid.UUID) error
}

type featureRepoForBranch interface {
	UpdateBranch(ctx context.Context, id uuid.UUID, branchName, baseBranch *string) (*domain.Feature, error)
	UpdateCommit(ctx context.Context, id uuid.UUID, commitHash string) (*domain.Feature, error)
}

type featureHandler struct {
	svc  featureService
	repo featureRepoForBranch
}

func NewFeatureHandler(svc featureService, repo featureRepoForBranch) *featureHandler {
	return &featureHandler{svc: svc, repo: repo}
}

func (h *featureHandler) NestedRoutes() func(r chi.Router) {
	return func(r chi.Router) {
		r.Post("/", h.handleCreate)
		r.Get("/", h.handleList)
		r.Put("/order", h.handleBulkReorder)
	}
}

func (h *featureHandler) StandaloneRoutes() func(r chi.Router) {
	return func(r chi.Router) {
		r.Get("/search", h.handleSearch)
		r.Get("/{id}", h.handleGet)
		r.Put("/{id}", h.handleUpdate)
		r.Delete("/{id}", h.handleDelete)
		r.Patch("/{id}/status", h.handleUpdateStatus)
		r.Patch("/{id}/branch", h.handleSetBranch)
		r.Patch("/{id}/commit", h.handleSetCommit)
		r.Patch("/{id}/reorder", h.handleMove)
	}
}

func (h *featureHandler) handleCreate(w http.ResponseWriter, r *http.Request) {
	projectID, err := uuid.Parse(chi.URLParam(r, "projectId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid project id")
		return
	}
	var input domain.CreateFeatureInput
	if err := bindJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", fmt.Sprintf("handler/feature: handleCreate: decode: %v", err))
		return
	}
	if !validateStruct(w, &input) {
		return
	}
	f, err := h.svc.Create(r.Context(), projectID, input)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/feature: handleCreate: Create: %w", err))
		return
	}
	writeJSON(w, http.StatusCreated, f)
}

func (h *featureHandler) handleList(w http.ResponseWriter, r *http.Request) {
	projectID, err := uuid.Parse(chi.URLParam(r, "projectId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid project id")
		return
	}
	var epicID *uuid.UUID
	if e := r.URL.Query().Get("epic_id"); e != "" {
		id, err := uuid.Parse(e)
		if err != nil {
			writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid epic_id")
			return
		}
		epicID = &id
	}
	var statusPtr *domain.FeatureStatus
	if s := r.URL.Query().Get("status"); s != "" {
		st := domain.FeatureStatus(s)
		statusPtr = &st
	}
	var typePtr *domain.FeatureType
	if t := r.URL.Query().Get("type"); t != "" {
		ft := domain.FeatureType(t)
		typePtr = &ft
	}
	list, err := h.svc.ListByProject(r.Context(), projectID, epicID, statusPtr, typePtr)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/feature: handleList: ListByProject: %w", err))
		return
	}
	if list == nil {
		list = []*domain.Feature{}
	}
	writeOK(w, list)
}

func (h *featureHandler) handleGet(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid feature id")
		return
	}
	f, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/feature: handleGet: GetByID: %w", err))
		return
	}
	writeOK(w, f)
}

func (h *featureHandler) handleUpdate(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid feature id")
		return
	}
	var input domain.UpdateFeatureInput
	if err := bindJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", fmt.Sprintf("handler/feature: handleUpdate: decode: %v", err))
		return
	}
	if !validateStruct(w, &input) {
		return
	}
	f, err := h.svc.Update(r.Context(), id, input)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/feature: handleUpdate: Update: %w", err))
		return
	}
	writeOK(w, f)
}

func (h *featureHandler) handleDelete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid feature id")
		return
	}
	if err := h.svc.Delete(r.Context(), id); err != nil {
		mapServiceError(w, fmt.Errorf("handler/feature: handleDelete: Delete: %w", err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *featureHandler) handleUpdateStatus(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid feature id")
		return
	}
	var body struct {
		Status domain.FeatureStatus `json:"status" validate:"required"`
	}
	if err := bindJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", fmt.Sprintf("handler/feature: handleUpdateStatus: decode: %v", err))
		return
	}
	if !validateStruct(w, &body) {
		return
	}
	f, err := h.svc.UpdateStatus(r.Context(), id, body.Status)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/feature: handleUpdateStatus: UpdateStatus: %w", err))
		return
	}
	writeOK(w, f)
}

func (h *featureHandler) handleSetBranch(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid feature id")
		return
	}
	var body struct {
		BranchName *string `json:"branch_name"`
		BaseBranch *string `json:"base_branch"`
	}
	if err := bindJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", fmt.Sprintf("handler/feature: handleSetBranch: decode: %v", err))
		return
	}
	f, err := h.repo.UpdateBranch(r.Context(), id, body.BranchName, body.BaseBranch)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/feature: handleSetBranch: UpdateBranch: %w", err))
		return
	}
	writeOK(w, f)
}

func (h *featureHandler) handleSetCommit(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid feature id")
		return
	}
	var body struct {
		CommitHash string `json:"commit_hash" validate:"required"`
	}
	if err := bindJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", fmt.Sprintf("handler/feature: handleSetCommit: decode: %v", err))
		return
	}
	if !validateStruct(w, &body) {
		return
	}
	f, err := h.repo.UpdateCommit(r.Context(), id, body.CommitHash)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/feature: handleSetCommit: UpdateCommit: %w", err))
		return
	}
	writeOK(w, f)
}

func (h *featureHandler) handleMove(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid feature id")
		return
	}
	var body struct {
		OrderIndex int       `json:"order_index"`
		ProjectID  uuid.UUID `json:"project_id"`
	}
	if err := bindJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", fmt.Sprintf("handler/feature: handleMove: decode: %v", err))
		return
	}
	if err := h.svc.Move(r.Context(), id, body.ProjectID, body.OrderIndex); err != nil {
		mapServiceError(w, fmt.Errorf("handler/feature: handleMove: Move: %w", err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *featureHandler) handleSearch(w http.ResponseWriter, r *http.Request) {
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
		mapServiceError(w, fmt.Errorf("handler/feature: handleSearch: %w", err))
		return
	}
	writeJSON(w, http.StatusOK, results)
}

func (h *featureHandler) handleBulkReorder(w http.ResponseWriter, r *http.Request) {
	projectID, err := uuid.Parse(chi.URLParam(r, "projectId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid project id")
		return
	}
	var body struct {
		IDs []uuid.UUID `json:"ids"`
	}
	if err := bindJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", fmt.Sprintf("handler/feature: handleBulkReorder: decode: %v", err))
		return
	}
	if err := h.svc.BulkReorder(r.Context(), projectID, body.IDs); err != nil {
		mapServiceError(w, fmt.Errorf("handler/feature: handleBulkReorder: BulkReorder: %w", err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
