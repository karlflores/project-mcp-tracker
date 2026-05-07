package domain

import (
	"time"

	"github.com/google/uuid"
)

type Epic struct {
	ID          uuid.UUID `json:"id"`
	ProjectID   uuid.UUID `json:"project_id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	OrderIndex  int       `json:"order_index"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CreateEpicInput struct {
	Name        string `json:"name"        validate:"required"`
	Description string `json:"description"`
	OrderIndex  *int   `json:"order_index"`
}

type UpdateEpicInput struct {
	Name        string `json:"name"        validate:"required"`
	Description string `json:"description"`
}
