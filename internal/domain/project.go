package domain

import (
	"time"

	"github.com/google/uuid"
)

type ProjectStatus string

const (
	ProjectStatusPlanning  ProjectStatus = "planning"
	ProjectStatusActive    ProjectStatus = "active"
	ProjectStatusOnHold    ProjectStatus = "on_hold"
	ProjectStatusCompleted ProjectStatus = "completed"
	ProjectStatusArchived  ProjectStatus = "archived"
)

func (s ProjectStatus) Valid() bool {
	switch s {
	case ProjectStatusPlanning, ProjectStatusActive, ProjectStatusOnHold,
		ProjectStatusCompleted, ProjectStatusArchived:
		return true
	}
	return false
}

type Project struct {
	ID                uuid.UUID     `json:"id"`
	Name              string        `json:"name"`
	Description       string        `json:"description"`
	Status            ProjectStatus `json:"status"`
	DefaultBranch     string        `json:"default_branch"`
	WorkingBranch     *string       `json:"working_branch"`
	DefinitionOfDone  string        `json:"definition_of_done"`
	DefinitionOfReady string        `json:"definition_of_ready"`
	CreatedAt         time.Time     `json:"created_at"`
	UpdatedAt         time.Time     `json:"updated_at"`
}

type CreateProjectInput struct {
	Name              string        `json:"name"              validate:"required"`
	Description       string        `json:"description"`
	Status            ProjectStatus `json:"status"`
	DefaultBranch     string        `json:"default_branch"`
	DefinitionOfDone  string        `json:"definition_of_done"`
	DefinitionOfReady string        `json:"definition_of_ready"`
}

type UpdateProjectInput struct {
	Name              string        `json:"name"              validate:"required"`
	Description       string        `json:"description"`
	Status            ProjectStatus `json:"status"            validate:"required"`
	DefaultBranch     string        `json:"default_branch"    validate:"required"`
	DefinitionOfDone  string        `json:"definition_of_done"`
	DefinitionOfReady string        `json:"definition_of_ready"`
}
