package domain

import (
	"time"

	"github.com/google/uuid"
)

type TaskStatus string

const (
	TaskStatusNotStarted TaskStatus = "not_started"
	TaskStatusInProgress TaskStatus = "in_progress"
	TaskStatusCompleted  TaskStatus = "completed"
	TaskStatusFailed     TaskStatus = "failed"
)

func (s TaskStatus) Valid() bool {
	switch s {
	case TaskStatusNotStarted, TaskStatusInProgress,
		TaskStatusCompleted, TaskStatusFailed:
		return true
	}
	return false
}

type Task struct {
	ID              uuid.UUID  `json:"id"`
	FeatureID       uuid.UUID  `json:"feature_id"`
	UserStoryID     *uuid.UUID `json:"user_story_id"`
	Name            string     `json:"name"`
	Description     string     `json:"description"`
	TestingCriteria string     `json:"testing_criteria"`
	Status          TaskStatus `json:"status"`
	OrderIndex      int        `json:"order_index"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

// TaskSearchResult is returned by cross-project task search and includes the
// parent project and feature IDs so the caller can act on results immediately.
type TaskSearchResult struct {
	Task
	ProjectID   uuid.UUID `json:"project_id"`
	FeatureName string    `json:"feature_name"`
}

type CreateTaskInput struct {
	UserStoryID     *uuid.UUID `json:"user_story_id"`
	Name            string     `json:"name"             validate:"required"`
	Description     string     `json:"description"`
	TestingCriteria string     `json:"testing_criteria"`
	OrderIndex      *int       `json:"order_index"`
}

type UpdateTaskInput struct {
	UserStoryID     *uuid.UUID `json:"user_story_id"`
	Name            string     `json:"name"             validate:"required"`
	Description     string     `json:"description"`
	TestingCriteria string     `json:"testing_criteria"`
}
