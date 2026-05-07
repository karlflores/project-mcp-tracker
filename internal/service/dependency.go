package service

import (
	"context"
	"fmt"
	"sort"

	"github.com/google/uuid"

	"github.com/karlf/project-mcp-tracker/internal/domain"
	"github.com/karlf/project-mcp-tracker/internal/repository"
)

type DependencyService struct {
	featureDeps repository.FeatureDependencyRepository
	taskDeps    repository.TaskDependencyRepository
	featureRepo repository.FeatureRepository
}

func NewDependencyService(
	featureDeps repository.FeatureDependencyRepository,
	taskDeps repository.TaskDependencyRepository,
	featureRepo repository.FeatureRepository,
) *DependencyService {
	return &DependencyService{
		featureDeps: featureDeps,
		taskDeps:    taskDeps,
		featureRepo: featureRepo,
	}
}

// ── Feature dependency CRUD ──────────────────────────────────────────────────

func (s *DependencyService) AddFeatureDependency(ctx context.Context, fromID, toID uuid.UUID, kind domain.DependencyKind) error {
	if fromID == toID {
		return fmt.Errorf("service/dependency: AddFeatureDependency: self-dependency not allowed")
	}
	if err := s.featureDeps.Add(ctx, fromID, toID, kind); err != nil {
		return fmt.Errorf("service/dependency: AddFeatureDependency: %w", err)
	}
	return nil
}

func (s *DependencyService) RemoveFeatureDependency(ctx context.Context, fromID, toID uuid.UUID) error {
	if err := s.featureDeps.Remove(ctx, fromID, toID); err != nil {
		return fmt.Errorf("service/dependency: RemoveFeatureDependency: %w", err)
	}
	return nil
}

func (s *DependencyService) ListFeatureDependencies(ctx context.Context, featureID uuid.UUID) ([]*domain.FeatureDependency, error) {
	deps, err := s.featureDeps.ListByFeature(ctx, featureID)
	if err != nil {
		return nil, fmt.Errorf("service/dependency: ListFeatureDependencies: %w", err)
	}
	return deps, nil
}

// ── Task dependency CRUD ─────────────────────────────────────────────────────

func (s *DependencyService) AddTaskDependency(ctx context.Context, fromID, toID uuid.UUID, kind domain.DependencyKind) error {
	if fromID == toID {
		return fmt.Errorf("service/dependency: AddTaskDependency: self-dependency not allowed")
	}
	if err := s.taskDeps.Add(ctx, fromID, toID, kind); err != nil {
		return fmt.Errorf("service/dependency: AddTaskDependency: %w", err)
	}
	return nil
}

func (s *DependencyService) RemoveTaskDependency(ctx context.Context, fromID, toID uuid.UUID) error {
	if err := s.taskDeps.Remove(ctx, fromID, toID); err != nil {
		return fmt.Errorf("service/dependency: RemoveTaskDependency: %w", err)
	}
	return nil
}

func (s *DependencyService) ListTaskDependencies(ctx context.Context, taskID uuid.UUID) ([]*domain.TaskDependency, error) {
	deps, err := s.taskDeps.ListByTask(ctx, taskID)
	if err != nil {
		return nil, fmt.Errorf("service/dependency: ListTaskDependencies: %w", err)
	}
	return deps, nil
}

// ── Readiness check ─────────────────────────────────────────────────────────

func (s *DependencyService) GetFeatureReadiness(ctx context.Context, featureID uuid.UUID) (*domain.FeatureReadiness, error) {
	deps, err := s.featureDeps.ListByFeature(ctx, featureID)
	if err != nil {
		return nil, fmt.Errorf("service/dependency: GetFeatureReadiness: %w", err)
	}

	result := &domain.FeatureReadiness{
		FeatureID: featureID,
		BlockedBy: []domain.BlockingFeature{},
	}

	for _, d := range deps {
		// Only consider edges where this feature is the target (things that must complete first).
		if d.ToFeatureID != featureID || d.Kind != domain.DependencyKindBlocks {
			continue
		}
		blocker, err := s.featureRepo.GetByID(ctx, d.FromFeatureID)
		if err != nil {
			return nil, fmt.Errorf("service/dependency: GetFeatureReadiness: lookup blocker: %w", err)
		}
		isComplete := string(blocker.Status) == "completed"
		result.BlockedBy = append(result.BlockedBy, domain.BlockingFeature{
			FeatureID:  blocker.ID,
			Name:       blocker.Name,
			Status:     string(blocker.Status),
			IsComplete: isComplete,
		})
		result.TotalBlockers++
		if isComplete {
			result.CompletedBlockers++
		}
	}

	result.Ready = result.TotalBlockers == 0 || result.TotalBlockers == result.CompletedBlockers
	return result, nil
}

