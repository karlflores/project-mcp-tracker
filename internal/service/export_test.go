package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/karlf/project-mcp-tracker/internal/domain"
	"github.com/karlf/project-mcp-tracker/internal/service"
)

type mockUserStoryRepo struct {
	listByFeatureFn func(ctx context.Context, featureID uuid.UUID) ([]*domain.UserStory, error)
}

func (m *mockUserStoryRepo) Create(_ context.Context, _ uuid.UUID, _ domain.CreateUserStoryInput) (*domain.UserStory, error) {
	return nil, nil
}
func (m *mockUserStoryRepo) GetByID(_ context.Context, _ uuid.UUID) (*domain.UserStory, error) {
	return nil, nil
}
func (m *mockUserStoryRepo) ListByFeature(ctx context.Context, featureID uuid.UUID) ([]*domain.UserStory, error) {
	if m.listByFeatureFn != nil {
		return m.listByFeatureFn(ctx, featureID)
	}
	return nil, nil
}
func (m *mockUserStoryRepo) Update(_ context.Context, _ uuid.UUID, _ domain.UpdateUserStoryInput) (*domain.UserStory, error) {
	return nil, nil
}
func (m *mockUserStoryRepo) Delete(_ context.Context, _ uuid.UUID) error        { return nil }
func (m *mockUserStoryRepo) Move(_ context.Context, _ uuid.UUID, _ int) error   { return nil }
func (m *mockUserStoryRepo) BulkReorder(_ context.Context, _ uuid.UUID, _ []uuid.UUID) error {
	return nil
}

func buildExportSvc(
	projRepo *mockProjectRepo,
	goalRepo *mockGoalRepo,
	techRepo *mockTechStackRepo,
	decisionRepo *mockDecisionRepo,
	epicRepo *mockEpicRepo,
	featureRepo *mockFeatureRepo,
	taskRepo *mockTaskRepo,
	documentRepo *mockDocumentRepo,
) *service.ExportService {
	return service.NewExportService(projRepo, goalRepo, techRepo, decisionRepo, epicRepo, featureRepo, taskRepo, &mockUserStoryRepo{}, documentRepo)
}

func happyExportRepos(projectID uuid.UUID) (
	*mockProjectRepo, *mockGoalRepo, *mockTechStackRepo,
	*mockDecisionRepo, *mockEpicRepo, *mockFeatureRepo,
	*mockTaskRepo, *mockDocumentRepo,
) {
	project := &domain.Project{
		ID:            projectID,
		Name:          "Test Project",
		Description:   "A project",
		Status:        domain.ProjectStatusActive,
		DefaultBranch: "main",
	}
	goals := []*domain.ProjectGoal{
		{ID: uuid.New(), ProjectID: projectID, Description: "Ship it", Achieved: false},
	}
	tech := []*domain.TechStackEntry{
		{ID: uuid.New(), ProjectID: projectID, Concern: "DB", Choice: "Postgres", Rationale: "reliable"},
	}
	decisions := []*domain.Decision{
		{ID: uuid.New(), ProjectID: projectID, Title: "Use Go", Status: domain.DecisionStatusDecided},
	}
	epicID := uuid.New()
	epics := []*domain.Epic{
		{ID: epicID, ProjectID: projectID, Name: "Core"},
	}
	featureID := uuid.New()
	features := []*domain.Feature{
		{ID: featureID, ProjectID: projectID, EpicID: &epicID, Name: "Login", Type: domain.FeatureTypeFeature, Status: domain.FeatureStatusCompleted},
	}
	tasks := []*domain.Task{
		{ID: uuid.New(), FeatureID: featureID, Name: "Implement", Status: domain.TaskStatusCompleted},
	}
	documents := []*domain.Document{
		{ID: uuid.New(), ProjectID: projectID, Type: domain.DocumentTypeGeneral, Title: "Overview", Content: "content"},
	}

	projRepo := &mockProjectRepo{
		getByIDFn: func(_ context.Context, _ uuid.UUID) (*domain.Project, error) { return project, nil },
	}
	goalRepo := &mockGoalRepo{
		listByProjectFn: func(_ context.Context, _ uuid.UUID) ([]*domain.ProjectGoal, error) { return goals, nil },
	}
	techRepo := &mockTechStackRepo{
		listByProjectFn: func(_ context.Context, _ uuid.UUID) ([]*domain.TechStackEntry, error) { return tech, nil },
	}
	decisionRepo := &mockDecisionRepo{
		listByProjectFn: func(_ context.Context, _ uuid.UUID, _ *domain.DecisionStatus) ([]*domain.Decision, error) {
			return decisions, nil
		},
	}
	epicRepo := &mockEpicRepo{
		listByProjectFn: func(_ context.Context, _ uuid.UUID) ([]*domain.Epic, error) { return epics, nil },
	}
	featureRepo := &mockFeatureRepo{
		listByProjectFn: func(_ context.Context, _ uuid.UUID, _ *uuid.UUID, _ *domain.FeatureStatus, _ *domain.FeatureType) ([]*domain.Feature, error) {
			return features, nil
		},
	}
	taskRepo := &mockTaskRepo{
		listByFeatureFn: func(_ context.Context, _ uuid.UUID) ([]*domain.Task, error) { return tasks, nil },
	}
	documentRepo := &mockDocumentRepo{
		listByProjectFn: func(_ context.Context, _ uuid.UUID, _ *domain.DocumentType, _ *string, _, _ int) ([]*domain.Document, error) {
			return documents, nil
		},
	}

	return projRepo, goalRepo, techRepo, decisionRepo, epicRepo, featureRepo, taskRepo, documentRepo
}

