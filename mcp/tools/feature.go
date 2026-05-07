package tools

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/karlf/project-mcp-tracker/internal/domain"
)

// RegisterFeatureTools registers feature-related MCP tools.
func RegisterFeatureTools(s *server.MCPServer, svcs Services) {
	// get_feature
	s.AddTool(
		mcp.NewTool("get_feature",
			mcp.WithDescription("Get a feature by ID with full task list, criteria, notes, and branch info"),
			mcp.WithString("feature_id",
				mcp.Required(),
				mcp.Description("Feature UUID"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := getUUID(req, "feature_id")
			if err != nil {
				return nil, fmt.Errorf("tool/get_feature: %w", err)
			}
			feature, err := svcs.Feature.GetByID(ctx, id)
			if err != nil {
				return nil, fmt.Errorf("tool/get_feature: %w", err)
			}
			return resultJSON(feature)
		},
	)

	// list_features
	s.AddTool(
		mcp.NewTool("list_features",
			mcp.WithDescription("List features for a project, filterable by epic, status, and type"),
			mcp.WithString("project_id",
				mcp.Required(),
				mcp.Description("Project UUID"),
			),
			mcp.WithString("epic_id",
				mcp.Description("Filter by epic UUID"),
			),
			mcp.WithString("status",
				mcp.Description("Filter by status (not_started|in_progress|completed|failed)"),
			),
			mcp.WithString("type",
				mcp.Description("Filter by type (feature|phase)"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			projectID, err := getUUID(req, "project_id")
			if err != nil {
				return nil, fmt.Errorf("tool/list_features: %w", err)
			}
			epicID, err := getOptionalUUID(req, "epic_id")
			if err != nil {
				return nil, fmt.Errorf("tool/list_features: %w", err)
			}
			var statusPtr *domain.FeatureStatus
			if st := getString(req, "status"); st != "" {
				fs := domain.FeatureStatus(st)
				statusPtr = &fs
			}
			var typePtr *domain.FeatureType
			if t := getString(req, "type"); t != "" {
				ft := domain.FeatureType(t)
				typePtr = &ft
			}
			features, err := svcs.Feature.ListByProject(ctx, projectID, epicID, statusPtr, typePtr)
			if err != nil {
				return nil, fmt.Errorf("tool/list_features: %w", err)
			}
			return resultJSON(features)
		},
	)

	// update_feature_status
	s.AddTool(
		mcp.NewTool("update_feature_status",
			mcp.WithDescription("Update the status of a feature"),
			mcp.WithString("feature_id",
				mcp.Required(),
				mcp.Description("Feature UUID"),
			),
			mcp.WithString("status",
				mcp.Required(),
				mcp.Description("New status (not_started|in_progress|completed|failed)"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := getUUID(req, "feature_id")
			if err != nil {
				return nil, fmt.Errorf("tool/update_feature_status: %w", err)
			}
			status := domain.FeatureStatus(getString(req, "status"))
			feature, err := svcs.Feature.UpdateStatus(ctx, id, status)
			if err != nil {
				return nil, fmt.Errorf("tool/update_feature_status: %w", err)
			}
			return resultJSON(feature)
		},
	)

	// link_branch
	s.AddTool(
		mcp.NewTool("link_branch",
			mcp.WithDescription("Associate a git branch with a feature and update the project working branch"),
			mcp.WithString("feature_id",
				mcp.Required(),
				mcp.Description("Feature UUID"),
			),
			mcp.WithString("branch_name",
				mcp.Required(),
				mcp.Description("Branch name to link"),
			),
			mcp.WithString("base_branch",
				mcp.Description("Base branch this was cut from"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := getUUID(req, "feature_id")
			if err != nil {
				return nil, fmt.Errorf("tool/link_branch: %w", err)
			}
			branchName := getString(req, "branch_name")
			baseBranch := getString(req, "base_branch")
			if err := svcs.Git.LinkBranch(ctx, id, branchName, baseBranch); err != nil {
				return nil, fmt.Errorf("tool/link_branch: %w", err)
			}
			return resultJSON(map[string]string{"status": "ok"})
		},
	)

	// set_commit
	s.AddTool(
		mcp.NewTool("set_commit",
			mcp.WithDescription("Store a wrap commit hash on a feature"),
			mcp.WithString("feature_id",
				mcp.Required(),
				mcp.Description("Feature UUID"),
			),
			mcp.WithString("commit_hash",
				mcp.Required(),
				mcp.Description("Git commit hash"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := getUUID(req, "feature_id")
			if err != nil {
				return nil, fmt.Errorf("tool/set_commit: %w", err)
			}
			commitHash := getString(req, "commit_hash")
			if err := svcs.Git.SetCommit(ctx, id, commitHash); err != nil {
				return nil, fmt.Errorf("tool/set_commit: %w", err)
			}
			return resultJSON(map[string]string{"status": "ok"})
		},
	)

	// move_feature
	s.AddTool(
		mcp.NewTool("move_feature",
			mcp.WithDescription("Move a single feature to a target position"),
			mcp.WithString("feature_id",
				mcp.Required(),
				mcp.Description("Feature UUID"),
			),
			mcp.WithNumber("order_index",
				mcp.Required(),
				mcp.Description("Target 1-based position"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := getUUID(req, "feature_id")
			if err != nil {
				return nil, fmt.Errorf("tool/move_feature: %w", err)
			}
			idx := getInt(req, "order_index")
			// Look up the feature to get its projectID required by Move.
			feature, err := svcs.Feature.GetByID(ctx, id)
			if err != nil {
				return nil, fmt.Errorf("tool/move_feature: %w", err)
			}
			if err := svcs.Feature.Move(ctx, id, feature.ProjectID, idx); err != nil {
				return nil, fmt.Errorf("tool/move_feature: %w", err)
			}
			return resultJSON(map[string]string{"status": "ok"})
		},
	)

	// reorder_features
	s.AddTool(
		mcp.NewTool("reorder_features",
			mcp.WithDescription("Submit the full desired order of features as an ordered list of IDs"),
			mcp.WithString("project_id",
				mcp.Required(),
				mcp.Description("Project UUID"),
			),
			mcp.WithArray("ids",
				mcp.Required(),
				mcp.Description("Ordered list of feature UUIDs"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			projectID, err := getUUID(req, "project_id")
			if err != nil {
				return nil, fmt.Errorf("tool/reorder_features: %w", err)
			}
			rawIDs := getStringSlice(req, "ids")
			ids, err := parseUUIDs(rawIDs)
			if err != nil {
				return nil, fmt.Errorf("tool/reorder_features: %w", err)
			}
			if err := svcs.Feature.BulkReorder(ctx, projectID, ids); err != nil {
				return nil, fmt.Errorf("tool/reorder_features: %w", err)
			}
			return resultJSON(map[string]string{"status": "ok"})
		},
	)
}
