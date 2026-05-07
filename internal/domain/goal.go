package domain

import (
	"time"

	"github.com/google/uuid"
)

type ProjectGoal struct {
	ID          uuid.UUID `json:"id"`
	ProjectID   uuid.UUID `json:"project_id"`
	Description string    `json:"description"`
	Achieved    bool      `json:"achieved"`
	OrderIndex  int       `json:"order_index"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CreateGoalInput struct {
	Description string `json:"description" validate:"required"`
	OrderIndex  *int   `json:"order_index"`
}

type UpdateGoalInput struct {
	Description string `json:"description" validate:"required"`
}