func TestExportService_ExportProject_HappyPath(t *testing.T) {
	ctx := context.Background()
	projectID := uuid.New()

	projRepo, goalRepo, techRepo, decisionRepo, epicRepo, featureRepo, taskRepo, documentRepo := happyExportRepos(projectID)
	svc := buildExportSvc(projRepo, goalRepo, techRepo, decisionRepo, epicRepo, featureRepo, taskRepo, documentRepo)

	md, err := svc.ExportProject(ctx, projectID)
	require.NoError(t, err)
	assert.Contains(t, md, "# Test Project")
	assert.Contains(t, md, "## Goals")
	assert.Contains(t, md, "Ship it")
	assert.Contains(t, md, "## Tech Stack")
	assert.Contains(t, md, "Postgres")
	assert.Contains(t, md, "## Decisions")
	assert.Contains(t, md, "Use Go")
	assert.Contains(t, md, "## Implementation Plan")
	assert.Contains(t, md, "Core")
	assert.Contains(t, md, "Login")
	assert.Contains(t, md, "## Documents")
	assert.Contains(t, md, "Overview")
}

func TestExportService_ExportProject_ProjectError(t *testing.T) {
	ctx := context.Background()
	projectID := uuid.New()

	projRepo := &mockProjectRepo{
		getByIDFn: func(_ context.Context, _ uuid.UUID) (*domain.Project, error) {
			return nil, errors.New("not found")
		},
	}
	goalRepo := &mockGoalRepo{}
	techRepo := &mockTechStackRepo{}
	decisionRepo := &mockDecisionRepo{}
	epicRepo := &mockEpicRepo{}
	featureRepo := &mockFeatureRepo{}
	taskRepo := &mockTaskRepo{}
	documentRepo := &mockDocumentRepo{}

	svc := buildExportSvc(projRepo, goalRepo, techRepo, decisionRepo, epicRepo, featureRepo, taskRepo, documentRepo)
	_, err := svc.ExportProject(ctx, projectID)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "service/export: ExportProject: project lookup")
}

func TestExportService_ExportProject_GoalsError(t *testing.T) {
	ctx := context.Background()
	projectID := uuid.New()

	projRepo, _, techRepo, decisionRepo, epicRepo, featureRepo, taskRepo, documentRepo := happyExportRepos(projectID)
	goalRepo := &mockGoalRepo{
		listByProjectFn: func(_ context.Context, _ uuid.UUID) ([]*domain.ProjectGoal, error) {
			return nil, errors.New("db error")
		},
	}

	svc := buildExportSvc(projRepo, goalRepo, techRepo, decisionRepo, epicRepo, featureRepo, taskRepo, documentRepo)
	_, err := svc.ExportProject(ctx, projectID)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "service/export: ExportProject: list goals")
}

func TestExportService_ExportProject_TasksError(t *testing.T) {
	ctx := context.Background()
	projectID := uuid.New()

	projRepo, goalRepo, techRepo, decisionRepo, epicRepo, featureRepo, _, documentRepo := happyExportRepos(projectID)
	taskRepo := &mockTaskRepo{
		listByFeatureFn: func(_ context.Context, _ uuid.UUID) ([]*domain.Task, error) {
			return nil, errors.New("db error")
		},
	}

	svc := buildExportSvc(projRepo, goalRepo, techRepo, decisionRepo, epicRepo, featureRepo, taskRepo, documentRepo)
	_, err := svc.ExportProject(ctx, projectID)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "service/export: ExportProject: list tasks for feature")
}
