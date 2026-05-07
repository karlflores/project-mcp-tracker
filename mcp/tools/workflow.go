package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/google/uuid"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/karlf/project-mcp-tracker/internal/domain"
)

// RegisterWorkflowTools registers high-level compound tools that replace
// multiple sequential calls with a single atomic operation.
func RegisterWorkflowTools(s *server.MCPServer, svcs Services) {

	// start_session
	s.AddTool(
		mcp.NewTool("start_session",
			mcp.WithDescription(
				"Bootstrap a working session from a repo path. Reads .mcp-tracker.json, "+
					"returns the project, its roadmap, and all open decisions in one call. "+
					"Call this instead of get_project_context + get_roadmap + list_decisions at session start.",
			),
			mcp.WithString("path",
				mcp.Required(),
				mcp.Description("Absolute path to the repository root containing .mcp-tracker.json"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			dir := getString(req, "path")
			if dir == "" {
				return nil, fmt.Errorf("tool/start_session: path is required")
			}

			src := filepath.Join(dir, contextFileName)
			raw, err := os.ReadFile(src)
			if err != nil {
				if os.IsNotExist(err) {
					return nil, fmt.Errorf(
						"tool/start_session: %s not found in %s — "+
							"create a project with scaffold_project then call init_project_context",
						contextFileName, dir,
					)
				}
				return nil, fmt.Errorf("tool/start_session: read %s: %w", src, err)
			}

			var pc projectContextFile
			if err := json.Unmarshal(raw, &pc); err != nil {
				return nil, fmt.Errorf("tool/start_session: parse %s: %w", src, err)
			}
			id, err := uuid.Parse(pc.ProjectID)
			if err != nil {
				return nil, fmt.Errorf("tool/start_session: invalid project_id in %s: %w", src, err)
			}

			project, err := svcs.Project.GetByID(ctx, id)
			if err != nil {
				return nil, fmt.Errorf("tool/start_session: get project: %w", err)
			}

			roadmap, err := svcs.Roadmap.GetRoadmap(ctx, id)
			if err != nil {
				return nil, fmt.Errorf("tool/start_session: get roadmap: %w", err)
			}

			open := domain.DecisionStatusOpen
			decisions, err := svcs.Decision.ListByProject(ctx, id, &open)
			if err != nil {
				return nil, fmt.Errorf("tool/start_session: list decisions: %w", err)
			}
			if decisions == nil {
				decisions = []*domain.Decision{}
			}

			return resultJSON(struct {
				Context       projectContextFile `json:"context"`
				Project       any                `json:"project"`
				Roadmap       any                `json:"roadmap"`
				OpenDecisions []*domain.Decision `json:"open_decisions"`
			}{pc, project, roadmap, decisions})
		},
	)

	// start_feature
	s.AddTool(
		mcp.NewTool("start_feature",
			mcp.WithDescription(
				"Begin work on a feature in one call: marks it in_progress, links the git branch, "+
					"and returns the feature with its full task list. "+
					"Replaces: update_feature_status + link_branch + get_feature + list_tasks.",
			),
			mcp.WithString("feature_id",
				mcp.Required(),
				mcp.Description("Feature UUID"),
			),
			mcp.WithString("branch_name",
				mcp.Required(),
				mcp.Description("Git branch name for this feature (e.g. feat/add-login)"),
			),
			mcp.WithString("base_branch",
				mcp.Description("Branch this feature was cut from (defaults to project default_branch if omitted)"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := getUUID(req, "feature_id")
			if err != nil {
				return nil, fmt.Errorf("tool/start_feature: %w", err)
			}
			branchName := getString(req, "branch_name")
			if branchName == "" {
				return nil, fmt.Errorf("tool/start_feature: branch_name is required")
			}

			// Link branch (also updates project.working_branch).
			if err := svcs.Git.LinkBranch(ctx, id, branchName, getString(req, "base_branch")); err != nil {
				return nil, fmt.Errorf("tool/start_feature: link branch: %w", err)
			}

			// UpdateStatus returns the full feature row — branch_name is already persisted so this
			// RETURNING will include it.
			feature, err := svcs.Feature.UpdateStatus(ctx, id, domain.FeatureStatusInProgress)
			if err != nil {
				return nil, fmt.Errorf("tool/start_feature: update status: %w", err)
			}

			tasks, err := svcs.Task.ListByFeature(ctx, id)
			if err != nil {
				return nil, fmt.Errorf("tool/start_feature: list tasks: %w", err)
			}
			if tasks == nil {
				tasks = []*domain.Task{}
			}

			return resultJSON(struct {
				*domain.Feature
				Tasks []*domain.Task `json:"tasks"`
			}{feature, tasks})
		},
	)

	// complete_feature
	s.AddTool(
		mcp.NewTool("complete_feature",
			mcp.WithDescription(
				"Finish a feature in one call: marks all incomplete tasks as completed, "+
					"optionally records the wrap commit hash, then marks the feature itself as completed. "+
					"Replaces: update_task_status (×N) + set_commit + update_feature_status.",
			),
			mcp.WithString("feature_id",
				mcp.Required(),
				mcp.Description("Feature UUID"),
			),
			mcp.WithString("commit_hash",
				mcp.Description("Optional git commit hash of the wrap commit"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := getUUID(req, "feature_id")
			if err != nil {
				return nil, fmt.Errorf("tool/complete_feature: %w", err)
			}

			// Complete all incomplete tasks.
			tasks, err := svcs.Task.ListByFeature(ctx, id)
			if err != nil {
				return nil, fmt.Errorf("tool/complete_feature: list tasks: %w", err)
			}
			tasksCompleted := 0
			for _, t := range tasks {
				if t.Status != domain.TaskStatusCompleted {
					if _, err := svcs.Task.UpdateStatus(ctx, t.ID, domain.TaskStatusCompleted); err != nil {
						return nil, fmt.Errorf("tool/complete_feature: complete task %s: %w", t.ID, err)
					}
					tasksCompleted++
				}
			}

			// Record commit if provided.
			commitHash := getString(req, "commit_hash")
			if commitHash != "" {
				if err := svcs.Git.SetCommit(ctx, id, commitHash); err != nil {
					return nil, fmt.Errorf("tool/complete_feature: set commit: %w", err)
				}
			}

			// Mark feature completed.
			feature, err := svcs.Feature.UpdateStatus(ctx, id, domain.FeatureStatusCompleted)
			if err != nil {
				return nil, fmt.Errorf("tool/complete_feature: update status: %w", err)
			}

			return resultJSON(struct {
				*domain.Feature
				TasksCompleted int    `json:"tasks_completed"`
				CommitRecorded string `json:"commit_recorded,omitempty"`
			}{feature, tasksCompleted, commitHash})
		},
	)
}
