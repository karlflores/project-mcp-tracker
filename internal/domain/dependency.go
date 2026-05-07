package domain

import (
	"time"

	"github.com/google/uuid"
)

type DependencyKind string

const (
	DependencyKindBlocks    DependencyKind = "blocks"
	DependencyKindRelatesTo DependencyKind = "relates_to"
)

type FeatureDependency struct {
	FromFeatureID uuid.UUID      `json:"from_feature_id"`
	ToFeatureID   uuid.UUID      `json:"to_feature_id"`
	Kind          DependencyKind `json:"kind"`
	CreatedAt     time.Time      `json:"created_at"`
}

type TaskDependency struct {
	FromTaskID uuid.UUID      `json:"from_task_id"`
	ToTaskID   uuid.UUID      `json:"to_task_id"`
	Kind       DependencyKind `json:"kind"`
	CreatedAt  time.Time      `json:"created_at"`
}

// FeatureNode is a lightweight node in the feature dependency graph.
type FeatureNode struct {
	ID     uuid.UUID  `json:"id"`
	Name   string     `json:"name"`
	Status string     `json:"status"`
	Scope  string     `json:"scope,omitempty"`
	EpicID *uuid.UUID `json:"epic_id,omitempty"`
}

// ScopeConflict names two features that share a scope but have no dependency
// edge between them — they touch the same code area and may cause merge
// conflicts or ordering problems if worked on simultaneously.
type ScopeConflict struct {
	Scope      string    `json:"scope"`
	FeatureA   uuid.UUID `json:"feature_a"`
	FeatureB   uuid.UUID `json:"feature_b"`
	NameA      string    `json:"name_a"`
	NameB      string    `json:"name_b"`
	Suggestion string    `json:"suggestion"`
}

// ScopeClusterReport is the full result of a scope-conflict analysis.
type ScopeClusterReport struct {
	// Conflicts lists all same-scope pairs with no dependency edge.
	Conflicts []ScopeConflict `json:"conflicts"`
	// ScopesAnalysed is the number of non-empty scopes examined.
	ScopesAnalysed int `json:"scopes_analysed"`
	// FeaturesWithScope is the count of features that have a scope set.
	FeaturesWithScope int `json:"features_with_scope"`
}

// GraphEdge represents a directed dependency edge.
type GraphEdge struct {
	From uuid.UUID      `json:"from"`
	To   uuid.UUID      `json:"to"`
	Kind DependencyKind `json:"kind"`
}

// FeatureGraph is the full project dependency graph.
type FeatureGraph struct {
	Nodes []FeatureNode `json:"nodes"`
	Edges []GraphEdge   `json:"edges"`
}

// TopologicalGroup is one level in a topological ordering — all features in
// the same group can be started simultaneously after the previous group finishes.
type TopologicalGroup struct {
	Position int         `json:"position"`
	Features []uuid.UUID `json:"features"`
}

// TopologicalOrder is the result of a topological sort over the feature graph.
// If HasCycle is true the graph contains a cycle and the Groups slice will be
// incomplete; Cycle will contain the IDs involved.
type TopologicalOrder struct {
	Groups   []TopologicalGroup `json:"groups"`
	HasCycle bool               `json:"has_cycle"`
	Cycle    []uuid.UUID        `json:"cycle,omitempty"`
}

// IndependentSet is a group of features with no dependency edges between any
// two members — safe to assign to independent agents or parallel work tracks.
type IndependentSet struct {
	SetIndex int         `json:"set_index"`
	Features []uuid.UUID `json:"features"`
}

// ComplexityReport contains graph-derived signals about a single feature.
type ComplexityReport struct {
	FeatureID   uuid.UUID   `json:"feature_id"`
	InDegree    int         `json:"in_degree"`
	OutDegree   int         `json:"out_degree"`
	Dependents  []uuid.UUID `json:"dependents"`
	DependsOn   []uuid.UUID `json:"depends_on"`
	IsCritical  bool        `json:"is_critical"`
	IsComplex   bool        `json:"is_complex"`
	Suggestions []string    `json:"suggestions"`
}

// ConnectedComponent is a cluster of features reachable from each other via any
// dependency edge (treated as undirected). Useful for suggesting epic groupings:
// a component that spans multiple epics may indicate misaligned epic boundaries.
type ConnectedComponent struct {
	ComponentIndex int         `json:"component_index"`
	Features       []uuid.UUID `json:"features"`
	SpansEpics     bool        `json:"spans_epics"`
	EpicIDs        []uuid.UUID `json:"epic_ids,omitempty"`
	Suggestion     string      `json:"suggestion,omitempty"`
}

// BlockingFeature is a feature that must complete before another can start.
type BlockingFeature struct {
	FeatureID  uuid.UUID `json:"feature_id"`
	Name       string    `json:"name"`
	Status     string    `json:"status"`
	IsComplete bool      `json:"is_complete"`
}

// FeatureReadiness is the result of the "can I start this feature?" query.
type FeatureReadiness struct {
	FeatureID         uuid.UUID         `json:"feature_id"`
	Ready             bool              `json:"ready"`
	BlockedBy         []BlockingFeature `json:"blocked_by"`
	TotalBlockers     int               `json:"total_blockers"`
	CompletedBlockers int               `json:"completed_blockers"`
}

// ProposedEdge is a candidate dependency edge that has not yet been persisted.
type ProposedEdge struct {
	From uuid.UUID      `json:"from"`
	To   uuid.UUID      `json:"to"`
	Kind DependencyKind `json:"kind"`
}

// NewCriticalNode names a feature whose critical-path position would change if
// the proposed edges were added.
type NewCriticalNode struct {
	FeatureID       uuid.UUID `json:"feature_id"`
	CurrentInDegree int       `json:"current_in_degree"`
	NewInDegree     int       `json:"new_in_degree"`
}

// ConflictCheckResult is the answer to "what happens if I add these edges?".
type ConflictCheckResult struct {
	// WouldCycle is true when the proposed edges introduce a cycle.
	WouldCycle bool `json:"would_cycle"`
	// CycleNodes are the feature IDs that form the cycle (only set when WouldCycle).
	CycleNodes []uuid.UUID `json:"cycle_nodes,omitempty"`
	// CurrentDepthIncrease is the extra topo-sort levels introduced (0 = no change).
	CurrentDepthIncrease int `json:"depth_increase"`
	// NewCriticalNodes are features whose in-degree grows, making them
	// higher-priority bottlenecks.
	NewCriticalNodes []NewCriticalNode `json:"new_critical_nodes,omitempty"`
	// Safe is a convenience bool: true when no cycles and no new critical nodes.
	Safe bool `json:"safe"`
	// Warnings is a human-readable list of concerns (empty when Safe).
	Warnings []string `json:"warnings"`
}
