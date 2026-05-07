package handler

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/karlf/project-mcp-tracker/internal/domain"
)

type dependencyService interface {
	AddFeatureDependency(ctx context.Context, fromID, toID uuid.UUID, kind domain.DependencyKind) error
	RemoveFeatureDependency(ctx context.Context, fromID, toID uuid.UUID) error
	ListFeatureDependencies(ctx context.Context, featureID uuid.UUID) ([]*domain.FeatureDependency, error)
	AddTaskDependency(ctx context.Context, fromID, toID uuid.UUID, kind domain.DependencyKind) error
	RemoveTaskDependency(ctx context.Context, fromID, toID uuid.UUID) error
	ListTaskDependencies(ctx context.Context, taskID uuid.UUID) ([]*domain.TaskDependency, error)
	GetProjectGraph(ctx context.Context, projectID uuid.UUID) (*domain.FeatureGraph, error)
	GetTopologicalOrder(ctx context.Context, projectID uuid.UUID) (*domain.TopologicalOrder, error)
	GetIndependentSets(ctx context.Context, projectID uuid.UUID) ([]domain.IndependentSet, error)
	GetConnectedComponents(ctx context.Context, projectID uuid.UUID) ([]domain.ConnectedComponent, error)
	GetComplexityReport(ctx context.Context, featureID uuid.UUID) (*domain.ComplexityReport, error)
	GetFeatureReadiness(ctx context.Context, featureID uuid.UUID) (*domain.FeatureReadiness, error)
	CheckProposedEdges(ctx context.Context, projectID uuid.UUID, proposed []domain.ProposedEdge) (*domain.ConflictCheckResult, error)
	GetScopeConflicts(ctx context.Context, projectID uuid.UUID) (*domain.ScopeClusterReport, error)
}

type dependencyHandler struct{ svc dependencyService }

func NewDependencyHandler(svc dependencyService) *dependencyHandler {
	return &dependencyHandler{svc: svc}
}

// FeatureRoutes returns routes mounted under /features/{featureId}.
func (h *dependencyHandler) FeatureRoutes() http.Handler {
	r := chi.NewRouter()
	r.Get("/dependencies", h.listFeatureDeps)
	r.Post("/dependencies", h.addFeatureDep)
	r.Delete("/dependencies/{targetId}", h.removeFeatureDep)
	r.Get("/complexity", h.featureComplexity)
	r.Get("/ready", h.featureReadiness)
	return r
}

// TaskRoutes returns routes mounted under /tasks/{taskId}.
func (h *dependencyHandler) TaskRoutes() http.Handler {
	r := chi.NewRouter()
	r.Get("/dependencies", h.listTaskDeps)
	r.Post("/dependencies", h.addTaskDep)
	r.Delete("/dependencies/{targetId}", h.removeTaskDep)
	return r
}

// ProjectRoutes returns routes mounted under /projects/{projectId}.
func (h *dependencyHandler) ProjectRoutes() http.Handler {
	r := chi.NewRouter()
	r.Get("/graph", h.projectGraph)
	r.Get("/graph/order", h.topologicalOrder)
	r.Get("/graph/independent-sets", h.independentSets)
	r.Get("/graph/components", h.connectedComponents)
	r.Post("/graph/check", h.checkProposedEdges)
	r.Get("/graph/scope-conflicts", h.scopeConflicts)
	return r
}

// ── feature dep handlers ─────────────────────────────────────────────────────

func (h *dependencyHandler) listFeatureDeps(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "featureId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid feature id")
		return
	}
	deps, err := h.svc.ListFeatureDependencies(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	if deps == nil {
		deps = []*domain.FeatureDependency{}
	}
	writeJSON(w, http.StatusOK, deps)
}

