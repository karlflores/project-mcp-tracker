package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/karlf/project-mcp-tracker/internal/domain"
)

// RegisterTaskTools registers task-related MCP tools.
func RegisterTaskTools(s *server.MCPServer, svcs Services) {
	// create_task
	s.AddTool(
		mcp.NewTool("create_task",
			mcp.WithDescription("Create a new task for a feature"),
			mcp.WithString("feature_id", mcp.Required(), mcp.Description("Feature UUID")),
			mcp.WithString("name", mcp.Required(), mcp.Description("Task name")),
			mcp.WithString("description", mcp.Description("Task description")),
			mcp.WithString("testing_criteria", mcp.Description("Testing criteria for this task")),
			mcp.WithString("user_story_id", mcp.Description("Optional user story UUID to link")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			featureID, err := getUUID(req, "feature_id")
			if err != nil {
				return nil, fmt.Errorf("tool/create_task: %w", err)
			}
			userStoryID, err := getOptionalUUID(req, "user_story_id")
			if err != nil {
				return nil, fmt.Errorf("tool/create_task: %w", err)
			}
			in := domain.CreateTaskInput{
				UserStoryID:     userStoryID,
				Name:            getString(req, "name"),
				Description:     getString(req, "description"),
				TestingCriteria: getString(req, "testing_criteria"),
			}
			t, err := svcs.Task.Create(ctx, featureID, in)
			if err != nil {
				return nil, fmt.Errorf("tool/create_task: %w", err)
			}
			return resultJSON(t)
		},
	)

	// update_task
	s.AddTool(
		mcp.NewTool("update_task",
			mcp.WithDescription("Update a task's fields"),
			mcp.WithString("task_id", mcp.Required(), mcp.Description("Task UUID")),
			mcp.WithString("name", mcp.Required(), mcp.Description("Task name")),
			mcp.WithString("description", mcp.Description("Task description")),
			mcp.WithString("testing_criteria", mcp.Description("Testing criteria for this task")),
			mcp.WithString("user_story_id", mcp.Description("Optional user story UUID")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := getUUID(req, "task_id")
			if err != nil {
				return nil, fmt.Errorf("tool/update_task: %w", err)
			}
			userStoryID, err := getOptionalUUID(req, "user_story_id")
			if err != nil {
				return nil, fmt.Errorf("tool/update_task: %w", err)
			}
			in := domain.UpdateTaskInput{
				UserStoryID:     userStoryID,
				Name:            getString(req, "name"),
				Description:     getString(req, "description"),
				TestingCriteria: getString(req, "testing_criteria"),
			}
			t, err := svcs.Task.Update(ctx, id, in)
			if err != nil {
				return nil, fmt.Errorf("tool/update_task: %w", err)
			}
			return resultJSON(t)
		},
	)

	// delete_task
	s.AddTool(
		mcp.NewTool("delete_task",
			mcp.WithDescription("Delete a task by ID"),
			mcp.WithString("task_id", mcp.Required(), mcp.Description("Task UUID")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := getUUID(req, "task_id")
			if err != nil {
				return nil, fmt.Errorf("tool/delete_task: %w", err)
			}
			if err := svcs.Task.Delete(ctx, id); err != nil {
				return nil, fmt.Errorf("tool/delete_task: %w", err)
			}
			return mcp.NewToolResultText("task deleted"), nil
		},
	)

	// batch_create_tasks
	s.AddTool(
		mcp.NewTool("batch_create_tasks",
			mcp.WithDescription("Create multiple tasks at once for a feature. Accepts a JSON array of task objects."),
			mcp.WithString("feature_id", mcp.Required(), mcp.Description("Feature UUID")),
			mcp.WithString("tasks_json", mcp.Required(), mcp.Description("JSON array of task objects, each with name, description, user_story_id")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			featureID, err := getUUID(req, "feature_id")
			if err != nil {
				return nil, fmt.Errorf("tool/batch_create_tasks: %w", err)
			}
			raw := getString(req, "tasks_json")
			var inputs []domain.CreateTaskInput
			if err := json.Unmarshal([]byte(raw), &inputs); err != nil {
				return nil, fmt.Errorf("tool/batch_create_tasks: invalid tasks_json: %w", err)
			}
			results := make([]*domain.Task, 0, len(inputs))
			for i, in := range inputs {
				t, err := svcs.Task.Create(ctx, featureID, in)
				if err != nil {
					return nil, fmt.Errorf("tool/batch_create_tasks: item %d: %w", i, err)
				}
				results = append(results, t)
			}
			return resultJSON(results)
		},
	)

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

	// bulk_update_task_status
	s.AddTool(
		mcp.NewTool("bulk_update_task_status",
			mcp.WithDescription("Update the status of multiple tasks in one call"),
			mcp.WithArray("ids",
				mcp.Required(),
				mcp.Description("List of task UUIDs to update"),
				mcp.WithStringItems(),
			),
			mcp.WithString("status",
				mcp.Required(),
				mcp.Description("New status for all tasks (not_started|in_progress|completed|failed)"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			rawIDs := getStringSlice(req, "ids")
			ids, err := parseUUIDs(rawIDs)
			if err != nil {
				return nil, fmt.Errorf("tool/bulk_update_task_status: %w", err)
			}
			status := domain.TaskStatus(getString(req, "status"))
			tasks, err := svcs.Task.BulkUpdateStatus(ctx, ids, status)
			if err != nil {
				return nil, fmt.Errorf("tool/bulk_update_task_status: %w", err)
			}
			return resultJSON(tasks)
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
				mcp.WithStringItems(),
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

	// find_tasks
	s.AddTool(
		mcp.NewTool("find_tasks",
			mcp.WithDescription("Search for tasks by name substring. Omit project_id to search across all projects. Returns matching tasks with their project_id, feature_id, feature_name, and status."),
			mcp.WithString("q",
				mcp.Required(),
				mcp.Description("Name substring to search for (case-insensitive)"),
			),
			mcp.WithString("project_id",
				mcp.Description("Optional project UUID to restrict search to one project"),
			),
			mcp.WithNumber("limit",
				mcp.Description("Max results (default 50)"),
			),
			mcp.WithNumber("offset",
				mcp.Description("Pagination offset (default 0)"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			projectID, err := getOptionalUUID(req, "project_id")
			if err != nil {
				return nil, fmt.Errorf("tool/find_tasks: %w", err)
			}
			limit := getInt(req, "limit")
			if limit <= 0 {
				limit = 50
			}
			results, err := svcs.Task.Search(ctx, projectID, getString(req, "q"), limit, getInt(req, "offset"))
			if err != nil {
				return nil, fmt.Errorf("tool/find_tasks: %w", err)
			}
			return resultJSON(results)
		},
	)
}
