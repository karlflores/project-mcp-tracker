package tools

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/karlf/project-mcp-tracker/internal/domain"
)

// RegisterProjectTools registers project, goal, tech stack, decision, roadmap,
// and epic ordering tools on the MCP server.
func RegisterProjectTools(s *server.MCPServer, svcs Services) {
	// list_projects
	s.AddTool(
		mcp.NewTool("list_projects",
			mcp.WithDescription("List all projects, optionally filtered by status"),
			mcp.WithString("status",
				mcp.Description("Filter by project status (planning|active|on_hold|completed|archived)"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			var statusPtr *domain.ProjectStatus
			if st := getString(req, "status"); st != "" {
				s := domain.ProjectStatus(st)
				statusPtr = &s
			}
			projects, err := svcs.Project.List(ctx, statusPtr, 200, 0)
			if err != nil {
				return nil, fmt.Errorf("tool/list_projects: %w", err)
			}
			return resultJSON(projects)
		},
	)

	// get_project
	s.AddTool(
		mcp.NewTool("get_project",
			mcp.WithDescription("Get a project by ID"),
			mcp.WithString("project_id",
				mcp.Required(),
				mcp.Description("Project UUID"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := getUUID(req, "project_id")
			if err != nil {
				return nil, fmt.Errorf("tool/get_project: %w", err)
			}
			project, err := svcs.Project.GetByID(ctx, id)
			if err != nil {
				return nil, fmt.Errorf("tool/get_project: %w", err)
			}
			return resultJSON(project)
		},
	)

	// get_working_branch
	s.AddTool(
		mcp.NewTool("get_working_branch",
			mcp.WithDescription("Get the currently active working branch for a project"),
			mcp.WithString("project_id",
				mcp.Required(),
				mcp.Description("Project UUID"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := getUUID(req, "project_id")
			if err != nil {
				return nil, fmt.Errorf("tool/get_working_branch: %w", err)
			}
			branch, err := svcs.Project.GetWorkingBranch(ctx, id)
			if err != nil {
				return nil, fmt.Errorf("tool/get_working_branch: %w", err)
			}
			return resultJSON(map[string]string{"working_branch": branch})
		},
	)

	// set_working_branch
	s.AddTool(
		mcp.NewTool("set_working_branch",
			mcp.WithDescription("Set the active working branch on a project"),
			mcp.WithString("project_id",
				mcp.Required(),
				mcp.Description("Project UUID"),
			),
			mcp.WithString("branch_name",
				mcp.Required(),
				mcp.Description("Branch name to set as working branch"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := getUUID(req, "project_id")
			if err != nil {
				return nil, fmt.Errorf("tool/set_working_branch: %w", err)
			}
			branch := getString(req, "branch_name")
			project, err := svcs.Project.SetWorkingBranch(ctx, id, &branch)
			if err != nil {
				return nil, fmt.Errorf("tool/set_working_branch: %w", err)
			}
			return resultJSON(project)
		},
	)

	// list_goals
	s.AddTool(
		mcp.NewTool("list_goals",
			mcp.WithDescription("List all goals for a project"),
			mcp.WithString("project_id",
				mcp.Required(),
				mcp.Description("Project UUID"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := getUUID(req, "project_id")
			if err != nil {
				return nil, fmt.Errorf("tool/list_goals: %w", err)
			}
			goals, err := svcs.Goal.ListByProject(ctx, id)
			if err != nil {
				return nil, fmt.Errorf("tool/list_goals: %w", err)
			}
			return resultJSON(goals)
		},
	)

	// mark_goal_achieved
	s.AddTool(
		mcp.NewTool("mark_goal_achieved",
			mcp.WithDescription("Mark a goal as achieved or not achieved"),
			mcp.WithString("goal_id",
				mcp.Required(),
				mcp.Description("Goal UUID"),
			),
			mcp.WithBoolean("achieved",
				mcp.Required(),
				mcp.Description("True to mark achieved, false to unmark"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := getUUID(req, "goal_id")
			if err != nil {
				return nil, fmt.Errorf("tool/mark_goal_achieved: %w", err)
			}
			achieved := getBool(req, "achieved")
			goal, err := svcs.Goal.MarkAchieved(ctx, id, achieved)
			if err != nil {
				return nil, fmt.Errorf("tool/mark_goal_achieved: %w", err)
			}
			return resultJSON(goal)
		},
	)

	// list_tech_stack
	s.AddTool(
		mcp.NewTool("list_tech_stack",
			mcp.WithDescription("List all tech stack entries for a project"),
			mcp.WithString("project_id",
				mcp.Required(),
				mcp.Description("Project UUID"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := getUUID(req, "project_id")
			if err != nil {
				return nil, fmt.Errorf("tool/list_tech_stack: %w", err)
			}
			entries, err := svcs.TechStack.ListByProject(ctx, id)
			if err != nil {
				return nil, fmt.Errorf("tool/list_tech_stack: %w", err)
			}
			return resultJSON(entries)
		},
	)

	// list_decisions
	s.AddTool(
		mcp.NewTool("list_decisions",
			mcp.WithDescription("List decisions for a project, optionally filtered by status"),
			mcp.WithString("project_id",
				mcp.Required(),
				mcp.Description("Project UUID"),
			),
			mcp.WithString("status",
				mcp.Description("Filter by status (open|decided|deferred)"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := getUUID(req, "project_id")
			if err != nil {
				return nil, fmt.Errorf("tool/list_decisions: %w", err)
			}
			var statusPtr *domain.DecisionStatus
			if st := getString(req, "status"); st != "" {
				ds := domain.DecisionStatus(st)
				statusPtr = &ds
			}
			decisions, err := svcs.Decision.ListByProject(ctx, id, statusPtr)
			if err != nil {
				return nil, fmt.Errorf("tool/list_decisions: %w", err)
			}
			return resultJSON(decisions)
		},
	)

	// resolve_decision
	s.AddTool(
		mcp.NewTool("resolve_decision",
			mcp.WithDescription("Record the outcome and rationale for an open decision"),
			mcp.WithString("decision_id",
				mcp.Required(),
				mcp.Description("Decision UUID"),
			),
			mcp.WithString("outcome",
				mcp.Required(),
				mcp.Description("The decision that was made"),
			),
			mcp.WithString("rationale",
				mcp.Description("Why this outcome was chosen"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := getUUID(req, "decision_id")
			if err != nil {
				return nil, fmt.Errorf("tool/resolve_decision: %w", err)
			}
			outcome := getString(req, "outcome")
			rationale := getString(req, "rationale")
			decision, err := svcs.Decision.Resolve(ctx, id, outcome, rationale)
			if err != nil {
				return nil, fmt.Errorf("tool/resolve_decision: %w", err)
			}
			return resultJSON(decision)
		},
	)

	// defer_decision
	s.AddTool(
		mcp.NewTool("defer_decision",
			mcp.WithDescription("Mark a decision as deferred"),
			mcp.WithString("decision_id",
				mcp.Required(),
				mcp.Description("Decision UUID"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := getUUID(req, "decision_id")
			if err != nil {
				return nil, fmt.Errorf("tool/defer_decision: %w", err)
			}
			decision, err := svcs.Decision.Defer(ctx, id)
			if err != nil {
				return nil, fmt.Errorf("tool/defer_decision: %w", err)
			}
			return resultJSON(decision)
		},
	)

	// reopen_decision
	s.AddTool(
		mcp.NewTool("reopen_decision",
			mcp.WithDescription("Reopen a decided or deferred decision"),
			mcp.WithString("decision_id",
				mcp.Required(),
				mcp.Description("Decision UUID"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := getUUID(req, "decision_id")
			if err != nil {
				return nil, fmt.Errorf("tool/reopen_decision: %w", err)
			}
			decision, err := svcs.Decision.Reopen(ctx, id)
			if err != nil {
				return nil, fmt.Errorf("tool/reopen_decision: %w", err)
			}
			return resultJSON(decision)
		},
	)

	// get_roadmap
	s.AddTool(
		mcp.NewTool("get_roadmap",
			mcp.WithDescription("Get the high-level roadmap for a project (epics with features, status, and task counts)"),
			mcp.WithString("project_id",
				mcp.Required(),
				mcp.Description("Project UUID"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := getUUID(req, "project_id")
			if err != nil {
				return nil, fmt.Errorf("tool/get_roadmap: %w", err)
			}
			roadmap, err := svcs.Roadmap.GetRoadmap(ctx, id)
			if err != nil {
				return nil, fmt.Errorf("tool/get_roadmap: %w", err)
			}
			return resultJSON(roadmap)
		},
	)

	// move_epic
	s.AddTool(
		mcp.NewTool("move_epic",
			mcp.WithDescription("Move a single epic to a target position"),
			mcp.WithString("epic_id",
				mcp.Required(),
				mcp.Description("Epic UUID"),
			),
			mcp.WithNumber("order_index",
				mcp.Required(),
				mcp.Description("Target 1-based position"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := getUUID(req, "epic_id")
			if err != nil {
				return nil, fmt.Errorf("tool/move_epic: %w", err)
			}
			idx := getInt(req, "order_index")
			if err := svcs.Epic.Move(ctx, id, idx); err != nil {
				return nil, fmt.Errorf("tool/move_epic: %w", err)
			}
			return resultJSON(map[string]string{"status": "ok"})
		},
	)

	// reorder_epics
	s.AddTool(
		mcp.NewTool("reorder_epics",
			mcp.WithDescription("Submit the full desired order of epics as an ordered list of IDs"),
			mcp.WithString("project_id",
				mcp.Required(),
				mcp.Description("Project UUID"),
			),
			mcp.WithArray("ids",
				mcp.Required(),
				mcp.Description("Ordered list of epic UUIDs"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			projectID, err := getUUID(req, "project_id")
			if err != nil {
				return nil, fmt.Errorf("tool/reorder_epics: %w", err)
			}
			rawIDs := getStringSlice(req, "ids")
			ids, err := parseUUIDs(rawIDs)
			if err != nil {
				return nil, fmt.Errorf("tool/reorder_epics: %w", err)
			}
			if err := svcs.Epic.BulkReorder(ctx, projectID, ids); err != nil {
				return nil, fmt.Errorf("tool/reorder_epics: %w", err)
			}
			return resultJSON(map[string]string{"status": "ok"})
		},
	)
}