// ── Graph queries ────────────────────────────────────────────────────────────

func (s *DependencyService) GetProjectGraph(ctx context.Context, projectID uuid.UUID) (*domain.FeatureGraph, error) {
	features, err := s.featureRepo.ListByProject(ctx, projectID, nil, nil, nil)
	if err != nil {
		return nil, fmt.Errorf("service/dependency: GetProjectGraph: list features: %w", err)
	}
	edges, err := s.featureDeps.ListByProject(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("service/dependency: GetProjectGraph: list edges: %w", err)
	}

	nodes := make([]domain.FeatureNode, len(features))
	for i, f := range features {
		nodes[i] = domain.FeatureNode{
			ID:     f.ID,
			Name:   f.Name,
			Status: string(f.Status),
			EpicID: f.EpicID,
		}
	}
	graphEdges := make([]domain.GraphEdge, len(edges))
	for i, e := range edges {
		graphEdges[i] = domain.GraphEdge{From: e.FromFeatureID, To: e.ToFeatureID, Kind: e.Kind}
	}
	return &domain.FeatureGraph{Nodes: nodes, Edges: graphEdges}, nil
}

func (s *DependencyService) GetTopologicalOrder(ctx context.Context, projectID uuid.UUID) (*domain.TopologicalOrder, error) {
	graph, err := s.GetProjectGraph(ctx, projectID)
	if err != nil {
		return nil, err
	}
	g := buildGraph(graph)
	rawGroups, hasCycle := g.topologicalSort()

	result := &domain.TopologicalOrder{HasCycle: hasCycle}
	for i, group := range rawGroups {
		result.Groups = append(result.Groups, domain.TopologicalGroup{
			Position: i,
			Features: group,
		})
	}
	if hasCycle {
		result.Cycle = g.detectCycleNodes()
	}
	return result, nil
}

func (s *DependencyService) GetIndependentSets(ctx context.Context, projectID uuid.UUID) ([]domain.IndependentSet, error) {
	graph, err := s.GetProjectGraph(ctx, projectID)
	if err != nil {
		return nil, err
	}
	g := buildGraph(graph)
	rawSets := g.independentSets()

	sets := make([]domain.IndependentSet, len(rawSets))
	for i, s := range rawSets {
		sets[i] = domain.IndependentSet{SetIndex: i, Features: s}
	}
	return sets, nil
}

func (s *DependencyService) GetComplexityReport(ctx context.Context, featureID uuid.UUID) (*domain.ComplexityReport, error) {
	deps, err := s.featureDeps.ListByFeature(ctx, featureID)
	if err != nil {
		return nil, fmt.Errorf("service/dependency: GetComplexityReport: %w", err)
	}

	var dependsOn, dependents []uuid.UUID
	for _, d := range deps {
		if d.FromFeatureID == featureID {
			dependsOn = append(dependsOn, d.ToFeatureID)
		} else {
			dependents = append(dependents, d.FromFeatureID)
		}
	}

	const criticalThreshold = 3
	const complexThreshold = 3

	report := &domain.ComplexityReport{
		FeatureID:  featureID,
		InDegree:   len(dependents),
		OutDegree:  len(dependsOn),
		Dependents: dependents,
		DependsOn:  dependsOn,
		IsCritical: len(dependents) >= criticalThreshold,
		IsComplex:  len(dependsOn) >= complexThreshold,
	}

	if report.IsCritical {
		report.Suggestions = append(report.Suggestions,
			fmt.Sprintf("This feature blocks %d others — consider implementing it early or splitting it.", len(dependents)))
	}
	if report.IsComplex {
		report.Suggestions = append(report.Suggestions,
			fmt.Sprintf("This feature depends on %d prerequisites — consider whether it can be decomposed into smaller independent pieces.", len(dependsOn)))
	}
	if len(report.Suggestions) == 0 {
		report.Suggestions = []string{}
	}
	return report, nil
}

