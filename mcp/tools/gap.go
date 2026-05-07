package tools

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/karlf/project-mcp-tracker/internal/domain"
)

// RegisterGapTools registers gap-related MCP tools.
func RegisterGapTools(s *server.MCPServer, svcs Services) {
	// create_gap
	s.AddTool(
		mcp.NewTool("create_gap",
			mcp.WithDescription("Record a gap (shortcoming, unknown, or risk) identified during project scoping or implementation. Optionally link to a feature, task, user story, or epic."),
			mcp.WithString("project_id", mcp.Required(), mcp.Description("Project UUID")),
			mcp.WithString("title", mcp.Required(), mcp.Description("Short title for the gap")),
			mcp.WithString("description", mcp.Description("Detailed description of the gap")),
			mcp.WithString("kind", mcp.Description("Gap kind: technical|process|scope|dependency|performance|security|unknown")),
			mcp.WithString("priority", mcp.Description("Priority: low|medium|high|critical")),
			mcp.WithString("source", mcp.Description("Source: agent|user|graph_analysis")),
			mcp.WithString("feature_id", mcp.Description("Optional feature UUID to link")),
			mcp.WithString("task_id", mcp.Description("Optional task UUID to link")),
			mcp.WithString("user_story_id", mcp.Description("Optional user story UUID to link")),
			mcp.WithString("epic_id", mcp.Description("Optional epic UUID to link")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			projectID, err := getUUID(req, "project_id")
			if err != nil {
				return nil, fmt.Errorf("tool/create_gap: %w", err)
			}
			featureID, err := getOptionalUUID(req, "feature_id")
			if err != nil {
				return nil, fmt.Errorf("tool/create_gap: %w", err)
			}
			taskID, err := getOptionalUUID(req, "task_id")
			if err != nil {
				return nil, fmt.Errorf("tool/create_gap: %w", err)
			}
			userStoryID, err := getOptionalUUID(req, "user_story_id")
			if err != nil {
				return nil, fmt.Errorf("tool/create_gap: %w", err)
			}
			epicID, err := getOptionalUUID(req, "epic_id")
			if err != nil {
				return nil, fmt.Errorf("tool/create_gap: %w", err)
			}
			in := domain.CreateGapInput{
				Title:       getString(req, "title"),
				Description: getString(req, "description"),
				Kind:        domain.GapKind(getString(req, "kind")),
				Priority:    domain.GapPriority(getString(req, "priority")),
				Source:      getString(req, "source"),
				FeatureID:   featureID,
				TaskID:      taskID,
				UserStoryID: userStoryID,
				EpicID:      epicID,
			}
			g, err := svcs.Gap.Create(ctx, projectID, in)
			if err != nil {
				return nil, fmt.Errorf("tool/create_gap: %w", err)
			}
			return resultJSON(g)
		},
	)

	// list_gaps
	s.AddTool(
		mcp.NewTool("list_gaps",
			mcp.WithDescription("List gaps for a project, with optional filters."),
			mcp.WithString("project_id", mcp.Required(), mcp.Description("Project UUID")),
			mcp.WithString("status", mcp.Description("Filter by status: open|acknowledged|resolved|wont_fix")),
			mcp.WithString("kind", mcp.Description("Filter by kind: technical|process|scope|dependency|performance|security|unknown")),
			mcp.WithString("priority", mcp.Description("Filter by priority: low|medium|high|critical")),
			mcp.WithString("feature_id", mcp.Description("Filter by feature UUID")),
			mcp.WithString("epic_id", mcp.Description("Filter by epic UUID")),
			mcp.WithNumber("limit", mcp.Description("Max records to return (default 100)")),
			mcp.WithNumber("offset", mcp.Description("Records to skip")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			projectID, err := getUUID(req, "project_id")
			if err != nil {
				return nil, fmt.Errorf("tool/list_gaps: %w", err)
			}
			var filter domain.GapFilter
			if s := getString(req, "status"); s != "" {
				v := domain.GapStatus(s)
				filter.Status = &v
			}
			if s := getString(req, "kind"); s != "" {
				v := domain.GapKind(s)
				filter.Kind = &v
			}
			if s := getString(req, "priority"); s != "" {
				v := domain.GapPriority(s)
				filter.Priority = &v
			}
			featureID, err := getOptionalUUID(req, "feature_id")
			if err != nil {
				return nil, fmt.Errorf("tool/list_gaps: %w", err)
			}
			filter.FeatureID = featureID
			epicID, err := getOptionalUUID(req, "epic_id")
			if err != nil {
				return nil, fmt.Errorf("tool/list_gaps: %w", err)
			}
			filter.EpicID = epicID
			limit := getInt(req, "limit")
			offset := getInt(req, "offset")
			if limit == 0 {
				limit = 100
			}
			gaps, err := svcs.Gap.ListByProject(ctx, projectID, filter, limit, offset)
			if err != nil {
				return nil, fmt.Errorf("tool/list_gaps: %w", err)
			}
			return resultJSON(gaps)
		},
	)

	// get_gap
	s.AddTool(
		mcp.NewTool("get_gap",
			mcp.WithDescription("Get a gap by ID."),
			mcp.WithString("gap_id", mcp.Required(), mcp.Description("Gap UUID")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := getUUID(req, "gap_id")
			if err != nil {
				return nil, fmt.Errorf("tool/get_gap: %w", err)
			}
			g, err := svcs.Gap.GetByID(ctx, id)
			if err != nil {
				return nil, fmt.Errorf("tool/get_gap: %w", err)
			}
			return resultJSON(g)
		},
	)

	// update_gap
	s.AddTool(
		mcp.NewTool("update_gap",
			mcp.WithDescription("Update a gap's fields."),
			mcp.WithString("gap_id", mcp.Required(), mcp.Description("Gap UUID")),
			mcp.WithString("title", mcp.Required(), mcp.Description("Gap title")),
			mcp.WithString("description", mcp.Description("Gap description")),
			mcp.WithString("kind", mcp.Description("Gap kind")),
			mcp.WithString("priority", mcp.Description("Priority: low|medium|high|critical")),
			mcp.WithString("status", mcp.Description("Status: open|acknowledged|resolved|wont_fix")),
			mcp.WithString("feature_id", mcp.Description("Optional feature UUID")),
			mcp.WithString("task_id", mcp.Description("Optional task UUID")),
			mcp.WithString("user_story_id", mcp.Description("Optional user story UUID")),
			mcp.WithString("epic_id", mcp.Description("Optional epic UUID")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := getUUID(req, "gap_id")
			if err != nil {
				return nil, fmt.Errorf("tool/update_gap: %w", err)
			}
			featureID, err := getOptionalUUID(req, "feature_id")
			if err != nil {
				return nil, fmt.Errorf("tool/update_gap: %w", err)
			}
			taskID, err := getOptionalUUID(req, "task_id")
			if err != nil {
				return nil, fmt.Errorf("tool/update_gap: %w", err)
			}
			userStoryID, err := getOptionalUUID(req, "user_story_id")
			if err != nil {
				return nil, fmt.Errorf("tool/update_gap: %w", err)
			}
			epicID, err := getOptionalUUID(req, "epic_id")
			if err != nil {
				return nil, fmt.Errorf("tool/update_gap: %w", err)
			}
			in := domain.UpdateGapInput{
				Title:       getString(req, "title"),
				Description: getString(req, "description"),
				Kind:        domain.GapKind(getString(req, "kind")),
				Priority:    domain.GapPriority(getString(req, "priority")),
				Status:      domain.GapStatus(getString(req, "status")),
				FeatureID:   featureID,
				TaskID:      taskID,
				UserStoryID: userStoryID,
				EpicID:      epicID,
			}
			g, err := svcs.Gap.Update(ctx, id, in)
			if err != nil {
				return nil, fmt.Errorf("tool/update_gap: %w", err)
			}
			return resultJSON(g)
		},
	)

	// delete_gap
	s.AddTool(
		mcp.NewTool("delete_gap",
			mcp.WithDescription("Delete a gap by ID."),
			mcp.WithString("gap_id", mcp.Required(), mcp.Description("Gap UUID")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := getUUID(req, "gap_id")
			if err != nil {
				return nil, fmt.Errorf("tool/delete_gap: %w", err)
			}
			if err := svcs.Gap.Delete(ctx, id); err != nil {
				return nil, fmt.Errorf("tool/delete_gap: %w", err)
			}
			return mcp.NewToolResultText("gap deleted"), nil
		},
	)

	// acknowledge_gap
	s.AddTool(
		mcp.NewTool("acknowledge_gap",
			mcp.WithDescription("Mark a gap as acknowledged."),
			mcp.WithString("gap_id", mcp.Required(), mcp.Description("Gap UUID")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := getUUID(req, "gap_id")
			if err != nil {
				return nil, fmt.Errorf("tool/acknowledge_gap: %w", err)
			}
			g, err := svcs.Gap.Acknowledge(ctx, id)
			if err != nil {
				return nil, fmt.Errorf("tool/acknowledge_gap: %w", err)
			}
			return resultJSON(g)
		},
	)

	// resolve_gap
	s.AddTool(
		mcp.NewTool("resolve_gap",
			mcp.WithDescription("Mark a gap as resolved."),
			mcp.WithString("gap_id", mcp.Required(), mcp.Description("Gap UUID")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := getUUID(req, "gap_id")
			if err != nil {
				return nil, fmt.Errorf("tool/resolve_gap: %w", err)
			}
			g, err := svcs.Gap.Resolve(ctx, id)
			if err != nil {
				return nil, fmt.Errorf("tool/resolve_gap: %w", err)
			}
			return resultJSON(g)
		},
	)
}
