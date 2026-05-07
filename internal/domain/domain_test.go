package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/karlf/project-mcp-tracker/internal/domain"
)

func TestProjectStatus_Valid(t *testing.T) {
	tests := []struct {
		status domain.ProjectStatus
		want   bool
	}{
		{domain.ProjectStatusPlanning, true},
		{domain.ProjectStatusActive, true},
		{domain.ProjectStatusOnHold, true},
		{domain.ProjectStatusCompleted, true},
		{domain.ProjectStatusArchived, true},
		{"unknown", false},
		{"", false},
	}
	for _, tc := range tests {
		t.Run(string(tc.status), func(t *testing.T) {
			assert.Equal(t, tc.want, tc.status.Valid())
		})
	}
}

func TestDecisionStatus_Valid(t *testing.T) {
	tests := []struct {
		status domain.DecisionStatus
		want   bool
	}{
		{domain.DecisionStatusOpen, true},
		{domain.DecisionStatusDecided, true},
		{domain.DecisionStatusDeferred, true},
		{"unknown", false},
		{"", false},
	}
	for _, tc := range tests {
		t.Run(string(tc.status), func(t *testing.T) {
			assert.Equal(t, tc.want, tc.status.Valid())
		})
	}
}

func TestBacklogType_Valid(t *testing.T) {
	tests := []struct {
		bt   domain.BacklogType
		want bool
	}{
		{domain.BacklogTypeBug, true},
		{domain.BacklogTypeFeature, true},
		{domain.BacklogTypeImprovement, true},
		{domain.BacklogTypeTechDebt, true},
		{domain.BacklogTypeQuestion, true},
		{"unknown", false},
		{"", false},
	}
	for _, tc := range tests {
		t.Run(string(tc.bt), func(t *testing.T) {
			assert.Equal(t, tc.want, tc.bt.Valid())
		})
	}
}

func TestBacklogStatus_Valid(t *testing.T) {
	tests := []struct {
		status domain.BacklogStatus
		want   bool
	}{
		{domain.BacklogStatusOpen, true},
		{domain.BacklogStatusInProgress, true},
		{domain.BacklogStatusResolved, true},
		{domain.BacklogStatusWontFix, true},
		{"unknown", false},
		{"", false},
	}
	for _, tc := range tests {
		t.Run(string(tc.status), func(t *testing.T) {
			assert.Equal(t, tc.want, tc.status.Valid())
		})
	}
}

func TestPriority_Valid(t *testing.T) {
	tests := []struct {
		p    domain.Priority
		want bool
	}{
		{domain.PriorityLow, true},
		{domain.PriorityMedium, true},
		{domain.PriorityHigh, true},
		{domain.PriorityCritical, true},
		{"unknown", false},
		{"", false},
	}
	for _, tc := range tests {
		t.Run(string(tc.p), func(t *testing.T) {
			assert.Equal(t, tc.want, tc.p.Valid())
		})
	}
}

func TestFeatureType_Valid(t *testing.T) {
	tests := []struct {
		ft   domain.FeatureType
		want bool
	}{
		{domain.FeatureTypeFeature, true},
		{domain.FeatureTypePhase, true},
		{"unknown", false},
		{"", false},
	}
	for _, tc := range tests {
		t.Run(string(tc.ft), func(t *testing.T) {
			assert.Equal(t, tc.want, tc.ft.Valid())
		})
	}
}

func TestFeatureStatus_Valid(t *testing.T) {
	tests := []struct {
		status domain.FeatureStatus
		want   bool
	}{
		{domain.FeatureStatusNotStarted, true},
		{domain.FeatureStatusInProgress, true},
		{domain.FeatureStatusCompleted, true},
		{domain.FeatureStatusFailed, true},
		{"unknown", false},
		{"", false},
	}
	for _, tc := range tests {
		t.Run(string(tc.status), func(t *testing.T) {
			assert.Equal(t, tc.want, tc.status.Valid())
		})
	}
}

func TestTaskStatus_Valid(t *testing.T) {
	tests := []struct {
		status domain.TaskStatus
		want   bool
	}{
		{domain.TaskStatusNotStarted, true},
		{domain.TaskStatusInProgress, true},
		{domain.TaskStatusCompleted, true},
		{domain.TaskStatusFailed, true},
		{"unknown", false},
		{"", false},
	}
	for _, tc := range tests {
		t.Run(string(tc.status), func(t *testing.T) {
			assert.Equal(t, tc.want, tc.status.Valid())
		})
	}
}

func TestDocumentType_Valid(t *testing.T) {
	tests := []struct {
		dt   domain.DocumentType
		want bool
	}{
		{domain.DocumentTypeCodingStyle, true},
		{domain.DocumentTypeArchitecture, true},
		{domain.DocumentTypeParadigm, true},
		{domain.DocumentTypePattern, true},
		{domain.DocumentTypeGeneral, true},
		{"unknown", false},
		{"", false},
	}
	for _, tc := range tests {
		t.Run(string(tc.dt), func(t *testing.T) {
			assert.Equal(t, tc.want, tc.dt.Valid())
		})
	}
}