// ── Internal graph representation ────────────────────────────────────────────

type directedGraph struct {
	nodes  map[uuid.UUID]bool
	adjOut map[uuid.UUID][]uuid.UUID // from → []to  (things I block)
	adjIn  map[uuid.UUID][]uuid.UUID // to   → []from (things that block me)
}

func buildGraph(fg *domain.FeatureGraph) *directedGraph {
	g := &directedGraph{
		nodes:  make(map[uuid.UUID]bool),
		adjOut: make(map[uuid.UUID][]uuid.UUID),
		adjIn:  make(map[uuid.UUID][]uuid.UUID),
	}
	for _, n := range fg.Nodes {
		g.nodes[n.ID] = true
	}
	for _, e := range fg.Edges {
		g.adjOut[e.From] = append(g.adjOut[e.From], e.To)
		g.adjIn[e.To] = append(g.adjIn[e.To], e.From)
	}
	return g
}

// topologicalSort implements Kahn's BFS algorithm.
// Returns level-ordered groups (all nodes in a group can run in parallel)
// and whether a cycle was detected.
func (g *directedGraph) topologicalSort() (groups [][]uuid.UUID, hasCycle bool) {
	inDegree := make(map[uuid.UUID]int, len(g.nodes))
	for id := range g.nodes {
		inDegree[id] = len(g.adjIn[id])
	}

	queue := make([]uuid.UUID, 0)
	for id, deg := range inDegree {
		if deg == 0 {
			queue = append(queue, id)
		}
	}
	sort.Slice(queue, func(i, j int) bool { return queue[i].String() < queue[j].String() })

	processed := 0
	for len(queue) > 0 {
		level := append([]uuid.UUID{}, queue...)
		groups = append(groups, level)
		next := make([]uuid.UUID, 0)
		for _, node := range queue {
			processed++
			for _, neighbor := range g.adjOut[node] {
				inDegree[neighbor]--
				if inDegree[neighbor] == 0 {
					next = append(next, neighbor)
				}
			}
		}
		sort.Slice(next, func(i, j int) bool { return next[i].String() < next[j].String() })
		queue = next
	}

	hasCycle = processed < len(g.nodes)
	return
}

// detectCycleNodes returns a representative cycle using DFS with colouring.
func (g *directedGraph) detectCycleNodes() []uuid.UUID {
	const (
		white = 0
		gray  = 1
		black = 2
	)
	color := make(map[uuid.UUID]int, len(g.nodes))
	var cycle []uuid.UUID

	var dfs func(id uuid.UUID, path []uuid.UUID) bool
	dfs = func(id uuid.UUID, path []uuid.UUID) bool {
		color[id] = gray
		path = append(path, id)
		for _, neighbor := range g.adjOut[id] {
			if color[neighbor] == gray {
				// found cycle — extract it
				for i, p := range path {
					if p == neighbor {
						cycle = append(path[i:], neighbor)
						return true
					}
				}
			}
			if color[neighbor] == white {
				if dfs(neighbor, path) {
					return true
				}
			}
		}
		color[id] = black
		return false
	}

	for id := range g.nodes {
		if color[id] == white {
			if dfs(id, nil) {
				return cycle
			}
		}
	}
	return nil
}

