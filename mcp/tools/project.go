package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/karlf/project-mcp-tracker/internal/domain"
)

// RegisterProjectTools registers project, goal, tech stack, decision, roadmap,
// and epic ordering tools on the MCP server.
func RegisterProjectTools(s *server.MCPServer, svcs Services) {
	// create_project
	s.AddTool(
		mcp.NewTool("create_project",
			mcp.WithDescription("Create a new project"),
			mcp.WithString("name", mcp.Required(), mcp.Description("Project name")),
			mcp.WithString("description", mcp.Description("Project description")),
			mcp.WithString("default_branch", mcp.Description("Default git branch (e.g. main)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			in := domain.CreateProjectInput{
				Name:          getString(req, "name"),
				Description:   getString(req, "description"),
				DefaultBranch: getString(req, "default_branch"),
			}
			p, err := svcs.Project.Create(ctx, in)
			if err != nil {
				return nil, fmt.Errorf("tool/create_project: %w", err)
			}
			return resultJSON(p)
		},
	)

	// update_project
	s.AddTool(
		mcp.NewTool("update_project",
			mcp.WithDescription("Update project metadata"),
			mcp.WithString("project_id", mcp.Required(), mcp.Description("Project UUID")),
			mcp.WithString("name", mcp.Required(), mcp.Description("Project name")),
			mcp.WithString("description", mcp.Description("Project description")),
			mcp.WithString("default_branch", mcp.Description("Default git branch")),
			mcp.WithString("status", mcp.Description("Project status (planning|active|on_hold|completed|archived)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := getUUID(req, "project_id")
			if err != nil {
				return nil, fmt.Errorf("tool/update_project: %w", err)
			}
			in := domain.UpdateProjectInput{
				Name:          getString(req, "name"),
				Description:   getString(req, "description"),
				DefaultBranch: getString(req, "default_branch"),
				Status:        domain.ProjectStatus(getString(req, "status")),
			}
			p, err := svcs.Project.Update(ctx, id, in)
			if err != nil {
				return nil, fmt.Errorf("tool/update_project: %w", err)
			}
			return resultJSON(p)
		},
	)

	// delete_project
	s.AddTool(
		mcp.NewTool("delete_project",
			mcp.WithDescription("Delete a project by ID"),
			mcp.WithString("project_id", mcp.Required(), mcp.Description("Project UUID")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := getUUID(req, "project_id")
			if err != nil {
				return nil, fmt.Errorf("tool/delete_project: %w", err)
			}
			if err := svcs.Project.Delete(ctx, id); err != nil {
				return nil, fmt.Errorf("tool/delete_project: %w", err)
			}
			return mcp.NewToolResultText("project deleted"), nil
		},
	)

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

	// create_goal
	s.AddTool(
		mcp.NewTool("create_goal",
			mcp.WithDescription("Create a new project goal"),
			mcp.WithString("project_id", mcp.Required(), mcp.Description("Project UUID")),
			mcp.WithString("description", mcp.Required(), mcp.Description("Goal description")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			projectID, err := getUUID(req, "project_id")
			if err != nil {
				return nil, fmt.Errorf("tool/create_goal: %w", err)
			}
			in := domain.CreateGoalInput{
				Description: getString(req, "description"),
			}
			g, err := svcs.Goal.Create(ctx, projectID, in)
			if err != nil {
				return nil, fmt.Errorf("tool/create_goal: %w", err)
			}
			return resultJSON(g)
		},
	)

	// update_goal
	s.AddTool(
		mcp.NewTool("update_goal",
			mcp.WithDescription("Update a goal's description"),
			mcp.WithString("goal_id", mcp.Required(), mcp.Description("Goal UUID")),
			mcp.WithString("description", mcp.Required(), mcp.Description("Goal description")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := getUUID(req, "goal_id")
			if err != nil {
				return nil, fmt.Errorf("tool/update_goal: %w", err)
			}
			in := domain.UpdateGoalInput{
				Description: getString(req, "description"),
			}
			g, err := svcs.Goal.Update(ctx, id, in)
			if err != nil {
				return nil, fmt.Errorf("tool/update_goal: %w", err)
			}
			return resultJSON(g)
		},
	)

	// delete_goal
	s.AddTool(
		mcp.NewTool("delete_goal",
			mcp.WithDescription("Delete a goal by ID"),
			mcp.WithString("goal_id", mcp.Required(), mcp.Description("Goal UUID")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := getUUID(req, "goal_id")
			if err != nil {
				return nil, fmt.Errorf("tool/delete_goal: %w", err)
			}
			if err := svcs.Goal.Delete(ctx, id); err != nil {
				return nil, fmt.Errorf("tool/delete_goal: %w", err)
			}
			return mcp.NewToolResultText("goal deleted"), nil
		},
	)

	// reorder_goals
	s.AddTool(
		mcp.NewTool("reorder_goals",
			mcp.WithDescription("Move a single goal to a target position"),
			mcp.WithString("goal_id", mcp.Required(), mcp.Description("Goal UUID")),
			mcp.WithNumber("order_index", mcp.Required(), mcp.Description("Target 1-based position")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := getUUID(req, "goal_id")
			if err != nil {
				return nil, fmt.Errorf("tool/reorder_goals: %w", err)
			}
			idx := getInt(req, "order_index")
			if err := svcs.Goal.Move(ctx, id, idx); err != nil {
				return nil, fmt.Errorf("tool/reorder_goals: %w", err)
			}
			return resultJSON(map[string]string{"status": "ok"})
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

	// create_tech_stack_entry
	s.AddTool(
		mcp.NewTool("create_tech_stack_entry",
			mcp.WithDescription("Add a tech stack entry to a project"),
			mcp.WithString("project_id", mcp.Required(), mcp.Description("Project UUID")),
			mcp.WithString("concern", mcp.Required(), mcp.Description("Area of concern (e.g. database, auth)")),
			mcp.WithString("choice", mcp.Required(), mcp.Description("Technology chosen")),
			mcp.WithString("rationale", mcp.Description("Rationale for the choice")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			projectID, err := getUUID(req, "project_id")
			if err != nil {
				return nil, fmt.Errorf("tool/create_tech_stack_entry: %w", err)
			}
			in := domain.CreateTechStackInput{
				Concern:   getString(req, "concern"),
				Choice:    getString(req, "choice"),
				Rationale: getString(req, "rationale"),
			}
			e, err := svcs.TechStack.Create(ctx, projectID, in)
			if err != nil {
				return nil, fmt.Errorf("tool/create_tech_stack_entry: %w", err)
			}
			return resultJSON(e)
		},
	)

	// update_tech_stack_entry
	s.AddTool(
		mcp.NewTool("update_tech_stack_entry",
			mcp.WithDescription("Update a tech stack entry"),
			mcp.WithString("entry_id", mcp.Required(), mcp.Description("TechStackEntry UUID")),
			mcp.WithString("concern", mcp.Required(), mcp.Description("Area of concern")),
			mcp.WithString("choice", mcp.Required(), mcp.Description("Technology chosen")),
			mcp.WithString("rationale", mcp.Description("Rationale for the choice")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := getUUID(req, "entry_id")
			if err != nil {
				return nil, fmt.Errorf("tool/update_tech_stack_entry: %w", err)
			}
			in := domain.UpdateTechStackInput{
				Concern:   getString(req, "concern"),
				Choice:    getString(req, "choice"),
				Rationale: getString(req, "rationale"),
			}
			e, err := svcs.TechStack.Update(ctx, id, in)
			if err != nil {
				return nil, fmt.Errorf("tool/update_tech_stack_entry: %w", err)
			}
			return resultJSON(e)
		},
	)

	// delete_tech_stack_entry
	s.AddTool(
		mcp.NewTool("delete_tech_stack_entry",
			mcp.WithDescription("Delete a tech stack entry by ID"),
			mcp.WithString("entry_id", mcp.Required(), mcp.Description("TechStackEntry UUID")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := getUUID(req, "entry_id")
			if err != nil {
				return nil, fmt.Errorf("tool/delete_tech_stack_entry: %w", err)
			}
			if err := svcs.TechStack.Delete(ctx, id); err != nil {
				return nil, fmt.Errorf("tool/delete_tech_stack_entry: %w", err)
			}
			return mcp.NewToolResultText("tech stack entry deleted"), nil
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

	// create_decision
	s.AddTool(
		mcp.NewTool("create_decision",
			mcp.WithDescription("Create a decision. If outcome is provided the decision is immediately marked as decided."),
			mcp.WithString("project_id", mcp.Required(), mcp.Description("Project UUID")),
			mcp.WithString("title", mcp.Required(), mcp.Description("Decision title")),
			mcp.WithString("context", mcp.Description("Background context and options considered")),
			mcp.WithString("outcome", mcp.Description("Chosen outcome — if set, status becomes 'decided'")),
			mcp.WithString("rationale", mcp.Description("Why this outcome was chosen")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			projectID, err := getUUID(req, "project_id")
			if err != nil {
				return nil, fmt.Errorf("tool/create_decision: %w", err)
			}
			in := domain.CreateDecisionInput{
				Title:       getString(req, "title"),
				Description: getString(req, "context"),
			}
			d, err := svcs.Decision.Create(ctx, projectID, in)
			if err != nil {
				return nil, fmt.Errorf("tool/create_decision: %w", err)
			}
			if outcome := getString(req, "outcome"); outcome != "" {
				d, err = svcs.Decision.Resolve(ctx, d.ID, outcome, getString(req, "rationale"))
				if err != nil {
					return nil, fmt.Errorf("tool/create_decision: resolve: %w", err)
				}
			}
			return resultJSON(d)
		},
	)

	// update_decision
	s.AddTool(
		mcp.NewTool("update_decision",
			mcp.WithDescription("Update a decision's title, context, outcome, and rationale"),
			mcp.WithString("decision_id", mcp.Required(), mcp.Description("Decision UUID")),
			mcp.WithString("title", mcp.Required(), mcp.Description("Decision title")),
			mcp.WithString("context", mcp.Description("Background context and options considered")),
			mcp.WithString("outcome", mcp.Description("Chosen outcome — if set, status becomes 'decided'")),
			mcp.WithString("rationale", mcp.Description("Why this outcome was chosen")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := getUUID(req, "decision_id")
			if err != nil {
				return nil, fmt.Errorf("tool/update_decision: %w", err)
			}
			in := domain.CreateDecisionInput{
				Title:       getString(req, "title"),
				Description: getString(req, "context"),
			}
			d, err := svcs.Decision.Update(ctx, id, in)
			if err != nil {
				return nil, fmt.Errorf("tool/update_decision: %w", err)
			}
			if outcome := getString(req, "outcome"); outcome != "" {
				d, err = svcs.Decision.Resolve(ctx, id, outcome, getString(req, "rationale"))
				if err != nil {
					return nil, fmt.Errorf("tool/update_decision: resolve: %w", err)
				}
			}
			return resultJSON(d)
		},
	)

	// delete_decision
	s.AddTool(
		mcp.NewTool("delete_decision",
			mcp.WithDescription("Delete a decision by ID"),
			mcp.WithString("decision_id", mcp.Required(), mcp.Description("Decision UUID")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := getUUID(req, "decision_id")
			if err != nil {
				return nil, fmt.Errorf("tool/delete_decision: %w", err)
			}
			if err := svcs.Decision.Delete(ctx, id); err != nil {
				return nil, fmt.Errorf("tool/delete_decision: %w", err)
			}
			return mcp.NewToolResultText("decision deleted"), nil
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

	// create_epic
	s.AddTool(
		mcp.NewTool("create_epic",
			mcp.WithDescription("Create a new epic for a project"),
			mcp.WithString("project_id", mcp.Required(), mcp.Description("Project UUID")),
			mcp.WithString("name", mcp.Required(), mcp.Description("Epic name")),
			mcp.WithString("description", mcp.Description("Epic description")),
			mcp.WithString("status", mcp.Description("Epic status (not_started|in_progress|completed|failed)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			projectID, err := getUUID(req, "project_id")
			if err != nil {
				return nil, fmt.Errorf("tool/create_epic: %w", err)
			}
			in := domain.CreateEpicInput{
				Name:        getString(req, "name"),
				Description: getString(req, "description"),
			}
			if s := getString(req, "status"); s != "" {
				status := domain.EpicStatus(s)
				in.Status = &status
			}
			e, err := svcs.Epic.Create(ctx, projectID, in)
			if err != nil {
				return nil, fmt.Errorf("tool/create_epic: %w", err)
			}
			return resultJSON(e)
		},
	)

	// get_epic
	s.AddTool(
		mcp.NewTool("get_epic",
			mcp.WithDescription("Get an epic by ID"),
			mcp.WithString("epic_id", mcp.Required(), mcp.Description("Epic UUID")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := getUUID(req, "epic_id")
			if err != nil {
				return nil, fmt.Errorf("tool/get_epic: %w", err)
			}
			e, err := svcs.Epic.GetByID(ctx, id)
			if err != nil {
				return nil, fmt.Errorf("tool/get_epic: %w", err)
			}
			return resultJSON(e)
		},
	)

	// list_epics
	s.AddTool(
		mcp.NewTool("list_epics",
			mcp.WithDescription("List all epics for a project"),
			mcp.WithString("project_id", mcp.Required(), mcp.Description("Project UUID")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			projectID, err := getUUID(req, "project_id")
			if err != nil {
				return nil, fmt.Errorf("tool/list_epics: %w", err)
			}
			epics, err := svcs.Epic.ListByProject(ctx, projectID)
			if err != nil {
				return nil, fmt.Errorf("tool/list_epics: %w", err)
			}
			return resultJSON(epics)
		},
	)

	// update_epic
	s.AddTool(
		mcp.NewTool("update_epic",
			mcp.WithDescription("Update an epic's name, description, and optionally status"),
			mcp.WithString("epic_id", mcp.Required(), mcp.Description("Epic UUID")),
			mcp.WithString("name", mcp.Required(), mcp.Description("Epic name")),
			mcp.WithString("description", mcp.Description("Epic description")),
			mcp.WithString("status", mcp.Description("Epic status (not_started|in_progress|completed|failed)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := getUUID(req, "epic_id")
			if err != nil {
				return nil, fmt.Errorf("tool/update_epic: %w", err)
			}
			in := domain.UpdateEpicInput{
				Name:        getString(req, "name"),
				Description: getString(req, "description"),
			}
			if s := getString(req, "status"); s != "" {
				status := domain.EpicStatus(s)
				in.Status = &status
			}
			e, err := svcs.Epic.Update(ctx, id, in)
			if err != nil {
				return nil, fmt.Errorf("tool/update_epic: %w", err)
			}
			return resultJSON(e)
		},
	)

	// update_epic_status
	s.AddTool(
		mcp.NewTool("update_epic_status",
			mcp.WithDescription("Update the status of an epic"),
			mcp.WithString("epic_id", mcp.Required(), mcp.Description("Epic UUID")),
			mcp.WithString("status", mcp.Required(), mcp.Description("New status (not_started|in_progress|completed|failed)")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := getUUID(req, "epic_id")
			if err != nil {
				return nil, fmt.Errorf("tool/update_epic_status: %w", err)
			}
			status := domain.EpicStatus(getString(req, "status"))
			e, err := svcs.Epic.UpdateStatus(ctx, id, status)
			if err != nil {
				return nil, fmt.Errorf("tool/update_epic_status: %w", err)
			}
			return resultJSON(e)
		},
	)

	// delete_epic
	s.AddTool(
		mcp.NewTool("delete_epic",
			mcp.WithDescription("Delete an epic by ID"),
			mcp.WithString("epic_id", mcp.Required(), mcp.Description("Epic UUID")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := getUUID(req, "epic_id")
			if err != nil {
				return nil, fmt.Errorf("tool/delete_epic: %w", err)
			}
			if err := svcs.Epic.Delete(ctx, id); err != nil {
				return nil, fmt.Errorf("tool/delete_epic: %w", err)
			}
			return mcp.NewToolResultText("epic deleted"), nil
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
				mcp.WithStringItems(),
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

	// batch_create_goals
	s.AddTool(
		mcp.NewTool("batch_create_goals",
			mcp.WithDescription("Create multiple goals at once for a project. Accepts a JSON array of goal objects."),
			mcp.WithString("project_id", mcp.Required(), mcp.Description("Project UUID")),
			mcp.WithString("goals_json", mcp.Required(), mcp.Description(`JSON array of goal objects, each with: description (required)`)),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			projectID, err := getUUID(req, "project_id")
			if err != nil {
				return nil, fmt.Errorf("tool/batch_create_goals: %w", err)
			}
			var inputs []domain.CreateGoalInput
			if err := json.Unmarshal([]byte(getString(req, "goals_json")), &inputs); err != nil {
				return nil, fmt.Errorf("tool/batch_create_goals: invalid goals_json: %w", err)
			}
			results := make([]*domain.ProjectGoal, 0, len(inputs))
			for i, in := range inputs {
				g, err := svcs.Goal.Create(ctx, projectID, in)
				if err != nil {
					return nil, fmt.Errorf("tool/batch_create_goals: item %d: %w", i, err)
				}
				results = append(results, g)
			}
			return resultJSON(results)
		},
	)

	// batch_create_epics
	s.AddTool(
		mcp.NewTool("batch_create_epics",
			mcp.WithDescription("Create multiple epics at once for a project. Accepts a JSON array of epic objects."),
			mcp.WithString("project_id", mcp.Required(), mcp.Description("Project UUID")),
			mcp.WithString("epics_json", mcp.Required(), mcp.Description(`JSON array of epic objects, each with: name (required), description`)),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			projectID, err := getUUID(req, "project_id")
			if err != nil {
				return nil, fmt.Errorf("tool/batch_create_epics: %w", err)
			}
			var inputs []domain.CreateEpicInput
			if err := json.Unmarshal([]byte(getString(req, "epics_json")), &inputs); err != nil {
				return nil, fmt.Errorf("tool/batch_create_epics: invalid epics_json: %w", err)
			}
			results := make([]*domain.Epic, 0, len(inputs))
			for i, in := range inputs {
				e, err := svcs.Epic.Create(ctx, projectID, in)
				if err != nil {
					return nil, fmt.Errorf("tool/batch_create_epics: item %d: %w", i, err)
				}
				results = append(results, e)
			}
			return resultJSON(results)
		},
	)

	// batch_create_decisions
	s.AddTool(
		mcp.NewTool("batch_create_decisions",
			mcp.WithDescription("Create multiple decisions at once for a project. Accepts a JSON array of decision objects."),
			mcp.WithString("project_id", mcp.Required(), mcp.Description("Project UUID")),
			mcp.WithString("decisions_json", mcp.Required(), mcp.Description(`JSON array of decision objects, each with: title (required), description, outcome, rationale. If outcome is set the decision is immediately marked decided.`)),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			projectID, err := getUUID(req, "project_id")
			if err != nil {
				return nil, fmt.Errorf("tool/batch_create_decisions: %w", err)
			}
			type decisionInput struct {
				Title       string `json:"title"`
				Description string `json:"description"`
				Outcome     string `json:"outcome"`
				Rationale   string `json:"rationale"`
			}
			var inputs []decisionInput
			if err := json.Unmarshal([]byte(getString(req, "decisions_json")), &inputs); err != nil {
				return nil, fmt.Errorf("tool/batch_create_decisions: invalid decisions_json: %w", err)
			}
			results := make([]*domain.Decision, 0, len(inputs))
			for i, in := range inputs {
				d, err := svcs.Decision.Create(ctx, projectID, domain.CreateDecisionInput{
					Title:       in.Title,
					Description: in.Description,
				})
				if err != nil {
					return nil, fmt.Errorf("tool/batch_create_decisions: item %d: %w", i, err)
				}
				if in.Outcome != "" {
					d, err = svcs.Decision.Resolve(ctx, d.ID, in.Outcome, in.Rationale)
					if err != nil {
						return nil, fmt.Errorf("tool/batch_create_decisions: item %d resolve: %w", i, err)
					}
				}
				results = append(results, d)
			}
			return resultJSON(results)
		},
	)

	// batch_create_tech_stack
	s.AddTool(
		mcp.NewTool("batch_create_tech_stack",
			mcp.WithDescription("Create multiple tech stack entries at once for a project. Accepts a JSON array of tech stack objects."),
			mcp.WithString("project_id", mcp.Required(), mcp.Description("Project UUID")),
			mcp.WithString("tech_stack_json", mcp.Required(), mcp.Description(`JSON array of tech stack objects, each with: concern (required), choice (required), rationale`)),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			projectID, err := getUUID(req, "project_id")
			if err != nil {
				return nil, fmt.Errorf("tool/batch_create_tech_stack: %w", err)
			}
			var inputs []domain.CreateTechStackInput
			if err := json.Unmarshal([]byte(getString(req, "tech_stack_json")), &inputs); err != nil {
				return nil, fmt.Errorf("tool/batch_create_tech_stack: invalid tech_stack_json: %w", err)
			}
			results := make([]*domain.TechStackEntry, 0, len(inputs))
			for i, in := range inputs {
				t, err := svcs.TechStack.Create(ctx, projectID, in)
				if err != nil {
					return nil, fmt.Errorf("tool/batch_create_tech_stack: item %d: %w", i, err)
				}
				results = append(results, t)
			}
			return resultJSON(results)
		},
	)
}
