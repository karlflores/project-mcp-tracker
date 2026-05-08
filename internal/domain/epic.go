package domain

import (
	"time"

	"github.com/google/uuid"
)

type EpicStatus string

const (
	EpicStatusNotStarted EpicStatus = "not_started"
	EpicStatusInProgress EpicStatus = "in_progress"
	EpicStatusCompleted  EpicStatus = "completed"
	EpicStatusFailed     EpicStatus = "failed"
)

func (s EpicStatus) Valid() bool {
	switch s {
	case EpicStatusNotStarted, EpicStatusInProgress, EpicStatusCompleted, EpicStatusFailed:
		return true
	}
	return false
}

type Epic struct {
	ID          uuid.UUID  `json:"id"`
	ProjectID   uuid.UUID  `json:"project_id"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	Status      EpicStatus `json:"status"`
	OrderIndex  int        `json:"order_index"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type CreateEpicInput struct {
	Name        string      `json:"name"        validate:"required"`
	Description string      `json:"description"`
	Status      *EpicStatus `json:"status"`
	OrderIndex  *int        `json:"order_index"`
}

type UpdateEpicInput struct {
	Name        string      `json:"name"        validate:"required"`
	Description string      `json:"description"`
	Status      *EpicStatus `json:"status"`
}

type UpdateEpicStatusInput struct {
	Status EpicStatus `json:"status" validate:"required"`
}
