package service

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"

	"github.com/karlf/project-mcp-tracker/internal/domain"
	"github.com/karlf/project-mcp-tracker/internal/repository"
)

// ExportService assembles a full project export as Markdown.
type ExportService struct {
	projectRepo   repository.ProjectRepository
	goalRepo      repository.GoalRepository
	techRepo      repository.TechStackRepository
	decisionRepo  repository.DecisionRepository
	epicRepo      repository.EpicRepository
	featureRepo   repository.FeatureRepository
	taskRepo      repository.TaskRepository
	userStoryRepo repository.UserStoryRepository
	documentRepo  repository.DocumentRepository
}

// NewExportService creates a new ExportService.
func NewExportService(
	projectRepo repository.ProjectRepository,
	goalRepo repository.GoalRepository,
	techRepo repository.TechStackRepository,
	decisionRepo repository.DecisionRepository,
	epicRepo repository.EpicRepository,
	featureRepo repository.FeatureRepository,
	taskRepo repository.TaskRepository,
	userStoryRepo repository.UserStoryRepository,
	documentRepo repository.DocumentRepository,
) *ExportService {
	return &ExportService{
		projectRepo:   projectRepo,
		goalRepo:      goalRepo,
		techRepo:      techRepo,
		decisionRepo:  decisionRepo,
		epicRepo:      epicRepo,
		featureRepo:   featureRepo,
		taskRepo:      taskRepo,
		userStoryRepo: userStoryRepo,
		documentRepo:  documentRepo,
	}
}

