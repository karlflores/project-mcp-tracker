package domain

import (
	"time"

	"github.com/google/uuid"
)

type UserStory struct {
	ID                 uuid.UUID `json:"id"`
	FeatureID          uuid.UUID `json:"feature_id"`
	Title              string    `json:"title"`
	Description        string    `json:"description"`
	AcceptanceCriteria string    `json:"acceptance_criteria"`
	OrderIndex         int       `json:"order_index"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

type CreateUserStoryInput struct {
	Title              string `json:"title"               validate:"required"`
	Description        string `json:"description"`
	AcceptanceCriteria string `json:"acceptance_criteria"`
	OrderIndex         *int   `json:"order_index"`
}

type UpdateUserStoryInput struct {
	Title              string `json:"title"               validate:"required"`
	Description        string `json:"description"`
	AcceptanceCriteria string `json:"acceptance_criteria"`
}
