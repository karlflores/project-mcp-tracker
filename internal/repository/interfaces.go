package repository

import (
	"context"

	"github.com/google/uuid"

	"github.com/karlf/project-mcp-tracker/internal/domain"
)

type ProjectRepository interface {
	Create(ctx context.Context, input domain.CreateProjectInput) (*domain.Project, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Project, error)
	List(ctx context.Context, status *domain.ProjectStatus, limit, offset int) ([]*domain.Project, error)
	Update(ctx context.Context, id uuid.UUID, input domain.UpdateProjectInput) (*domain.Project, error)
	Delete(ctx context.Context, id uuid.UUID) error
	UpdateStatus(ctx context.Context, id uuid.UUID, status domain.ProjectStatus) (*domain.Project, error)
	UpdateWorkingBranch(ctx context.Context, id uuid.UUID, branch *string) (*domain.Project, error)
	ExistsByName(ctx context.Context, name string) (bool, error)
}

type GoalRepository interface {
	Create(ctx context.Context, projectID uuid.UUID, input domain.CreateGoalInput) (*domain.ProjectGoal, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.ProjectGoal, error)
	ListByProject(ctx context.Context, projectID uuid.UUID) ([]*domain.ProjectGoal, error)
	Update(ctx context.Context, id uuid.UUID, input domain.UpdateGoalInput) (*domain.ProjectGoal, error)
	Delete(ctx context.Context, id uuid.UUID) error
	MarkAchieved(ctx context.Context, id uuid.UUID, achieved bool) (*domain.ProjectGoal, error)
	Move(ctx context.Context, id uuid.UUID, targetIndex int) error
	BulkReorder(ctx context.Context, projectID uuid.UUID, orderedIDs []uuid.UUID) error
}

type TechStackRepository interface {
	Create(ctx context.Context, projectID uuid.UUID, input domain.CreateTechStackInput) (*domain.TechStackEntry, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.TechStackEntry, error)
	ListByProject(ctx context.Context, projectID uuid.UUID) ([]*domain.TechStackEntry, error)
	Update(ctx context.Context, id uuid.UUID, input domain.UpdateTechStackInput) (*domain.TechStackEntry, error)
	Delete(ctx context.Context, id uuid.UUID) error
	Move(ctx context.Context, id uuid.UUID, targetIndex int) error
	BulkReorder(ctx context.Context, projectID uuid.UUID, orderedIDs []uuid.UUID) error
}

type DecisionRepository interface {
	Create(ctx context.Context, projectID uuid.UUID, input domain.CreateDecisionInput) (*domain.Decision, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Decision, error)
	ListByProject(ctx context.Context, projectID uuid.UUID, status *domain.DecisionStatus) ([]*domain.Decision, error)
	Update(ctx context.Context, id uuid.UUID, input domain.CreateDecisionInput) (*domain.Decision, error)
	Delete(ctx context.Context, id uuid.UUID) error
	UpdateStatus(ctx context.Context, id uuid.UUID, status domain.DecisionStatus, outcome, rationale *string) (*domain.Decision, error)
}

type BacklogRepository interface {
	Create(ctx context.Context, projectID uuid.UUID, input domain.CreateBacklogInput) (*domain.BacklogItem, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.BacklogItem, error)
	ListByProject(ctx context.Context, projectID uuid.UUID, status *domain.BacklogStatus, btype *domain.BacklogType, priority *domain.Priority, limit, offset int) ([]*domain.BacklogItem, error)
	Update(ctx context.Context, id uuid.UUID, input domain.UpdateBacklogInput) (*domain.BacklogItem, error)
	Delete(ctx context.Context, id uuid.UUID) error
	UpdateStatus(ctx context.Context, id uuid.UUID, status domain.BacklogStatus) (*domain.BacklogItem, error)
}

type EpicRepository interface {
	Create(ctx context.Context, projectID uuid.UUID, input domain.CreateEpicInput) (*domain.Epic, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Epic, error)
	ListByProject(ctx context.Context, projectID uuid.UUID) ([]*domain.Epic, error)
	Update(ctx context.Context, id uuid.UUID, input domain.UpdateEpicInput) (*domain.Epic, error)
	Delete(ctx context.Context, id uuid.UUID) error
	UpdateStatus(ctx context.Context, id uuid.UUID, status domain.EpicStatus) (*domain.Epic, error)
	Move(ctx context.Context, id uuid.UUID, targetIndex int) error
	BulkReorder(ctx context.Context, projectID uuid.UUID, orderedIDs []uuid.UUID) error
}

