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

func TestRoadmapService_GetRoadmap(t *testing.T) {
	ctx := context.Background()

	projectID := uuid.New()
	epicID := uuid.New()
	featureID1 := uuid.New()
	featureID2 := uuid.New()

	project := &domain.Project{ID: projectID, Name: "My Project", Description: "desc"}
	epics := []*domain.Epic{{ID: epicID, Name: "Epic 1", Description: "epic desc"}}

	features := []*domain.Feature{
		{ID: featureID1, ProjectID: projectID, EpicID: &epicID, Name: "Feature 1", Type: domain.FeatureTypeFeature, Status: domain.FeatureStatusCompleted},
		{ID: featureID2, ProjectID: projectID, EpicID: nil, Name: "Ungrouped Feature", Type: domain.FeatureTypeFeature, Status: domain.FeatureStatusInProgress},
	}

	tasks1 := []*domain.Task{
		{ID: uuid.New(), FeatureID: featureID1, Status: domain.TaskStatusCompleted},
		{ID: uuid.New(), FeatureID: featureID1, Status: domain.TaskStatusNotStarted},
	}
	tasks2 := []*domain.Task{}

	tests := []struct {
		name        string
		projectErr  error
		epicsErr    error
		featuresErr error
		tasksErr    error
		wantErr     bool
	}{
		{"happy path", nil, nil, nil, nil, false},
		{"project error", errors.New("not found"), nil, nil, nil, true},
		{"epics error", nil, errors.New("db error"), nil, nil, true},
		{"features error", nil, nil, errors.New("db error"), nil, true},
		{"tasks error", nil, nil, nil, errors.New("db error"), true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			projRepo := &mockProjectRepo{
				getByIDFn: func(_ context.Context, _ uuid.UUID) (*domain.Project, error) {
					return project, tc.projectErr
				},
			}
			epicRepo := &mockEpicRepo{
				listByProjectFn: func(_ context.Context, _ uuid.UUID) ([]*domain.Epic, error) {
					return epics, tc.epicsErr
				},
			}
			featureRepo := &mockFeatureRepo{
				listByProjectFn: func(_ context.Context, _ uuid.UUID, _ *uuid.UUID, _ *domain.FeatureStatus, _ *domain.FeatureType) ([]*domain.Feature, error) {
					return features, tc.featuresErr
				},
			}
			taskRepo := &mockTaskRepo{
				listByFeatureFn: func(_ context.Context, fid uuid.UUID) ([]*domain.Task, error) {
					if tc.tasksErr != nil {
						return nil, tc.tasksErr
					}
					if fid == featureID1 {
						return tasks1, nil
					}
					return tasks2, nil
				},
			}

			svc := service.NewRoadmapService(projRepo, epicRepo, featureRepo, taskRepo)
			view, err := svc.GetRoadmap(ctx, projectID)

			if tc.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "service/roadmap: GetRoadmap")
			} else {
				require.NoError(t, err)
				assert.Equal(t, "My Project", view.ProjectName)
				assert.Equal(t, 2, view.TotalFeatures)
				assert.Equal(t, 1, view.CompletedFeatures)
				assert.Len(t, view.Epics, 1)
				assert.Len(t, view.Epics[0].Features, 1)
				assert.Equal(t, 2, view.Epics[0].Features[0].TotalTasks)
				assert.Equal(t, 1, view.Epics[0].Features[0].CompletedTasks)
				assert.Len(t, view.UngroupedFeatures, 1)
				assert.Equal(t, "Ungrouped Feature", view.UngroupedFeatures[0].Name)
			}
		})
	}
}
