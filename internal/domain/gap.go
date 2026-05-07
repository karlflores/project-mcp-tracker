package domain

import (
	"time"

	"github.com/google/uuid"
)

type GapKind string

const (
	GapKindTechnical   GapKind = "technical"
	GapKindProcess     GapKind = "process"
	GapKindScope       GapKind = "scope"
	GapKindDependency  GapKind = "dependency"
	GapKindPerformance GapKind = "performance"
	GapKindSecurity    GapKind = "security"
	GapKindUnknown     GapKind = "unknown"
)

type GapStatus string

const (
	GapStatusOpen         GapStatus = "open"
	GapStatusAcknowledged GapStatus = "acknowledged"
	GapStatusResolved     GapStatus = "resolved"
	GapStatusWontFix      GapStatus = "wont_fix"
)

type GapPriority string

const (
	GapPriorityLow      GapPriority = "low"
	GapPriorityMedium   GapPriority = "medium"
	GapPriorityHigh     GapPriority = "high"
	GapPriorityCritical GapPriority = "critical"
)

type Gap struct {
	ID          uuid.UUID   `json:"id"`
	ProjectID   uuid.UUID   `json:"project_id"`
	Title       string      `json:"title"`
	Description string      `json:"description"`
	Kind        GapKind     `json:"kind"`
	Status      GapStatus   `json:"status"`
	Priority    GapPriority `json:"priority"`
	Source      string      `json:"source"`
	FeatureID   *uuid.UUID  `json:"feature_id,omitempty"`
	TaskID      *uuid.UUID  `json:"task_id,omitempty"`
	UserStoryID *uuid.UUID  `json:"user_story_id,omitempty"`
	EpicID      *uuid.UUID  `json:"epic_id,omitempty"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
}

type CreateGapInput struct {
	Title       string      `json:"title"`
	Description string      `json:"description"`
	Kind        GapKind     `json:"kind"`
	Priority    GapPriority `json:"priority"`
	Source      string      `json:"source"`
	FeatureID   *uuid.UUID  `json:"feature_id"`
	TaskID      *uuid.UUID  `json:"task_id"`
	UserStoryID *uuid.UUID  `json:"user_story_id"`
	EpicID      *uuid.UUID  `json:"epic_id"`
}

type UpdateGapInput struct {
	Title       string      `json:"title"`
	Description string      `json:"description"`
	Kind        GapKind     `json:"kind"`
	Priority    GapPriority `json:"priority"`
	Status      GapStatus   `json:"status"`
	FeatureID   *uuid.UUID  `json:"feature_id"`
	TaskID      *uuid.UUID  `json:"task_id"`
	UserStoryID *uuid.UUID  `json:"user_story_id"`
	EpicID      *uuid.UUID  `json:"epic_id"`
}

type GapFilter struct {
	Status    *GapStatus
	Kind      *GapKind
	Priority  *GapPriority
	FeatureID *uuid.UUID
	EpicID    *uuid.UUID
}
