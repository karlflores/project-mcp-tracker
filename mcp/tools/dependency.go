package tools

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/karlf/project-mcp-tracker/internal/domain"
)

func RegisterDependencyTools(s *server.MCPServer, svcs Services) {
	s.AddTool(mcp.NewTool("add_feature_dependency",
		mcp.WithDescription("Mark that one feature blocks another (or relates to it). kind: 'blocks' | 'relates_to'"),
		mcp.WithString("from_feature_id", mcp.Required()),
		mcp.WithString("to_feature_id", mcp.Required()),
		mcp.WithString("kind"),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		fromID, err := getUUID(req, "from_feature_id")
		if err != nil {
			return nil, fmt.Errorf("tool/add_feature_dependency: %w", err)
		}
		toID, err := getUUID(req, "to_feature_id")
		if err != nil {
			return nil, fmt.Errorf("tool/add_feature_dependency: %w", err)
		}
		kind := domain.DependencyKindBlocks
		if k := getString(req, "kind"); k != "" {
			kind = domain.DependencyKind(k)
		}
		if err := svcs.Dependency.AddFeatureDependency(ctx, fromID, toID, kind); err != nil {
			return nil, fmt.Errorf("tool/add_feature_dependency: %w", err)
		}
		return mcp.NewToolResultText("dependency added"), nil
	})

	s.AddTool(mcp.NewTool("remove_feature_dependency",
		mcp.WithDescription("Remove a dependency link between two features."),
		mcp.WithString("from_feature_id", mcp.Required()),
		mcp.WithString("to_feature_id", mcp.Required()),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		fromID, err := getUUID(req, "from_feature_id")
		if err != nil {
			return nil, fmt.Errorf("tool/remove_feature_dependency: %w", err)
		}
		toID, err := getUUID(req, "to_feature_id")
		if err != nil {
			return nil, fmt.Errorf("tool/remove_feature_dependency: %w", err)
		}
		if err := svcs.Dependency.RemoveFeatureDependency(ctx, fromID, toID); err != nil {
			return nil, fmt.Errorf("tool/remove_feature_dependency: %w", err)
		}
		return mcp.NewToolResultText("dependency removed"), nil
	})

	s.AddTool(mcp.NewTool("list_feature_dependencies",
		mcp.WithDescription("List all dependency edges touching a feature (both incoming and outgoing)."),
		mcp.WithString("feature_id", mcp.Required()),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		id, err := getUUID(req, "feature_id")
		if err != nil {
			return nil, fmt.Errorf("tool/list_feature_dependencies: %w", err)
		}
		deps, err := svcs.Dependency.ListFeatureDependencies(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("tool/list_feature_dependencies: %w", err)
		}
		return resultJSON(deps)
	})

	s.AddTool(mcp.NewTool("get_project_graph",
		mcp.WithDescription("Return the full feature dependency graph for a project (nodes + edges)."),
		mcp.WithString("project_id", mcp.Required()),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		id, err := getUUID(req, "project_id")
		if err != nil {
			return nil, fmt.Errorf("tool/get_project_graph: %w", err)
		}
		graph, err := svcs.Dependency.GetProjectGraph(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("tool/get_project_graph: %w", err)
		}
		return resultJSON(graph)
	})

	s.AddTool(mcp.NewTool("get_topological_order",
		mcp.WithDescription("Return features in implementation order. Each group can be worked on simultaneously after the previous group is complete. Also reports cycles if any exist."),
		mcp.WithString("project_id", mcp.Required()),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		id, err := getUUID(req, "project_id")
		if err != nil {
			return nil, fmt.Errorf("tool/get_topological_order: %w", err)
		}
		order, err := svcs.Dependency.GetTopologicalOrder(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("tool/get_topological_order: %w", err)
		}
		return resultJSON(order)
	})

	s.AddTool(mcp.NewTool("get_independent_sets",
		mcp.WithDescription("Partition features into independent sets — members of the same set have no dependency edges between them and can be assigned to parallel agents with no conflict risk."),
		mcp.WithString("project_id", mcp.Required()),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		id, err := getUUID(req, "project_id")
		if err != nil {
			return nil, fmt.Errorf("tool/get_independent_sets: %w", err)
		}
		sets, err := svcs.Dependency.GetIndependentSets(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("tool/get_independent_sets: %w", err)
		}
		return resultJSON(sets)
	})

	s.AddTool(mcp.NewTool("get_connected_components",
		mcp.WithDescription("Return weakly connected clusters of features for a project. Each cluster contains features reachable from each other via any dependency edge. Highlights clusters that span multiple epics, which may indicate misaligned epic boundaries."),
		mcp.WithString("project_id", mcp.Required()),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		id, err := getUUID(req, "project_id")
		if err != nil {
			return nil, fmt.Errorf("tool/get_connected_components: %w", err)
		}
		components, err := svcs.Dependency.GetConnectedComponents(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("tool/get_connected_components: %w", err)
		}
		return resultJSON(components)
	})

	s.AddTool(mcp.NewTool("get_feature_complexity",
		mcp.WithDescription("Return complexity signals for a feature: in/out degree, whether it is a critical bottleneck, and decomposition suggestions."),
		mcp.WithString("feature_id", mcp.Required()),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		id, err := getUUID(req, "feature_id")
		if err != nil {
			return nil, fmt.Errorf("tool/get_feature_complexity: %w", err)
		}
		report, err := svcs.Dependency.GetComplexityReport(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("tool/get_feature_complexity: %w", err)
		}
		return resultJSON(report)
	})

	s.AddTool(mcp.NewTool("add_task_dependency",
		mcp.WithDescription("Mark that one task blocks another. kind: 'blocks' | 'relates_to'"),
		mcp.WithString("from_task_id", mcp.Required()),
		mcp.WithString("to_task_id", mcp.Required()),
		mcp.WithString("kind"),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		fromID, err := getUUID(req, "from_task_id")
		if err != nil {
			return nil, fmt.Errorf("tool/add_task_dependency: %w", err)
		}
		toID, err := getUUID(req, "to_task_id")
		if err != nil {
			return nil, fmt.Errorf("tool/add_task_dependency: %w", err)
		}
		kind := domain.DependencyKindBlocks
		if k := getString(req, "kind"); k != "" {
			kind = domain.DependencyKind(k)
		}
		if err := svcs.Dependency.AddTaskDependency(ctx, fromID, toID, kind); err != nil {
			return nil, fmt.Errorf("tool/add_task_dependency: %w", err)
		}
		return mcp.NewToolResultText("task dependency added"), nil
	})

	s.AddTool(mcp.NewTool("remove_task_dependency",
		mcp.WithDescription("Remove a dependency link between two tasks."),
		mcp.WithString("from_task_id", mcp.Required()),
		mcp.WithString("to_task_id", mcp.Required()),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		fromID, err := getUUID(req, "from_task_id")
		if err != nil {
			return nil, fmt.Errorf("tool/remove_task_dependency: %w", err)
		}
		toID, err := getUUID(req, "to_task_id")
		if err != nil {
			return nil, fmt.Errorf("tool/remove_task_dependency: %w", err)
		}
		if err := svcs.Dependency.RemoveTaskDependency(ctx, fromID, toID); err != nil {
			return nil, fmt.Errorf("tool/remove_task_dependency: %w", err)
		}
		return mcp.NewToolResultText("task dependency removed"), nil
	})

	s.AddTool(mcp.NewTool("list_task_dependencies",
		mcp.WithDescription("List all dependency edges touching a task."),
		mcp.WithString("task_id", mcp.Required()),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		id, err := getUUID(req, "task_id")
		if err != nil {
			return nil, fmt.Errorf("tool/list_task_dependencies: %w", err)
		}
		deps, err := svcs.Dependency.ListTaskDependencies(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("tool/list_task_dependencies: %w", err)
		}
		return resultJSON(deps)
	})

	s.AddTool(mcp.NewTool("get_feature_readiness",
		mcp.WithDescription("Check whether a feature is ready to start. Returns ready=true if all blocking features are completed, plus a list of incomplete blockers. Call this before assigning a subagent to a feature."),
		mcp.WithString("feature_id", mcp.Required()),
	), func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		id, err := getUUID(req, "feature_id")
		if err != nil {
			return nil, fmt.Errorf("tool/get_feature_readiness: %w", err)
		}
		report, err := svcs.Dependency.GetFeatureReadiness(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("tool/get_feature_readiness: %w", err)
		}
		return resultJSON(report)
	})

	// get_scope_conflicts
	s.AddTool(
		mcp.NewTool("get_scope_conflicts",
			mcp.WithDescription(`Find features that share a scope tag but have no dependency edge between them.

These pairs represent implicit coupling — they touch the same code area (module, table, service) but their ordering is not modelled in the dependency graph. Parallel work on them risks merge conflicts.

Returns a ScopeClusterReport with:
  conflicts          — list of same-scope pairs with no edge (each includes suggestion)
  scopes_analysed    — number of distinct non-empty scopes examined
  features_with_scope — count of features that have a scope set

Use this after scoping a project to identify hidden coupling before assigning work to parallel agents.`),
			mcp.WithString("project_id", mcp.Required(), mcp.Description("Project UUID")),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			projectID, err := getUUID(req, "project_id")
			if err != nil {
				return nil, fmt.Errorf("tool/get_scope_conflicts: %w", err)
			}
			report, err := svcs.Dependency.GetScopeConflicts(ctx, projectID)
			if err != nil {
				return nil, fmt.Errorf("tool/get_scope_conflicts: %w", err)
			}
			return resultJSON(report)
		},
	)

	// check_proposed_dependencies
	s.AddTool(
		mcp.NewTool("check_proposed_dependencies",
			mcp.WithDescription(`Simulate adding one or more dependency edges to the project graph without persisting them.

Returns:
  safe              — true if no issues detected
  would_cycle       — true if the edges create a cycle (the graph becomes unsortable)
  cycle_nodes       — feature IDs that form the cycle (when would_cycle is true)
  depth_increase    — extra critical-path levels the edges add
  new_critical_nodes — features whose in-degree grows (new bottlenecks)
  warnings          — human-readable explanation of each issue

Use this before calling add_feature_dependency to verify the edge is safe.`),
			mcp.WithString("project_id", mcp.Required(), mcp.Description("Project UUID")),
			mcp.WithString("edges_json", mcp.Required(), mcp.Description(`JSON array of proposed edges: [{"from":"<uuid>","to":"<uuid>","kind":"blocks|relates_to"}]`)),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			projectID, err := getUUID(req, "project_id")
			if err != nil {
				return nil, fmt.Errorf("tool/check_proposed_dependencies: %w", err)
			}
			var edges []domain.ProposedEdge
			if err := json.Unmarshal([]byte(getString(req, "edges_json")), &edges); err != nil {
				return nil, fmt.Errorf("tool/check_proposed_dependencies: invalid edges_json: %w", err)
			}
			if len(edges) == 0 {
				return nil, fmt.Errorf("tool/check_proposed_dependencies: edges must not be empty")
			}
			result, err := svcs.Dependency.CheckProposedEdges(ctx, projectID, edges)
			if err != nil {
				return nil, fmt.Errorf("tool/check_proposed_dependencies: %w", err)
			}
			return resultJSON(result)
		},
	)
}