type FeatureRepository interface {
	Create(ctx context.Context, projectID uuid.UUID, input domain.CreateFeatureInput) (*domain.Feature, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Feature, error)
	ListByProject(ctx context.Context, projectID uuid.UUID, epicID *uuid.UUID, status *domain.FeatureStatus, ftype *domain.FeatureType) ([]*domain.Feature, error)
	Search(ctx context.Context, projectID *uuid.UUID, query string, limit, offset int) ([]*domain.Feature, error)
	Update(ctx context.Context, id uuid.UUID, input domain.UpdateFeatureInput) (*domain.Feature, error)
	Delete(ctx context.Context, id uuid.UUID) error
	UpdateStatus(ctx context.Context, id uuid.UUID, status domain.FeatureStatus) (*domain.Feature, error)
	UpdateBranch(ctx context.Context, id uuid.UUID, branchName, baseBranch *string) (*domain.Feature, error)
	UpdateCommit(ctx context.Context, id uuid.UUID, commitHash string) (*domain.Feature, error)
	Move(ctx context.Context, id uuid.UUID, projectID uuid.UUID, targetIndex int) error
	BulkReorder(ctx context.Context, projectID uuid.UUID, orderedIDs []uuid.UUID) error
}

type TaskRepository interface {
	Create(ctx context.Context, featureID uuid.UUID, input domain.CreateTaskInput) (*domain.Task, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Task, error)
	ListByFeature(ctx context.Context, featureID uuid.UUID) ([]*domain.Task, error)
	Search(ctx context.Context, projectID *uuid.UUID, query string, limit, offset int) ([]*domain.TaskSearchResult, error)
	Update(ctx context.Context, id uuid.UUID, input domain.UpdateTaskInput) (*domain.Task, error)
	Delete(ctx context.Context, id uuid.UUID) error
	UpdateStatus(ctx context.Context, id uuid.UUID, status domain.TaskStatus) (*domain.Task, error)
	BulkUpdateStatus(ctx context.Context, ids []uuid.UUID, status domain.TaskStatus) ([]*domain.Task, error)
	Move(ctx context.Context, id uuid.UUID, featureID uuid.UUID, targetIndex int) error
	BulkReorder(ctx context.Context, featureID uuid.UUID, orderedIDs []uuid.UUID) error
}

type UserStoryRepository interface {
	Create(ctx context.Context, featureID uuid.UUID, input domain.CreateUserStoryInput) (*domain.UserStory, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.UserStory, error)
	ListByFeature(ctx context.Context, featureID uuid.UUID) ([]*domain.UserStory, error)
	Update(ctx context.Context, id uuid.UUID, input domain.UpdateUserStoryInput) (*domain.UserStory, error)
	Delete(ctx context.Context, id uuid.UUID) error
	Move(ctx context.Context, id uuid.UUID, targetIndex int) error
	BulkReorder(ctx context.Context, featureID uuid.UUID, orderedIDs []uuid.UUID) error
}

type DocumentRepository interface {
	Create(ctx context.Context, projectID uuid.UUID, input domain.CreateDocumentInput) (*domain.Document, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Document, error)
	ListByProject(ctx context.Context, projectID uuid.UUID, docType *domain.DocumentType, tag *string, limit, offset int) ([]*domain.Document, error)
	Update(ctx context.Context, id uuid.UUID, input domain.UpdateDocumentInput) (*domain.Document, error)
	Delete(ctx context.Context, id uuid.UUID) error
	Search(ctx context.Context, projectID uuid.UUID, query string) ([]*domain.Document, error)
}

type FeatureDependencyRepository interface {
	Add(ctx context.Context, fromID, toID uuid.UUID, kind domain.DependencyKind) error
	Remove(ctx context.Context, fromID, toID uuid.UUID) error
	ListByFeature(ctx context.Context, featureID uuid.UUID) ([]*domain.FeatureDependency, error)
	ListByProject(ctx context.Context, projectID uuid.UUID) ([]*domain.FeatureDependency, error)
}

type TaskDependencyRepository interface {
	Add(ctx context.Context, fromID, toID uuid.UUID, kind domain.DependencyKind) error
	Remove(ctx context.Context, fromID, toID uuid.UUID) error
	ListByTask(ctx context.Context, taskID uuid.UUID) ([]*domain.TaskDependency, error)
	ListByFeature(ctx context.Context, featureID uuid.UUID) ([]*domain.TaskDependency, error)
}

type GapRepository interface {
	Create(ctx context.Context, projectID uuid.UUID, input domain.CreateGapInput) (*domain.Gap, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Gap, error)
	ListByProject(ctx context.Context, projectID uuid.UUID, filter domain.GapFilter, limit, offset int) ([]*domain.Gap, error)
	Update(ctx context.Context, id uuid.UUID, input domain.UpdateGapInput) (*domain.Gap, error)
	Delete(ctx context.Context, id uuid.UUID) error
}
