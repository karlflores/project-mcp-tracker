package service

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/karlf/project-mcp-tracker/internal/domain"
)

func makeGraph(nodes []uuid.UUID, edges [][2]uuid.UUID) *directedGraph {
	g := &directedGraph{
		nodes:  make(map[uuid.UUID]bool),
		adjOut: make(map[uuid.UUID][]uuid.UUID),
		adjIn:  make(map[uuid.UUID][]uuid.UUID),
	}
	for _, n := range nodes {
		g.nodes[n] = true
	}
	for _, e := range edges {
		from, to := e[0], e[1]
		g.adjOut[from] = append(g.adjOut[from], to)
		g.adjIn[to] = append(g.adjIn[to], from)
	}
	return g
}

var (
	idA = uuid.MustParse("aaaaaaaa-0000-0000-0000-000000000000")
	idB = uuid.MustParse("bbbbbbbb-0000-0000-0000-000000000000")
	idC = uuid.MustParse("cccccccc-0000-0000-0000-000000000000")
	idD = uuid.MustParse("dddddddd-0000-0000-0000-000000000000")
)

func TestTopologicalSort_Linear(t *testing.T) {
	// A → B → C
	g := makeGraph([]uuid.UUID{idA, idB, idC}, [][2]uuid.UUID{{idA, idB}, {idB, idC}})
	groups, hasCycle := g.topologicalSort()
	require.False(t, hasCycle)
	require.Len(t, groups, 3)
	assert.Equal(t, []uuid.UUID{idA}, groups[0])
	assert.Equal(t, []uuid.UUID{idB}, groups[1])
	assert.Equal(t, []uuid.UUID{idC}, groups[2])
}

func TestTopologicalSort_DiamondParallel(t *testing.T) {
	// A → B, A → C, B → D, C → D
	g := makeGraph(
		[]uuid.UUID{idA, idB, idC, idD},
		[][2]uuid.UUID{{idA, idB}, {idA, idC}, {idB, idD}, {idC, idD}},
	)
	groups, hasCycle := g.topologicalSort()
	require.False(t, hasCycle)
	require.Len(t, groups, 3)
	assert.Equal(t, []uuid.UUID{idA}, groups[0])
	// B and C are parallel — both in level 1 (sorted by UUID string)
	assert.Len(t, groups[1], 2)
	assert.Contains(t, groups[1], idB)
	assert.Contains(t, groups[1], idC)
	assert.Equal(t, []uuid.UUID{idD}, groups[2])
}

func TestTopologicalSort_NoEdges(t *testing.T) {
	g := makeGraph([]uuid.UUID{idA, idB, idC}, nil)
	groups, hasCycle := g.topologicalSort()
	require.False(t, hasCycle)
	// All nodes are independent — one group with all three
	require.Len(t, groups, 1)
	assert.Len(t, groups[0], 3)
}

func TestTopologicalSort_Cycle(t *testing.T) {
	// A → B → C → A
	g := makeGraph(
		[]uuid.UUID{idA, idB, idC},
		[][2]uuid.UUID{{idA, idB}, {idB, idC}, {idC, idA}},
	)
	_, hasCycle := g.topologicalSort()
	assert.True(t, hasCycle)
}

func TestDetectCycleNodes(t *testing.T) {
	// A → B → C → B (cycle: B → C → B)
	g := makeGraph(
		[]uuid.UUID{idA, idB, idC},
		[][2]uuid.UUID{{idA, idB}, {idB, idC}, {idC, idB}},
	)
	cycle := g.detectCycleNodes()
	require.NotEmpty(t, cycle)
	assert.Contains(t, cycle, idB)
	assert.Contains(t, cycle, idC)
}