// ExportProject returns a Markdown representation of the entire project.
func (s *ExportService) ExportProject(ctx context.Context, projectID uuid.UUID) (string, error) {
	project, err := s.projectRepo.GetByID(ctx, projectID)
	if err != nil {
		return "", fmt.Errorf("service/export: ExportProject: project lookup: %w", err)
	}

	goals, err := s.goalRepo.ListByProject(ctx, projectID)
	if err != nil {
		return "", fmt.Errorf("service/export: ExportProject: list goals: %w", err)
	}

	tech, err := s.techRepo.ListByProject(ctx, projectID)
	if err != nil {
		return "", fmt.Errorf("service/export: ExportProject: list tech stack: %w", err)
	}

	decisions, err := s.decisionRepo.ListByProject(ctx, projectID, nil)
	if err != nil {
		return "", fmt.Errorf("service/export: ExportProject: list decisions: %w", err)
	}

	epics, err := s.epicRepo.ListByProject(ctx, projectID)
	if err != nil {
		return "", fmt.Errorf("service/export: ExportProject: list epics: %w", err)
	}

	features, err := s.featureRepo.ListByProject(ctx, projectID, nil, nil, nil)
	if err != nil {
		return "", fmt.Errorf("service/export: ExportProject: list features: %w", err)
	}

	documents, err := s.documentRepo.ListByProject(ctx, projectID, nil, nil, 1000, 0)
	if err != nil {
		return "", fmt.Errorf("service/export: ExportProject: list documents: %w", err)
	}

	// Gather tasks and user stories per feature.
	tasksByFeature := make(map[uuid.UUID][]*domain.Task, len(features))
	storiesByFeature := make(map[uuid.UUID][]*domain.UserStory, len(features))
	for _, f := range features {
		tasks, err := s.taskRepo.ListByFeature(ctx, f.ID)
		if err != nil {
			return "", fmt.Errorf("service/export: ExportProject: list tasks for feature %s: %w", f.ID, err)
		}
		tasksByFeature[f.ID] = tasks

		stories, err := s.userStoryRepo.ListByFeature(ctx, f.ID)
		if err != nil {
			return "", fmt.Errorf("service/export: ExportProject: list user stories for feature %s: %w", f.ID, err)
		}
		storiesByFeature[f.ID] = stories
	}

	var b strings.Builder

	// Title
	fmt.Fprintf(&b, "# %s\n\n", project.Name)

	// Overview
	if project.Description != "" {
		b.WriteString("## Overview\n\n")
		fmt.Fprintf(&b, "%s\n\n", project.Description)
	}

	// Project metadata
	b.WriteString("---\n\n")
	fmt.Fprintf(&b, "**Status:** %s  \n", project.Status)
	fmt.Fprintf(&b, "**Default Branch:** `%s`", project.DefaultBranch)
	if project.WorkingBranch != nil {
		fmt.Fprintf(&b, "  \n**Working Branch:** `%s`", *project.WorkingBranch)
	}
	b.WriteString("\n\n")

	// Definition of Ready / Done
	if project.DefinitionOfReady != "" {
		b.WriteString("---\n\n")
		b.WriteString("## Definition of Ready\n\n")
		fmt.Fprintf(&b, "%s\n\n", project.DefinitionOfReady)
	}
	if project.DefinitionOfDone != "" {
		b.WriteString("---\n\n")
		b.WriteString("## Definition of Done\n\n")
		fmt.Fprintf(&b, "%s\n\n", project.DefinitionOfDone)
	}

	// Goals
	if len(goals) > 0 {
		b.WriteString("---\n\n")
		b.WriteString("## Goals\n\n")
		for _, g := range goals {
			check := " "
			if g.Achieved {
				check = "x"
			}
			fmt.Fprintf(&b, "- [%s] %s\n", check, g.Description)
		}
		b.WriteString("\n")
	}

	// Tech Stack
	if len(tech) > 0 {
		b.WriteString("---\n\n")
		b.WriteString("## Tech Stack\n\n")
		b.WriteString("| Concern | Choice | Rationale |\n")
		b.WriteString("|---|---|---|\n")
		for _, t := range tech {
			fmt.Fprintf(&b, "| %s | %s | %s |\n", t.Concern, t.Choice, t.Rationale)
		}
		b.WriteString("\n")
	}

	// Decisions
	if len(decisions) > 0 {
		b.WriteString("---\n\n")
		b.WriteString("## Decisions\n\n")
		for i, d := range decisions {
			statusLabel := string(d.Status)
			if d.Status == domain.DecisionStatusDecided && d.Outcome != nil {
				statusLabel = "decided"
			}
			fmt.Fprintf(&b, "### %d. %s\n\n", i+1, d.Title)
			fmt.Fprintf(&b, "> **Status:** %s\n\n", statusLabel)
			if d.Description != "" {
				fmt.Fprintf(&b, "%s\n\n", d.Description)
			}
			if d.Outcome != nil {
				fmt.Fprintf(&b, "**Decision:** %s\n\n", *d.Outcome)
			}
			if d.Rationale != nil && *d.Rationale != "" {
				fmt.Fprintf(&b, "**Rationale:** %s\n\n", *d.Rationale)
			}
		}
	}

	// Build epic index
	epicIndex := make(map[uuid.UUID]*domain.Epic, len(epics))
	for _, e := range epics {
		epicIndex[e.ID] = e
	}

	// Group features by epic, preserving epic order
	featuresByEpic := make(map[uuid.UUID][]*domain.Feature)
	var ungroupedFeatures []*domain.Feature
	for _, f := range features {
		if f.EpicID != nil {
			featuresByEpic[*f.EpicID] = append(featuresByEpic[*f.EpicID], f)
		} else {
			ungroupedFeatures = append(ungroupedFeatures, f)
		}
	}

	// Epics -> Features -> Tasks
	if len(epics) > 0 || len(ungroupedFeatures) > 0 {
		b.WriteString("---\n\n")
		b.WriteString("## Implementation Plan\n\n")

		for _, epic := range epics {
			fmt.Fprintf(&b, "### Epic: %s\n\n", epic.Name)
			if epic.Description != "" {
				fmt.Fprintf(&b, "%s\n\n", epic.Description)
			}
			for _, f := range featuresByEpic[epic.ID] {
				writeFeature(&b, f, storiesByFeature[f.ID], tasksByFeature[f.ID])
			}
		}

		if len(ungroupedFeatures) > 0 {
			if len(epics) > 0 {
				b.WriteString("### Ungrouped\n\n")
			}
			for _, f := range ungroupedFeatures {
				writeFeature(&b, f, storiesByFeature[f.ID], tasksByFeature[f.ID])
			}
		}
	}

	// Documents by type
	if len(documents) > 0 {
		b.WriteString("---\n\n")
		b.WriteString("## Documents\n\n")
		byType := make(map[domain.DocumentType][]*domain.Document)
		for _, d := range documents {
			byType[d.Type] = append(byType[d.Type], d)
		}
		docTypes := []domain.DocumentType{
			domain.DocumentTypeArchitecture,
			domain.DocumentTypeCodingStyle,
			domain.DocumentTypeParadigm,
			domain.DocumentTypePattern,
			domain.DocumentTypeGeneral,
		}
		for _, dt := range docTypes {
			docs := byType[dt]
			if len(docs) == 0 {
				continue
			}
			fmt.Fprintf(&b, "### %s\n\n", titleCase(strings.ReplaceAll(string(dt), "_", " ")))
			for _, d := range docs {
				fmt.Fprintf(&b, "#### %s\n\n", d.Title)
				if d.Content != "" {
					fmt.Fprintf(&b, "%s\n\n", d.Content)
				}
				if len(d.Tags) > 0 {
					fmt.Fprintf(&b, "*Tags: %s*\n\n", strings.Join(d.Tags, ", "))
				}
			}
		}
	}

	return b.String(), nil
}

