package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/karlf/project-mcp-tracker/internal/domain"
	"github.com/karlf/project-mcp-tracker/internal/repository"
)

// RoadmapFeature is a summarized view of a feature for the roadmap.
type RoadmapFeature struct {
	ID             uuid.UUID            `json:"id"`
	Name           string               `json:"name"`
	Type           domain.FeatureType   `json:"type"`
	Status         domain.FeatureStatus `json:"status"`
	BranchName     *string              `json:"branch_name"`
	TotalTasks     int                  `json:"total_tasks"`
	CompletedTasks int                  `json:"completed_tasks"`
}

// RoadmapEpic is a summarized view of an epic with its features for the roadmap.
type RoadmapEpic struct {
	ID          uuid.UUID        `json:"id"`
	Name        string           `json:"name"`
	Description string           `json:"description"`
	Features    []RoadmapFeature `json:"features"`
}

// RoadmapView is the full roadmap for a project.
type RoadmapView struct {
	ProjectName        string           `json:"project_name"`
	ProjectDescription string           `json:"project_description"`
	TotalFeatures      int              `json:"total_features"`
	CompletedFeatures  int              `json:"completed_features"`
	Epics              []RoadmapEpic    `json:"epics"`
	UngroupedFeatures  []RoadmapFeature `json:"ungrouped_features"`
}

// RoadmapService assembles roadmap views.
type RoadmapService struct {
	projectRepo repository.ProjectRepository
	epicRepo    repository.EpicRepository
	featureRepo repository.FeatureRepository
	taskRepo    repository.TaskRepository
}

// NewRoadmapService creates a new RoadmapService.
func NewRoadmapService(
	projectRepo repository.ProjectRepository,
	epicRepo repository.EpicRepository,
	featureRepo repository.FeatureRepository,
	taskRepo repository.TaskRepository,
) *RoadmapService {
	return &RoadmapService{
		projectRepo: projectRepo,
		epicRepo:    epicRepo,
		featureRepo: featureRepo,
		taskRepo:    taskRepo,
	}
}

// GetRoadmap builds a full roadmap view for the given project.
func (s *RoadmapService) GetRoadmap(ctx context.Context, projectID uuid.UUID) (*RoadmapView, error) {
	project, err := s.projectRepo.GetByID(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("service/roadmap: GetRoadmap: project lookup: %w", err)
	}

	epics, err := s.epicRepo.ListByProject(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("service/roadmap: GetRoadmap: list epics: %w", err)
	}

	features, err := s.featureRepo.ListByProject(ctx, projectID, nil, nil, nil)
	if err != nil {
		return nil, fmt.Errorf("service/roadmap: GetRoadmap: list features: %w", err)
	}

	// Build epic index for quick lookup.
	epicIndex := make(map[uuid.UUID]*RoadmapEpic, len(epics))
	roadmapEpics := make([]RoadmapEpic, 0, len(epics))
	for _, e := range epics {
		re := RoadmapEpic{
			ID:          e.ID,
			Name:        e.Name,
			Description: e.Description,
			Features:    []RoadmapFeature{},
		}
		roadmapEpics = append(roadmapEpics, re)
		epicIndex[e.ID] = &roadmapEpics[len(roadmapEpics)-1]
	}

	var ungrouped []RoadmapFeature
	totalFeatures := 0
	completedFeatures := 0

	for _, f := range features {
		tasks, err := s.taskRepo.ListByFeature(ctx, f.ID)
		if err != nil {
			return nil, fmt.Errorf("service/roadmap: GetRoadmap: list tasks for feature %s: %w", f.ID, err)
		}

		total := len(tasks)
		completed := 0
		for _, t := range tasks {
			if t.Status == domain.TaskStatusCompleted {
				completed++
			}
		}

		rf := RoadmapFeature{
			ID:             f.ID,
			Name:           f.Name,
			Type:           f.Type,
			Status:         f.Status,
			BranchName:     f.BranchName,
			TotalTasks:     total,
			CompletedTasks: completed,
		}

		totalFeatures++
		if f.Status == domain.FeatureStatusCompleted {
			completedFeatures++
		}

		if f.EpicID != nil {
			if epic, ok := epicIndex[*f.EpicID]; ok {
				epic.Features = append(epic.Features, rf)
				continue
			}
		}
		ungrouped = append(ungrouped, rf)
	}

	if ungrouped == nil {
		ungrouped = []RoadmapFeature{}
	}

	return &RoadmapView{
		ProjectName:        project.Name,
		ProjectDescription: project.Description,
		TotalFeatures:      totalFeatures,
		CompletedFeatures:  completedFeatures,
		Epics:              roadmapEpics,
		UngroupedFeatures:  ungrouped,
	}, nil
}