func TestIndependentSets_Linear(t *testing.T) {
	// A → B → C: adjacent nodes cannot share a set, but A and C have no direct edge.
	// The greedy colouring needs at most 2 sets (bipartite path graph).
	g := makeGraph([]uuid.UUID{idA, idB, idC}, [][2]uuid.UUID{{idA, idB}, {idB, idC}})
	sets := g.independentSets()
	// At most 2 colours are needed for a path graph (chromatic number = 2).
	assert.LessOrEqual(t, len(sets), 2)
	total := 0
	for _, s := range sets {
		total += len(s)
	}
	assert.Equal(t, 3, total)
}

func TestIndependentSets_NoEdges(t *testing.T) {
	// A, B, C with no edges — all in one set
	g := makeGraph([]uuid.UUID{idA, idB, idC}, nil)
	sets := g.independentSets()
	require.Len(t, sets, 1)
	assert.Len(t, sets[0], 3)
}

func TestIndependentSets_Diamond(t *testing.T) {
	// A→B, A→C, B→D, C→D
	// A and D are not adjacent to each other — they CAN be in the same set
	g := makeGraph(
		[]uuid.UUID{idA, idB, idC, idD},
		[][2]uuid.UUID{{idA, idB}, {idA, idC}, {idB, idD}, {idC, idD}},
	)
	sets := g.independentSets()
	// Maximum independent set here is {A,D} — so we need at most 3 colours (not 4)
	assert.LessOrEqual(t, len(sets), 3)
	total := 0
	for _, s := range sets {
		total += len(s)
	}
	assert.Equal(t, 4, total)
}

func TestBuildGraph(t *testing.T) {
	fg := &domain.FeatureGraph{
		Nodes: []domain.FeatureNode{
			{ID: idA, Name: "A"},
			{ID: idB, Name: "B"},
		},
		Edges: []domain.GraphEdge{
			{From: idA, To: idB, Kind: domain.DependencyKindBlocks},
		},
	}
	g := buildGraph(fg)
	assert.True(t, g.nodes[idA])
	assert.True(t, g.nodes[idB])
	assert.Equal(t, []uuid.UUID{idB}, g.adjOut[idA])
	assert.Equal(t, []uuid.UUID{idA}, g.adjIn[idB])
}

func TestConnectedComponents_SingleComponent(t *testing.T) {
	// A → B → C: all connected
	g := makeGraph([]uuid.UUID{idA, idB, idC}, [][2]uuid.UUID{{idA, idB}, {idB, idC}})
	components := g.connectedComponents()
	require.Len(t, components, 1)
	assert.Len(t, components[0], 3)
	assert.Contains(t, components[0], idA)
	assert.Contains(t, components[0], idB)
	assert.Contains(t, components[0], idC)
}

func TestConnectedComponents_TwoComponents(t *testing.T) {
	// A → B  (connected), C isolated
	g := makeGraph([]uuid.UUID{idA, idB, idC}, [][2]uuid.UUID{{idA, idB}})
	components := g.connectedComponents()
	require.Len(t, components, 2)
	total := 0
	for _, c := range components {
		total += len(c)
	}
	assert.Equal(t, 3, total)
}

func TestConnectedComponents_AllIsolated(t *testing.T) {
	// No edges — every node is its own component.
	g := makeGraph([]uuid.UUID{idA, idB, idC, idD}, nil)
	components := g.connectedComponents()
	assert.Len(t, components, 4)
}

func TestConnectedComponents_UndirectedTreatment(t *testing.T) {
	// A ← B (B blocks A): A and B are still in the same component.
	g := makeGraph([]uuid.UUID{idA, idB}, [][2]uuid.UUID{{idB, idA}})
	components := g.connectedComponents()
	require.Len(t, components, 1)
	assert.Contains(t, components[0], idA)
	assert.Contains(t, components[0], idB)
}

// ── GetScopeConflicts (graph-layer unit tests) ────────────────────────────────

func makeScopeGraph(nodes []domain.FeatureNode, edges [][2]uuid.UUID) *domain.FeatureGraph {
	fg := &domain.FeatureGraph{Nodes: nodes}
	for _, e := range edges {
		fg.Edges = append(fg.Edges, domain.GraphEdge{From: e[0], To: e[1], Kind: domain.DependencyKindBlocks})
	}
	return fg
}

