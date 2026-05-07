package domain

import (
	"time"

	"github.com/google/uuid"
)

type BacklogType string

const (
	BacklogTypeBug         BacklogType = "bug"
	BacklogTypeFeature     BacklogType = "feature"
	BacklogTypeImprovement BacklogType = "improvement"
	BacklogTypeTechDebt    BacklogType = "tech_debt"
	BacklogTypeQuestion    BacklogType = "question"
)

func (t BacklogType) Valid() bool {
	switch t {
	case BacklogTypeBug, BacklogTypeFeature, BacklogTypeImprovement,
		BacklogTypeTechDebt, BacklogTypeQuestion:
		return true
	}
	return false
}

type BacklogStatus string

const (
	BacklogStatusOpen       BacklogStatus = "open"
	BacklogStatusInProgress BacklogStatus = "in_progress"
	BacklogStatusResolved   BacklogStatus = "resolved"
	BacklogStatusWontFix    BacklogStatus = "wont_fix"
)

func (s BacklogStatus) Valid() bool {
	switch s {
	case BacklogStatusOpen, BacklogStatusInProgress, BacklogStatusResolved, BacklogStatusWontFix:
		return true
	}
	return false
}

type Priority string

const (
	PriorityLow      Priority = "low"
	PriorityMedium   Priority = "medium"
	PriorityHigh     Priority = "high"
	PriorityCritical Priority = "critical"
)

func (p Priority) Valid() bool {
	switch p {
	case PriorityLow, PriorityMedium, PriorityHigh, PriorityCritical:
		return true
	}
	return false
}

type BacklogItem struct {
	ID          uuid.UUID     `json:"id"`
	ProjectID   uuid.UUID     `json:"project_id"`
	Title       string        `json:"title"`
	Description string        `json:"description"`
	Type        BacklogType   `json:"type"`
	Priority    Priority      `json:"priority"`
	Status      BacklogStatus `json:"status"`
	Source      *string       `json:"source"`
	FeatureID   *uuid.UUID    `json:"feature_id"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
}

type CreateBacklogInput struct {
	Title       string      `json:"title"       validate:"required"`
	Description string      `json:"description"`
	Type        BacklogType `json:"type"`
	Priority    Priority    `json:"priority"`
	Source      string      `json:"source"`
	FeatureID   *uuid.UUID  `json:"feature_id"`
}

type UpdateBacklogInput struct {
	Title       string      `json:"title"       validate:"required"`
	Description string      `json:"description"`
	Type        BacklogType `json:"type"        validate:"required"`
	Priority    Priority    `json:"priority"    validate:"required"`
	Source      string      `json:"source"`
	FeatureID   *uuid.UUID  `json:"feature_id"`
}