func (h *dependencyHandler) addFeatureDep(w http.ResponseWriter, r *http.Request) {
	fromID, err := uuid.Parse(chi.URLParam(r, "featureId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid feature id")
		return
	}
	var body struct {
		ToFeatureID uuid.UUID             `json:"to_feature_id"`
		Kind        domain.DependencyKind `json:"kind"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid request body")
		return
	}
	if body.ToFeatureID == uuid.Nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "to_feature_id is required")
		return
	}
	if body.Kind == "" {
		body.Kind = domain.DependencyKindBlocks
	}
	if err := h.svc.AddFeatureDependency(r.Context(), fromID, body.ToFeatureID, body.Kind); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *dependencyHandler) removeFeatureDep(w http.ResponseWriter, r *http.Request) {
	fromID, err := uuid.Parse(chi.URLParam(r, "featureId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid feature id")
		return
	}
	toID, err := uuid.Parse(chi.URLParam(r, "targetId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid target id")
		return
	}
	if err := h.svc.RemoveFeatureDependency(r.Context(), fromID, toID); err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *dependencyHandler) featureComplexity(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "featureId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid feature id")
		return
	}
	report, err := h.svc.GetComplexityReport(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, report)
}

func (h *dependencyHandler) featureReadiness(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "featureId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid feature id")
		return
	}
	report, err := h.svc.GetFeatureReadiness(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, report)
}

// ── task dep handlers ────────────────────────────────────────────────────────

func (h *dependencyHandler) listTaskDeps(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "taskId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid task id")
		return
	}
	deps, err := h.svc.ListTaskDependencies(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	if deps == nil {
		deps = []*domain.TaskDependency{}
	}
	writeJSON(w, http.StatusOK, deps)
}

func (h *dependencyHandler) addTaskDep(w http.ResponseWriter, r *http.Request) {
	fromID, err := uuid.Parse(chi.URLParam(r, "taskId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid task id")
		return
	}
	var body struct {
		ToTaskID uuid.UUID             `json:"to_task_id"`
		Kind     domain.DependencyKind `json:"kind"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid request body")
		return
	}
	if body.ToTaskID == uuid.Nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "to_task_id is required")
		return
	}
	if body.Kind == "" {
		body.Kind = domain.DependencyKindBlocks
	}
	if err := h.svc.AddTaskDependency(r.Context(), fromID, body.ToTaskID, body.Kind); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *dependencyHandler) removeTaskDep(w http.ResponseWriter, r *http.Request) {
	fromID, err := uuid.Parse(chi.URLParam(r, "taskId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid task id")
		return
	}
	toID, err := uuid.Parse(chi.URLParam(r, "targetId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid target id")
		return
	}
	if err := h.svc.RemoveTaskDependency(r.Context(), fromID, toID); err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ── project graph handlers ───────────────────────────────────────────────────

func (h *dependencyHandler) projectGraph(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "projectId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid project id")
		return
	}
	graph, err := h.svc.GetProjectGraph(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, graph)
}

func (h *dependencyHandler) topologicalOrder(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "projectId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid project id")
		return
	}
	order, err := h.svc.GetTopologicalOrder(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, order)
}

func (h *dependencyHandler) independentSets(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "projectId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid project id")
		return
	}
	sets, err := h.svc.GetIndependentSets(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	if sets == nil {
		sets = []domain.IndependentSet{}
	}
	writeJSON(w, http.StatusOK, sets)
}

func (h *dependencyHandler) connectedComponents(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "projectId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid project id")
		return
	}
	components, err := h.svc.GetConnectedComponents(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	if components == nil {
		components = []domain.ConnectedComponent{}
	}
	writeJSON(w, http.StatusOK, components)
}

func (h *dependencyHandler) scopeConflicts(w http.ResponseWriter, r *http.Request) {
	projectID, err := uuid.Parse(chi.URLParam(r, "projectId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid project id")
		return
	}
	report, err := h.svc.GetScopeConflicts(r.Context(), projectID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, report)
}

func (h *dependencyHandler) checkProposedEdges(w http.ResponseWriter, r *http.Request) {
	projectID, err := uuid.Parse(chi.URLParam(r, "projectId"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid project id")
		return
	}
	var body struct {
		Edges []domain.ProposedEdge `json:"edges"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid request body")
		return
	}
	if len(body.Edges) == 0 {
		writeError(w, http.StatusBadRequest, "BAD_REQUEST", "edges must not be empty")
		return
	}
	result, err := h.svc.CheckProposedEdges(r.Context(), projectID, body.Edges)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, result)
}