func simulateScopeConflicts(graph *domain.FeatureGraph) *domain.ScopeClusterReport {
	edgeSet := make(map[[2]uuid.UUID]bool, len(graph.Edges)*2)
	for _, e := range graph.Edges {
		edgeSet[[2]uuid.UUID{e.From, e.To}] = true
		edgeSet[[2]uuid.UUID{e.To, e.From}] = true
	}
	byScope := make(map[string][]domain.FeatureNode)
	nameByID := make(map[uuid.UUID]string)
	for _, n := range graph.Nodes {
		nameByID[n.ID] = n.Name
		if n.Scope != "" {
			byScope[n.Scope] = append(byScope[n.Scope], n)
		}
	}
	report := &domain.ScopeClusterReport{
		ScopesAnalysed: len(byScope),
		Conflicts:      []domain.ScopeConflict{},
	}
	for scope, nodes := range byScope {
		report.FeaturesWithScope += len(nodes)
		for i := 0; i < len(nodes); i++ {
			for j := i + 1; j < len(nodes); j++ {
				a, b := nodes[i].ID, nodes[j].ID
				if !edgeSet[[2]uuid.UUID{a, b}] {
					report.Conflicts = append(report.Conflicts, domain.ScopeConflict{
						Scope: scope, FeatureA: a, FeatureB: b,
					})
				}
			}
		}
	}
	return report
}

func TestScopeConflicts_NoScope(t *testing.T) {
	// No features have a scope set — nothing to report.
	fg := makeScopeGraph([]domain.FeatureNode{
		{ID: idA, Name: "A"},
		{ID: idB, Name: "B"},
	}, nil)
	r := simulateScopeConflicts(fg)
	assert.Empty(t, r.Conflicts)
	assert.Equal(t, 0, r.ScopesAnalysed)
}

func TestScopeConflicts_SameScopeNoEdge(t *testing.T) {
	// A and B share scope "auth" with no edge — conflict expected.
	fg := makeScopeGraph([]domain.FeatureNode{
		{ID: idA, Name: "Login", Scope: "auth"},
		{ID: idB, Name: "Signup", Scope: "auth"},
	}, nil)
	r := simulateScopeConflicts(fg)
	require.Len(t, r.Conflicts, 1)
	assert.Equal(t, "auth", r.Conflicts[0].Scope)
	assert.Equal(t, 2, r.FeaturesWithScope)
}

func TestScopeConflicts_SameScopeWithEdge(t *testing.T) {
	// A and B share scope "auth" and A → B exists — no conflict.
	fg := makeScopeGraph([]domain.FeatureNode{
		{ID: idA, Name: "Login", Scope: "auth"},
		{ID: idB, Name: "Signup", Scope: "auth"},
	}, [][2]uuid.UUID{{idA, idB}})
	r := simulateScopeConflicts(fg)
	assert.Empty(t, r.Conflicts)
}

func TestScopeConflicts_DifferentScopes(t *testing.T) {
	// A (auth) and B (payments) — no conflict even without edge.
	fg := makeScopeGraph([]domain.FeatureNode{
		{ID: idA, Name: "Login", Scope: "auth"},
		{ID: idB, Name: "Billing", Scope: "payments"},
	}, nil)
	r := simulateScopeConflicts(fg)
	assert.Empty(t, r.Conflicts)
	assert.Equal(t, 2, r.ScopesAnalysed)
}

