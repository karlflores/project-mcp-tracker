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
