package handler

import (
	"context"
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/karlf/project-mcp-tracker/internal/domain"
	"github.com/karlf/project-mcp-tracker/internal/service"
)

type projectService interface {
	Create(ctx context.Context, input domain.CreateProjectInput) (*domain.Project, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Project, error)
	List(ctx context.Context, status *domain.ProjectStatus, limit, offset int) ([]*domain.Project, error)
	Update(ctx context.Context, id uuid.UUID, input domain.UpdateProjectInput) (*domain.Project, error)
	Delete(ctx context.Context, id uuid.UUID) error
	UpdateStatus(ctx context.Context, id uuid.UUID, status domain.ProjectStatus) (*domain.Project, error)
	SetWorkingBranch(ctx context.Context, id uuid.UUID, branch *string) (*domain.Project, error)
}

type roadmapService interface {
	GetRoadmap(ctx context.Context, projectID uuid.UUID) (*service.RoadmapView, error)
}

type exportService interface {
	ExportProject(ctx context.Context, projectID uuid.UUID) (string, error)
}

type projectHandler struct {
	svc     projectService
	roadmap roadmapService
	export  exportService
}

func NewProjectHandler(svc projectService, roadmap roadmapService, export exportService) *projectHandler {
	return &projectHandler{svc: svc, roadmap: roadmap, export: export}
}

func (h *projectHandler) Routes() func(r chi.Router) {
	return func(r chi.Router) {
		r.Post("/", h.handleCreateProject)
		r.Get("/", h.handleListProjects)
		r.Get("/{id}", h.handleGetProject)
		r.Put("/{id}", h.handleUpdateProject)
		r.Delete("/{id}", h.handleDeleteProject)
		r.Patch("/{id}/status", h.handleUpdateProjectStatus)
		r.Patch("/{id}/working-branch", h.handleSetWorkingBranch)
		r.Get("/{id}/roadmap", h.handleGetRoadmap)
		r.Get("/{id}/export", h.handleExportProject)
	}
}

func (h *projectHandler) handleCreateProject(w http.ResponseWriter, r *http.Request) {
	var input domain.CreateProjectInput
	if err := bindJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", fmt.Sprintf("handler/project: handleCreateProject: decode: %v", err))
		return
	}
	if !validateStruct(w, &input) {
		return
	}
	p, err := h.svc.Create(r.Context(), input)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/project: handleCreateProject: Create: %w", err))
		return
	}
	writeJSON(w, http.StatusCreated, p)
}

func (h *projectHandler) handleListProjects(w http.ResponseWriter, r *http.Request) {
	var statusPtr *domain.ProjectStatus
	if s := r.URL.Query().Get("status"); s != "" {
		st := domain.ProjectStatus(s)
		statusPtr = &st
	}
	limit, offset := parsePagination(r)
	list, err := h.svc.List(r.Context(), statusPtr, limit, offset)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/project: handleListProjects: List: %w", err))
		return
	}
	if list == nil {
		list = []*domain.Project{}
	}
	writeOK(w, list)
}

func (h *projectHandler) handleGetProject(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid project id")
		return
	}
	p, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/project: handleGetProject: GetByID: %w", err))
		return
	}
	writeOK(w, p)
}

func (h *projectHandler) handleUpdateProject(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid project id")
		return
	}
	var input domain.UpdateProjectInput
	if err := bindJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", fmt.Sprintf("handler/project: handleUpdateProject: decode: %v", err))
		return
	}
	if !validateStruct(w, &input) {
		return
	}
	p, err := h.svc.Update(r.Context(), id, input)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/project: handleUpdateProject: Update: %w", err))
		return
	}
	writeOK(w, p)
}

func (h *projectHandler) handleDeleteProject(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid project id")
		return
	}
	if err := h.svc.Delete(r.Context(), id); err != nil {
		mapServiceError(w, fmt.Errorf("handler/project: handleDeleteProject: Delete: %w", err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *projectHandler) handleUpdateProjectStatus(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid project id")
		return
	}
	var body struct {
		Status domain.ProjectStatus `json:"status" validate:"required"`
	}
	if err := bindJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", fmt.Sprintf("handler/project: handleUpdateProjectStatus: decode: %v", err))
		return
	}
	if !validateStruct(w, &body) {
		return
	}
	p, err := h.svc.UpdateStatus(r.Context(), id, body.Status)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/project: handleUpdateProjectStatus: UpdateStatus: %w", err))
		return
	}
	writeOK(w, p)
}

func (h *projectHandler) handleSetWorkingBranch(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid project id")
		return
	}
	var body struct {
		BranchName *string `json:"branch_name"`
	}
	if err := bindJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", fmt.Sprintf("handler/project: handleSetWorkingBranch: decode: %v", err))
		return
	}
	p, err := h.svc.SetWorkingBranch(r.Context(), id, body.BranchName)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/project: handleSetWorkingBranch: SetWorkingBranch: %w", err))
		return
	}
	writeOK(w, p)
}

func (h *projectHandler) handleGetRoadmap(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid project id")
		return
	}
	rv, err := h.roadmap.GetRoadmap(r.Context(), id)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/project: handleGetRoadmap: GetRoadmap: %w", err))
		return
	}
	writeOK(w, rv)
}

func (h *projectHandler) handleExportProject(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid project id")
		return
	}
	md, err := h.export.ExportProject(r.Context(), id)
	if err != nil {
		mapServiceError(w, fmt.Errorf("handler/project: handleExportProject: ExportProject: %w", err))
		return
	}
	writeOK(w, md)
}