func TestScopeConflicts_ThreeInSameScope_TwoMissingEdges(t *testing.T) {
	// A, B, C all in "db" — A→B exists, A→C and B→C missing.
	fg := makeScopeGraph([]domain.FeatureNode{
		{ID: idA, Name: "Schema", Scope: "db"},
		{ID: idB, Name: "Migrations", Scope: "db"},
		{ID: idC, Name: "Seed", Scope: "db"},
	}, [][2]uuid.UUID{{idA, idB}})
	r := simulateScopeConflicts(fg)
	// Pairs: (A,B) has edge — ok. (A,C) no edge — conflict. (B,C) no edge — conflict.
	assert.Len(t, r.Conflicts, 2)
}

// ── CheckProposedEdges (graph-layer unit tests) ───────────────────────────────
// These tests drive the graph logic directly rather than through the service
// (which requires repo mocks). We build a FeatureGraph and call the same
// clone-and-simulate logic that CheckProposedEdges uses internally.

func simulateProposed(base *domain.FeatureGraph, proposed []domain.ProposedEdge) (result *domain.ConflictCheckResult) {
	current := buildGraph(base)
	beforeGroups, _ := current.topologicalSort()

	after := &directedGraph{
		nodes:  make(map[uuid.UUID]bool),
		adjOut: make(map[uuid.UUID][]uuid.UUID),
		adjIn:  make(map[uuid.UUID][]uuid.UUID),
	}
	for id := range current.nodes {
		after.nodes[id] = true
	}
	for id, list := range current.adjOut {
		cp := make([]uuid.UUID, len(list))
		copy(cp, list)
		after.adjOut[id] = cp
	}
	for id, list := range current.adjIn {
		cp := make([]uuid.UUID, len(list))
		copy(cp, list)
		after.adjIn[id] = cp
	}
	for _, e := range proposed {
		after.nodes[e.From] = true
		after.nodes[e.To] = true
		after.adjOut[e.From] = append(after.adjOut[e.From], e.To)
		after.adjIn[e.To] = append(after.adjIn[e.To], e.From)
	}

	afterGroups, hasCycle := after.topologicalSort()
	result = &domain.ConflictCheckResult{WouldCycle: hasCycle, Warnings: []string{}}
	if hasCycle {
		result.CycleNodes = after.detectCycleNodes()
	}
	depthIncrease := len(afterGroups) - len(beforeGroups)
	if depthIncrease < 0 {
		depthIncrease = 0
	}
	result.CurrentDepthIncrease = depthIncrease
	const criticalThreshold = 3
	seen := make(map[uuid.UUID]bool)
	for _, e := range proposed {
		if seen[e.To] {
			continue
		}
		seen[e.To] = true
		beforeDeg := len(current.adjIn[e.To])
		afterDeg := len(after.adjIn[e.To])
		if beforeDeg < criticalThreshold && afterDeg >= criticalThreshold {
			result.NewCriticalNodes = append(result.NewCriticalNodes, domain.NewCriticalNode{
				FeatureID:       e.To,
				CurrentInDegree: beforeDeg,
				NewInDegree:     afterDeg,
			})
		}
	}
	result.Safe = !hasCycle && len(result.NewCriticalNodes) == 0
	return result
}

func makeFeatureGraph(nodes []uuid.UUID, edges [][2]uuid.UUID) *domain.FeatureGraph {
	fg := &domain.FeatureGraph{}
	for _, n := range nodes {
		fg.Nodes = append(fg.Nodes, domain.FeatureNode{ID: n})
	}
	for _, e := range edges {
		fg.Edges = append(fg.Edges, domain.GraphEdge{From: e[0], To: e[1], Kind: domain.DependencyKindBlocks})
	}
	return fg
}

func TestCheckProposed_SafeNewEdge(t *testing.T) {
	// A → B exists; proposing A → C (new independent edge) — safe.
	fg := makeFeatureGraph([]uuid.UUID{idA, idB, idC}, [][2]uuid.UUID{{idA, idB}})
	proposed := []domain.ProposedEdge{{From: idA, To: idC, Kind: domain.DependencyKindBlocks}}
	r := simulateProposed(fg, proposed)
	assert.True(t, r.Safe)
	assert.False(t, r.WouldCycle)
	assert.Empty(t, r.CycleNodes)
}

