package domain

import (
	"time"

	"github.com/google/uuid"
)

type FeatureType string

const (
	FeatureTypeFeature FeatureType = "feature"
	FeatureTypePhase   FeatureType = "phase"
)

func (t FeatureType) Valid() bool {
	switch t {
	case FeatureTypeFeature, FeatureTypePhase:
		return true
	}
	return false
}

type FeatureStatus string

const (
	FeatureStatusNotStarted FeatureStatus = "not_started"
	FeatureStatusInProgress FeatureStatus = "in_progress"
	FeatureStatusCompleted  FeatureStatus = "completed"
	FeatureStatusFailed     FeatureStatus = "failed"
)

func (s FeatureStatus) Valid() bool {
	switch s {
	case FeatureStatusNotStarted, FeatureStatusInProgress,
		FeatureStatusCompleted, FeatureStatusFailed:
		return true
	}
	return false
}

type Feature struct {
	ID              uuid.UUID     `json:"id"`
	ProjectID       uuid.UUID     `json:"project_id"`
	EpicID          *uuid.UUID    `json:"epic_id"`
	Type            FeatureType   `json:"type"`
	Name            string        `json:"name"`
	Description     string        `json:"description"`
	Status          FeatureStatus `json:"status"`
	Scope           string        `json:"scope"`
	SuccessCriteria string        `json:"success_criteria"`
	TestingCriteria string        `json:"testing_criteria"`
	Notes           string        `json:"notes"`
	OrderIndex      int           `json:"order_index"`
	BranchName      *string       `json:"branch_name"`
	BaseBranch      *string       `json:"base_branch"`
	CommitHash      *string       `json:"commit_hash"`
	CreatedAt       time.Time     `json:"created_at"`
	UpdatedAt       time.Time     `json:"updated_at"`
}

type CreateFeatureInput struct {
	EpicID          *uuid.UUID  `json:"epic_id"`
	Type            FeatureType `json:"type"            validate:"required"`
	Name            string      `json:"name"            validate:"required"`
	Description     string      `json:"description"`
	Scope           string      `json:"scope"`
	SuccessCriteria string      `json:"success_criteria"`
	TestingCriteria string      `json:"testing_criteria"`
	Notes           string      `json:"notes"`
	OrderIndex      *int        `json:"order_index"`
}

type UpdateFeatureInput struct {
	EpicID          *uuid.UUID  `json:"epic_id"`
	Type            FeatureType `json:"type"            validate:"required"`
	Name            string      `json:"name"            validate:"required"`
	Description     string      `json:"description"`
	Scope           string      `json:"scope"`
	SuccessCriteria string      `json:"success_criteria"`
	TestingCriteria string      `json:"testing_criteria"`
	Notes           string      `json:"notes"`
}
