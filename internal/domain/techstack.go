package domain

import (
	"time"

	"github.com/google/uuid"
)

type TechStackEntry struct {
	ID         uuid.UUID `json:"id"`
	ProjectID  uuid.UUID `json:"project_id"`
	Concern    string    `json:"concern"`
	Choice     string    `json:"choice"`
	Rationale  string    `json:"rationale"`
	OrderIndex int       `json:"order_index"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type CreateTechStackInput struct {
	Concern    string `json:"concern"    validate:"required"`
	Choice     string `json:"choice"     validate:"required"`
	Rationale  string `json:"rationale"`
	OrderIndex *int   `json:"order_index"`
}

type UpdateTechStackInput struct {
	Concern   string `json:"concern"    validate:"required"`
	Choice    string `json:"choice"     validate:"required"`
	Rationale string `json:"rationale"`
}
