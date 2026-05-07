package tools

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/karlf/project-mcp-tracker/internal/domain"
)

// RegisterTaskTools registers task-related MCP tools.
func RegisterTaskTools(s *server.MCPServer, svcs Services) {
	// get_task
	s.AddTool(
		mcp.NewTool("get_task",
			mcp.WithDescription("Get a single task by ID"),
			mcp.WithString("task_id",
				mcp.Required(),
				mcp.Description("Task UUID"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := getUUID(req, "task_id")
			if err != nil {
				return nil, fmt.Errorf("tool/get_task: %w", err)
			}
			task, err := svcs.Task.GetByID(ctx, id)
			if err != nil {
				return nil, fmt.Errorf("tool/get_task: %w", err)
			}
			return resultJSON(task)
		},
	)

	// list_tasks
	s.AddTool(
		mcp.NewTool("list_tasks",
			mcp.WithDescription("List all tasks for a feature"),
			mcp.WithString("feature_id",
				mcp.Required(),
				mcp.Description("Feature UUID"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := getUUID(req, "feature_id")
			if err != nil {
				return nil, fmt.Errorf("tool/list_tasks: %w", err)
			}
			tasks, err := svcs.Task.ListByFeature(ctx, id)
			if err != nil {
				return nil, fmt.Errorf("tool/list_tasks: %w", err)
			}
			return resultJSON(tasks)
		},
	)

	// update_task_status
	s.AddTool(
		mcp.NewTool("update_task_status",
			mcp.WithDescription("Update the status of a task"),
			mcp.WithString("task_id",
				mcp.Required(),
				mcp.Description("Task UUID"),
			),
			mcp.WithString("status",
				mcp.Required(),
				mcp.Description("New status (not_started|in_progress|completed|failed)"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := getUUID(req, "task_id")
			if err != nil {
				return nil, fmt.Errorf("tool/update_task_status: %w", err)
			}
			status := domain.TaskStatus(getString(req, "status"))
			task, err := svcs.Task.UpdateStatus(ctx, id, status)
			if err != nil {
				return nil, fmt.Errorf("tool/update_task_status: %w", err)
			}
			return resultJSON(task)
		},
	)

	// move_task
	s.AddTool(
		mcp.NewTool("move_task",
			mcp.WithDescription("Move a single task to a target position"),
			mcp.WithString("task_id",
				mcp.Required(),
				mcp.Description("Task UUID"),
			),
			mcp.WithNumber("order_index",
				mcp.Required(),
				mcp.Description("Target 1-based position"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := getUUID(req, "task_id")
			if err != nil {
				return nil, fmt.Errorf("tool/move_task: %w", err)
			}
			idx := getInt(req, "order_index")
			// Look up the task to get its featureID.
			task, err := svcs.Task.GetByID(ctx, id)
			if err != nil {
				return nil, fmt.Errorf("tool/move_task: %w", err)
			}
			if err := svcs.Task.Move(ctx, id, task.FeatureID, idx); err != nil {
				return nil, fmt.Errorf("tool/move_task: %w", err)
			}
			return resultJSON(map[string]string{"status": "ok"})
		},
	)

	// reorder_tasks
	s.AddTool(
		mcp.NewTool("reorder_tasks",
			mcp.WithDescription("Submit the full desired order of tasks as an ordered list of IDs"),
			mcp.WithString("feature_id",
				mcp.Required(),
				mcp.Description("Feature UUID"),
			),
			mcp.WithArray("ids",
				mcp.Required(),
				mcp.Description("Ordered list of task UUIDs"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			featureID, err := getUUID(req, "feature_id")
			if err != nil {
				return nil, fmt.Errorf("tool/reorder_tasks: %w", err)
			}
			rawIDs := getStringSlice(req, "ids")
			ids, err := parseUUIDs(rawIDs)
			if err != nil {
				return nil, fmt.Errorf("tool/reorder_tasks: %w", err)
			}
			if err := svcs.Task.BulkReorder(ctx, featureID, ids); err != nil {
				return nil, fmt.Errorf("tool/reorder_tasks: %w", err)
			}
			return resultJSON(map[string]string{"status": "ok"})
		},
	)
}
