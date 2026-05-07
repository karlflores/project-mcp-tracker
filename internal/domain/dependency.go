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
	EpicID *uuid.UUID `json:"epic_id,omitempty"`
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
