package tools

import "github.com/karlf/project-mcp-tracker/internal/service"

// Services holds all application services needed by the MCP tool handlers.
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
	Git        *service.GitService
	Dependency *service.DependencyService
	Gap        *service.GapService
}