func TestCheckProposed_WouldCycle(t *testing.T) {
	// A → B → C; proposing C → A creates a cycle.
	fg := makeFeatureGraph([]uuid.UUID{idA, idB, idC}, [][2]uuid.UUID{{idA, idB}, {idB, idC}})
	proposed := []domain.ProposedEdge{{From: idC, To: idA, Kind: domain.DependencyKindBlocks}}
	r := simulateProposed(fg, proposed)
	assert.True(t, r.WouldCycle)
	assert.False(t, r.Safe)
	assert.NotEmpty(t, r.CycleNodes)
}

func TestCheckProposed_DepthIncrease(t *testing.T) {
	// A → B (depth 2); proposing B → C adds one level.
	fg := makeFeatureGraph([]uuid.UUID{idA, idB, idC}, [][2]uuid.UUID{{idA, idB}})
	proposed := []domain.ProposedEdge{{From: idB, To: idC, Kind: domain.DependencyKindBlocks}}
	r := simulateProposed(fg, proposed)
	assert.False(t, r.WouldCycle)
	assert.Equal(t, 1, r.CurrentDepthIncrease)
}

func TestCheckProposed_NoDepthIncrease_ParallelEdge(t *testing.T) {
	// A → C and A → B → C; adding A → C again (or parallel route) doesn't extend depth.
	fg := makeFeatureGraph([]uuid.UUID{idA, idB, idC}, [][2]uuid.UUID{{idA, idB}, {idB, idC}})
	// Proposing A → C — C is already reachable at depth 2; this edge makes A → C also
	// direct but doesn't add a new level.
	proposed := []domain.ProposedEdge{{From: idA, To: idC, Kind: domain.DependencyKindBlocks}}
	r := simulateProposed(fg, proposed)
	assert.False(t, r.WouldCycle)
	assert.Equal(t, 0, r.CurrentDepthIncrease)
}

func TestCheckProposed_NewCriticalNode_CrossesThreshold(t *testing.T) {
	// B already has 2 blockers (A, C); proposing D → B crosses threshold 3.
	idE := uuid.MustParse("eeeeeeee-0000-0000-0000-000000000000")
	fg := makeFeatureGraph(
		[]uuid.UUID{idA, idB, idC, idD, idE},
		[][2]uuid.UUID{{idA, idB}, {idC, idB}},
	)
	proposed := []domain.ProposedEdge{{From: idD, To: idB, Kind: domain.DependencyKindBlocks}}
	r := simulateProposed(fg, proposed)
	require.Len(t, r.NewCriticalNodes, 1)
	assert.Equal(t, idB, r.NewCriticalNodes[0].FeatureID)
	assert.Equal(t, 2, r.NewCriticalNodes[0].CurrentInDegree)
	assert.Equal(t, 3, r.NewCriticalNodes[0].NewInDegree)
	assert.False(t, r.Safe)
}

func TestCheckProposed_BelowCriticalThreshold_IsSafe(t *testing.T) {
	// Adding one edge to a node with in-degree 0 does not cross threshold — safe.
	fg := makeFeatureGraph([]uuid.UUID{idA, idB}, nil)
	proposed := []domain.ProposedEdge{{From: idA, To: idB, Kind: domain.DependencyKindBlocks}}
	r := simulateProposed(fg, proposed)
	assert.True(t, r.Safe)
	assert.Empty(t, r.NewCriticalNodes)
}

func TestCheckProposed_EmptyGraph_NewEdge(t *testing.T) {
	// Empty project graph; propose a single edge — safe, no cycle.
	fg := makeFeatureGraph(nil, nil)
	proposed := []domain.ProposedEdge{{From: idA, To: idB, Kind: domain.DependencyKindBlocks}}
	r := simulateProposed(fg, proposed)
	assert.False(t, r.WouldCycle)
	assert.True(t, r.Safe)
}