// independentSets partitions nodes into groups using greedy graph colouring
// treating edges as undirected (any dependency = conflict).
// Each resulting set contains nodes with no edges between any two members.
func (g *directedGraph) independentSets() [][]uuid.UUID {
	// Stable ordering — process in topological order when possible for better partitioning.
	rawGroups, _ := g.topologicalSort()
	ordered := make([]uuid.UUID, 0, len(g.nodes))
	seen := make(map[uuid.UUID]bool)
	for _, grp := range rawGroups {
		for _, id := range grp {
			ordered = append(ordered, id)
			seen[id] = true
		}
	}
	// Any nodes not reached (cycle nodes) go last.
	for id := range g.nodes {
		if !seen[id] {
			ordered = append(ordered, id)
		}
	}

	color := make(map[uuid.UUID]int, len(g.nodes))
	maxColor := -1

	// Build undirected adjacency for conflict checks.
	conflict := func(a, b uuid.UUID) bool {
		for _, n := range g.adjOut[a] {
			if n == b {
				return true
			}
		}
		for _, n := range g.adjIn[a] {
			if n == b {
				return true
			}
		}
		return false
	}

	for _, id := range ordered {
		neighborColors := make(map[int]bool)
		for _, n := range g.adjOut[id] {
			if c, ok := color[n]; ok {
				neighborColors[c] = true
			}
		}
		for _, n := range g.adjIn[id] {
			if c, ok := color[n]; ok {
				neighborColors[c] = true
			}
		}
		// Also check non-adjacent nodes already in each color class to ensure
		// the set is truly independent (no transitive conflicts needed here —
		// we only care about direct edges for the partition).
		_ = conflict // used via adjacency lists above

		c := 0
		for neighborColors[c] {
			c++
		}
		color[id] = c
		if c > maxColor {
			maxColor = c
		}
	}

	sets := make([][]uuid.UUID, maxColor+1)
	for id, c := range color {
		sets[c] = append(sets[c], id)
	}
	for i := range sets {
		sort.Slice(sets[i], func(a, b int) bool { return sets[i][a].String() < sets[i][b].String() })
	}
	return sets
}

// connectedComponents finds weakly connected components using BFS treating all
// edges as undirected. Each component is a cluster of mutually reachable features.
func (g *directedGraph) connectedComponents() [][]uuid.UUID {
	visited := make(map[uuid.UUID]bool, len(g.nodes))
	var components [][]uuid.UUID

	// Stable iteration order.
	ids := make([]uuid.UUID, 0, len(g.nodes))
	for id := range g.nodes {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i].String() < ids[j].String() })

	for _, start := range ids {
		if visited[start] {
			continue
		}
		queue := []uuid.UUID{start}
		visited[start] = true
		var component []uuid.UUID
		for len(queue) > 0 {
			node := queue[0]
			queue = queue[1:]
			component = append(component, node)
			for _, neighbor := range g.adjOut[node] {
				if !visited[neighbor] {
					visited[neighbor] = true
					queue = append(queue, neighbor)
				}
			}
			for _, neighbor := range g.adjIn[node] {
				if !visited[neighbor] {
					visited[neighbor] = true
					queue = append(queue, neighbor)
				}
			}
		}
		sort.Slice(component, func(i, j int) bool { return component[i].String() < component[j].String() })
		components = append(components, component)
	}
	return components
}

// GetConnectedComponents returns weakly connected clusters of features for a
// project. Each cluster includes which epics its members belong to, enabling
// detection of dependency groups that straddle epic boundaries.
func (s *DependencyService) GetConnectedComponents(ctx context.Context, projectID uuid.UUID) ([]domain.ConnectedComponent, error) {
	graph, err := s.GetProjectGraph(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("service/dependency: GetConnectedComponents: %w", err)
	}

	epicByFeature := make(map[uuid.UUID]*uuid.UUID, len(graph.Nodes))
	for _, n := range graph.Nodes {
		epicByFeature[n.ID] = n.EpicID
	}

	g := buildGraph(graph)
	rawComponents := g.connectedComponents()

	components := make([]domain.ConnectedComponent, len(rawComponents))
	for i, comp := range rawComponents {
		epicSet := make(map[uuid.UUID]bool)
		for _, fid := range comp {
			if eid := epicByFeature[fid]; eid != nil {
				epicSet[*eid] = true
			}
		}
		epicIDs := make([]uuid.UUID, 0, len(epicSet))
		for eid := range epicSet {
			epicIDs = append(epicIDs, eid)
		}
		sort.Slice(epicIDs, func(a, b int) bool { return epicIDs[a].String() < epicIDs[b].String() })

		spansEpics := len(epicIDs) > 1
		var suggestion string
		switch {
		case spansEpics:
			suggestion = fmt.Sprintf("%d connected features span %d epics — consider whether epic boundaries align with your dependency structure.", len(comp), len(epicIDs))
		case len(comp) > 1 && len(epicIDs) == 1:
			suggestion = fmt.Sprintf("%d connected features share one epic — good cohesion.", len(comp))
		}

		components[i] = domain.ConnectedComponent{
			ComponentIndex: i,
			Features:       comp,
			SpansEpics:     spansEpics,
			EpicIDs:        epicIDs,
			Suggestion:     suggestion,
		}
	}
	return components, nil
}
