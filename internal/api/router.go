package api

import (
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"

	"github.com/karlf/project-mcp-tracker/internal/api/handler"
	"github.com/karlf/project-mcp-tracker/internal/api/middleware"
	"github.com/karlf/project-mcp-tracker/internal/repository"
	"github.com/karlf/project-mcp-tracker/internal/service"
)

// Services groups all application services needed by the router.
type Services struct {
	Project    *service.ProjectService
	Goal       *service.GoalService
	TechStack  *service.TechStackService
	Decision   *service.DecisionService
	Epic       *service.EpicService
	Feature    *service.FeatureService
	Task       *service.TaskService
	UserStory  *service.UserStoryService
	Backlog    *service.BacklogService
	Document   *service.DocumentService
	Roadmap    *service.RoadmapService
	Export     *service.ExportService
	Dependency *service.DependencyService
	Gap        *service.GapService
}

// Repos groups repositories needed directly by handlers (e.g. for branch/commit ops).
type Repos struct {
	Feature repository.FeatureRepository
}

// NewRouter builds and returns the fully configured chi router.
func NewRouter(svcs Services, repos Repos, allowedOrigins []string, logger *slog.Logger) http.Handler {
	r := chi.NewRouter()

	// Global middleware stack
	r.Use(middleware.RequestID)
	r.Use(middleware.Recover(logger))
	r.Use(middleware.Logging(logger))
	r.Use(middleware.CORS(allowedOrigins))
	r.Use(chiMiddleware.StripSlashes)

	projectHandler := handler.NewProjectHandler(svcs.Project, svcs.Roadmap, svcs.Export)
	goalHandler := handler.NewGoalHandler(svcs.Goal)
	techHandler := handler.NewTechStackHandler(svcs.TechStack)
	decisionHandler := handler.NewDecisionHandler(svcs.Decision)
	epicHandler := handler.NewEpicHandler(svcs.Epic)
	featureHandler := handler.NewFeatureHandler(svcs.Feature, repos.Feature)
	taskHandler := handler.NewTaskHandler(svcs.Task)
	userStoryHandler := handler.NewUserStoryHandler(svcs.UserStory)
	backlogHandler := handler.NewBacklogHandler(svcs.Backlog)
	documentHandler := handler.NewDocumentHandler(svcs.Document)
	depHandler := handler.NewDependencyHandler(svcs.Dependency)
	gapHandler := handler.NewGapHandler(svcs.Gap)

	r.Mount("/docs", handler.DocsHandler())

	r.Route("/api/v1", func(r chi.Router) {
		// Projects
		r.Route("/projects", projectHandler.Routes())

		// Goals — nested under project, standalone by id
		r.Route("/projects/{projectId}/goals", goalHandler.NestedRoutes())
		r.Route("/goals", goalHandler.StandaloneRoutes())

		// Tech Stack
		r.Route("/projects/{projectId}/techstack", techHandler.NestedRoutes())
		r.Route("/techstack", techHandler.StandaloneRoutes())

		// Decisions
		r.Route("/projects/{projectId}/decisions", decisionHandler.NestedRoutes())
		r.Route("/decisions", decisionHandler.StandaloneRoutes())

		// Epics
		r.Route("/projects/{projectId}/epics", epicHandler.NestedRoutes())
		r.Route("/epics", epicHandler.StandaloneRoutes())

		// Features
		r.Route("/projects/{projectId}/features", featureHandler.NestedRoutes())
		r.Route("/features", featureHandler.StandaloneRoutes())

		// Feature dependency & graph routes
		r.Mount("/projects/{projectId}", depHandler.ProjectRoutes())
		r.Mount("/features/{featureId}", depHandler.FeatureRoutes())

		// Tasks
		r.Route("/features/{featureId}/tasks", taskHandler.NestedRoutes())
		r.Route("/tasks", taskHandler.StandaloneRoutes())

		// Task dependency routes
		r.Mount("/tasks/{taskId}", depHandler.TaskRoutes())

		// User Stories
		r.Route("/features/{featureId}/user-stories", userStoryHandler.NestedRoutes())
		r.Route("/user-stories", userStoryHandler.StandaloneRoutes())

		// Backlog
		r.Route("/projects/{projectId}/backlog", backlogHandler.NestedRoutes())
		r.Route("/backlog", backlogHandler.StandaloneRoutes())

		// Documents
		r.Route("/projects/{projectId}/documents", documentHandler.NestedRoutes())
		r.Route("/documents", documentHandler.StandaloneRoutes())

		// Gaps
		r.Route("/projects/{projectId}/gaps", gapHandler.NestedRoutes())
		r.Route("/gaps", gapHandler.StandaloneRoutes())
	})

	return r
}