func titleCase(s string) string {
	if s == "" {
		return s
	}
	words := strings.Fields(s)
	for i, w := range words {
		if len(w) > 0 {
			words[i] = strings.ToUpper(w[:1]) + strings.ToLower(w[1:])
		}
	}
	return strings.Join(words, " ")
}

func writeTaskLine(b *strings.Builder, t *domain.Task) {
	icon := statusEmoji(string(t.Status))
	if !t.UpdatedAt.IsZero() {
		fmt.Fprintf(b, "- %s %s — *Updated: %s*\n", icon, t.Name, t.UpdatedAt.Format("2006-01-02"))
	} else {
		fmt.Fprintf(b, "- %s %s\n", icon, t.Name)
	}
}

func writeFeature(b *strings.Builder, f *domain.Feature, stories []*domain.UserStory, tasks []*domain.Task) {
	statusIcon := statusEmoji(string(f.Status))
	fmt.Fprintf(b, "#### %s %s `%s`\n\n", statusIcon, f.Name, f.Type)
	if !f.CreatedAt.IsZero() {
		fmt.Fprintf(b, "*Created: %s*\n\n", f.CreatedAt.Format("2006-01-02"))
	}
	if f.Description != "" {
		fmt.Fprintf(b, "%s\n\n", f.Description)
	}
	if f.SuccessCriteria != "" {
		b.WriteString("**Success Criteria**\n\n")
		fmt.Fprintf(b, "%s\n\n", f.SuccessCriteria)
	}
	if f.TestingCriteria != "" {
		b.WriteString("**Testing Criteria**\n\n")
		fmt.Fprintf(b, "%s\n\n", f.TestingCriteria)
	}
	if f.Notes != "" {
		b.WriteString("**Notes**\n\n")
		fmt.Fprintf(b, "%s\n\n", f.Notes)
	}
	if f.BranchName != nil {
		fmt.Fprintf(b, "**Branch:** `%s`", *f.BranchName)
		if f.BaseBranch != nil {
			fmt.Fprintf(b, " (from `%s`)", *f.BaseBranch)
		}
		b.WriteString("\n\n")
	}
	if f.CommitHash != nil {
		fmt.Fprintf(b, "**Commit:** `%s`\n\n", *f.CommitHash)
	}

	if len(stories) > 0 {
		// Index tasks by user_story_id for grouping.
		tasksByStory := make(map[uuid.UUID][]*domain.Task)
		var unlinkedTasks []*domain.Task
		for _, t := range tasks {
			if t.UserStoryID != nil {
				tasksByStory[*t.UserStoryID] = append(tasksByStory[*t.UserStoryID], t)
			} else {
				unlinkedTasks = append(unlinkedTasks, t)
			}
		}

		b.WriteString("**User Stories**\n\n")
		for _, s := range stories {
			fmt.Fprintf(b, "##### %s\n\n", s.Title)
			if s.Description != "" {
				fmt.Fprintf(b, "%s\n\n", s.Description)
			}
			if s.AcceptanceCriteria != "" {
				b.WriteString("*Acceptance Criteria*\n\n")
				fmt.Fprintf(b, "%s\n\n", s.AcceptanceCriteria)
			}
			storyTasks := tasksByStory[s.ID]
			if len(storyTasks) > 0 {
				for _, t := range storyTasks {
					writeTaskLine(b, t)
				}
				b.WriteString("\n")
			}
		}

		if len(unlinkedTasks) > 0 {
			b.WriteString("**Other Tasks**\n\n")
			for _, t := range unlinkedTasks {
				writeTaskLine(b, t)
			}
			b.WriteString("\n")
		}
	} else if len(tasks) > 0 {
		b.WriteString("**Tasks**\n\n")
		for _, t := range tasks {
			writeTaskLine(b, t)
		}
		b.WriteString("\n")
	}
}

func statusEmoji(status string) string {
	switch status {
	case "completed":
		return "✅"
	case "in_progress":
		return "🔄"
	case "failed":
		return "❌"
	default:
		return "⬜"
	}
}
