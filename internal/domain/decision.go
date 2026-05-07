package domain

import (
	"time"

	"github.com/google/uuid"
)

type DecisionStatus string

const (
	DecisionStatusOpen     DecisionStatus = "open"
	DecisionStatusDecided  DecisionStatus = "decided"
	DecisionStatusDeferred DecisionStatus = "deferred"
)

func (s DecisionStatus) Valid() bool {
	switch s {
	case DecisionStatusOpen, DecisionStatusDecided, DecisionStatusDeferred:
		return true
	}
	return false
}

type Decision struct {
	ID          uuid.UUID      `json:"id"`
	ProjectID   uuid.UUID      `json:"project_id"`
	Title       string         `json:"title"`
	Description string         `json:"description"`
	Status      DecisionStatus `json:"status"`
	Outcome     *string        `json:"outcome"`
	Rationale   *string        `json:"rationale"`
	OrderIndex  int            `json:"order_index"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
}

type CreateDecisionInput struct {
	Title       string `json:"title"       validate:"required"`
	Description string `json:"description"`
}

type ResolveDecisionInput struct {
	Outcome   string `json:"outcome"   validate:"required"`
	Rationale string `json:"rationale"`
}
