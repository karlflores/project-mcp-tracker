package tools

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/karlf/project-mcp-tracker/internal/domain"
)

// RegisterBacklogTools registers backlog-related MCP tools.
func RegisterBacklogTools(s *server.MCPServer, svcs Services) {
	// list_backlog
	s.AddTool(
		mcp.NewTool("list_backlog",
			mcp.WithDescription("List backlog items for a project, filterable by status, type, and priority"),
			mcp.WithString("project_id",
				mcp.Required(),
				mcp.Description("Project UUID"),
			),
			mcp.WithString("status",
				mcp.Description("Filter by status (open|in_progress|resolved|wont_fix)"),
			),
			mcp.WithString("type",
				mcp.Description("Filter by type (bug|feature|improvement|tech_debt|question)"),
			),
			mcp.WithString("priority",
				mcp.Description("Filter by priority (low|medium|high|critical)"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			projectID, err := getUUID(req, "project_id")
			if err != nil {
				return nil, fmt.Errorf("tool/list_backlog: %w", err)
			}
			var statusPtr *domain.BacklogStatus
			if s := getString(req, "status"); s != "" {
				bs := domain.BacklogStatus(s)
				statusPtr = &bs
			}
			var typePtr *domain.BacklogType
			if t := getString(req, "type"); t != "" {
				bt := domain.BacklogType(t)
				typePtr = &bt
			}
			var priorityPtr *domain.Priority
			if p := getString(req, "priority"); p != "" {
				pr := domain.Priority(p)
				priorityPtr = &pr
			}
			items, err := svcs.Backlog.ListByProject(ctx, projectID, statusPtr, typePtr, priorityPtr, 200, 0)
			if err != nil {
				return nil, fmt.Errorf("tool/list_backlog: %w", err)
			}
			return resultJSON(items)
		},
	)

	// add_backlog_item
	s.AddTool(
		mcp.NewTool("add_backlog_item",
			mcp.WithDescription("Add a backlog item (bug, idea, tech debt, question) to a project"),
			mcp.WithString("project_id",
				mcp.Required(),
				mcp.Description("Project UUID"),
			),
			mcp.WithString("title",
				mcp.Required(),
				mcp.Description("Item title"),
			),
			mcp.WithString("description",
				mcp.Description("Item description (markdown)"),
			),
			mcp.WithString("type",
				mcp.Description("Item type (bug|feature|improvement|tech_debt|question)"),
			),
			mcp.WithString("priority",
				mcp.Description("Priority (low|medium|high|critical)"),
			),
			mcp.WithString("source",
				mcp.Description("Where this item came from (e.g. 'testing phase 3')"),
			),
			mcp.WithString("feature_id",
				mcp.Description("Optional feature UUID that surfaced this item"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			projectID, err := getUUID(req, "project_id")
			if err != nil {
				return nil, fmt.Errorf("tool/add_backlog_item: %w", err)
			}
			featureID, err := getOptionalUUID(req, "feature_id")
			if err != nil {
				return nil, fmt.Errorf("tool/add_backlog_item: %w", err)
			}
			input := domain.CreateBacklogInput{
				Title:       getString(req, "title"),
				Description: getString(req, "description"),
				Type:        domain.BacklogType(getString(req, "type")),
				Priority:    domain.Priority(getString(req, "priority")),
				Source:      getString(req, "source"),
				FeatureID:   featureID,
			}
			item, err := svcs.Backlog.Add(ctx, projectID, input)
			if err != nil {
				return nil, fmt.Errorf("tool/add_backlog_item: %w", err)
			}
			return resultJSON(item)
		},
	)

	// update_backlog_status
	s.AddTool(
		mcp.NewTool("update_backlog_status",
			mcp.WithDescription("Update the status of a backlog item"),
			mcp.WithString("backlog_id",
				mcp.Required(),
				mcp.Description("Backlog item UUID"),
			),
			mcp.WithString("status",
				mcp.Required(),
				mcp.Description("New status (open|in_progress|resolved|wont_fix)"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := getUUID(req, "backlog_id")
			if err != nil {
				return nil, fmt.Errorf("tool/update_backlog_status: %w", err)
			}
			status := domain.BacklogStatus(getString(req, "status"))
			item, err := svcs.Backlog.UpdateStatus(ctx, id, status)
			if err != nil {
				return nil, fmt.Errorf("tool/update_backlog_status: %w", err)
			}
			return resultJSON(item)
		},
	)

	// promote_backlog_to_feature
	s.AddTool(
		mcp.NewTool("promote_backlog_to_feature",
			mcp.WithDescription("Promote a backlog item into a full Feature and return the new feature"),
			mcp.WithString("backlog_id",
				mcp.Required(),
				mcp.Description("Backlog item UUID"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := getUUID(req, "backlog_id")
			if err != nil {
				return nil, fmt.Errorf("tool/promote_backlog_to_feature: %w", err)
			}
			feature, err := svcs.Backlog.Promote(ctx, id)
			if err != nil {
				return nil, fmt.Errorf("tool/promote_backlog_to_feature: %w", err)
			}
			return resultJSON(feature)
		},
	)
}
