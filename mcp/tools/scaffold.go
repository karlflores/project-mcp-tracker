package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/karlf/project-mcp-tracker/internal/domain"
)

// scaffoldInput is the top-level JSON schema accepted by scaffold_project.
type scaffoldInput struct {
	Name              string `json:"name"`
	Description       string `json:"description"`
	DefaultBranch     string `json:"default_branch"`
	DefinitionOfDone  string `json:"definition_of_done"`
	DefinitionOfReady string `json:"definition_of_ready"`

	Goals     []scaffoldGoal      `json:"goals"`
	TechStack []scaffoldTech      `json:"tech_stack"`
	Decisions []scaffoldDecision  `json:"decisions"`
	Epics     []scaffoldEpic      `json:"epics"`
}

type scaffoldGoal struct {
	Description string `json:"description"`
}

type scaffoldTech struct {
	Concern   string `json:"concern"`
	Choice    string `json:"choice"`
	Rationale string `json:"rationale"`
}

type scaffoldDecision struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Outcome     string `json:"outcome"`
	Rationale   string `json:"rationale"`
}

type scaffoldEpic struct {
	Name        string             `json:"name"`
	Description string             `json:"description"`
	Features    []scaffoldFeature  `json:"features"`
}

type scaffoldFeature struct {
	Name            string `json:"name"`
	Description     string `json:"description"`
	Type            string `json:"type"`
	Scope           string `json:"scope"`
	SuccessCriteria string `json:"success_criteria"`
	TestingCriteria string `json:"testing_criteria"`
	Notes           string `json:"notes"`
}

// scaffoldResult is returned to the caller so the agent has all created IDs.
type scaffoldResult struct {
	ProjectID      string               `json:"project_id"`
	ContextWritten string               `json:"context_file,omitempty"`
	Goals          []idName             `json:"goals"`
	TechStack      []idName             `json:"tech_stack"`
	Decisions      []idName             `json:"decisions"`
	Epics          []scaffoldEpicResult `json:"epics"`
}

type idName struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type scaffoldEpicResult struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Features []idName `json:"features"`
}

// RegisterScaffoldTools registers the scaffold_project tool.
func RegisterScaffoldTools(s *server.MCPServer, svcs Services) {
	s.AddTool(
		mcp.NewTool("scaffold_project",
			mcp.WithDescription(`Bootstrap an entire project in one call.

Accepts a single JSON string describing the full project structure: name, description, goals, tech stack decisions, open decisions, epics (each containing features). Returns all created IDs so the agent can reference them immediately.

goals:     [{description}]
tech_stack: [{concern, choice, rationale}]
decisions: [{title, description, outcome, rationale}]  — outcome makes it immediately 'decided'
epics:     [{name, description, features: [{name, description, type, scope, success_criteria, testing_criteria, notes}]}]`),
			mcp.WithString("project_json",
				mcp.Required(),
				mcp.Description(`JSON object with: name (required), description, default_branch, definition_of_done, definition_of_ready, goals[], tech_stack[], decisions[], epics[] (each epic may contain features[])`),
			),
			mcp.WithString("repo_path",
				mcp.Description("Optional: absolute path to the repository root. If provided, writes .mcp-tracker.json there so get_project_context works immediately in future sessions."),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			raw := getString(req, "project_json")
			var in scaffoldInput
			if err := json.Unmarshal([]byte(raw), &in); err != nil {
				return nil, fmt.Errorf("tool/scaffold_project: invalid project_json: %w", err)
			}
			if in.Name == "" {
				return nil, fmt.Errorf("tool/scaffold_project: project name is required")
			}

			// 1. Create project
			proj, err := svcs.Project.Create(ctx, domain.CreateProjectInput{
				Name:              in.Name,
				Description:       in.Description,
				DefaultBranch:     in.DefaultBranch,
				DefinitionOfDone:  in.DefinitionOfDone,
				DefinitionOfReady: in.DefinitionOfReady,
			})
			if err != nil {
				return nil, fmt.Errorf("tool/scaffold_project: create project: %w", err)
			}
			result := scaffoldResult{ProjectID: proj.ID.String()}

			// Optionally write .mcp-tracker.json so future sessions resolve immediately.
			if repoPath := getString(req, "repo_path"); repoPath != "" {
				pc := projectContextFile{ProjectID: proj.ID.String()}
				b, _ := json.MarshalIndent(pc, "", "  ")
				b = append(b, '\n')
				dest := filepath.Join(repoPath, contextFileName)
				if err := os.WriteFile(dest, b, 0o644); err != nil {
					return nil, fmt.Errorf("tool/scaffold_project: write context file: %w", err)
				}
				result.ContextWritten = dest
			}

			// 2. Goals
			for i, g := range in.Goals {
				created, err := svcs.Goal.Create(ctx, proj.ID, domain.CreateGoalInput{
					Description: g.Description,
				})
				if err != nil {
					return nil, fmt.Errorf("tool/scaffold_project: goal %d: %w", i, err)
				}
				result.Goals = append(result.Goals, idName{ID: created.ID.String(), Name: created.Description})
			}

			// 3. Tech stack
			for i, t := range in.TechStack {
				created, err := svcs.TechStack.Create(ctx, proj.ID, domain.CreateTechStackInput{
					Concern:   t.Concern,
					Choice:    t.Choice,
					Rationale: t.Rationale,
				})
				if err != nil {
					return nil, fmt.Errorf("tool/scaffold_project: tech_stack %d: %w", i, err)
				}
				result.TechStack = append(result.TechStack, idName{ID: created.ID.String(), Name: created.Concern + ": " + created.Choice})
			}

			// 4. Decisions
			for i, dec := range in.Decisions {
				d, err := svcs.Decision.Create(ctx, proj.ID, domain.CreateDecisionInput{
					Title:       dec.Title,
					Description: dec.Description,
				})
				if err != nil {
					return nil, fmt.Errorf("tool/scaffold_project: decision %d: %w", i, err)
				}
				if dec.Outcome != "" {
					d, err = svcs.Decision.Resolve(ctx, d.ID, dec.Outcome, dec.Rationale)
					if err != nil {
						return nil, fmt.Errorf("tool/scaffold_project: decision %d resolve: %w", i, err)
					}
				}
				result.Decisions = append(result.Decisions, idName{ID: d.ID.String(), Name: d.Title})
			}

			// 5. Epics + features
			for i, ep := range in.Epics {
				epic, err := svcs.Epic.Create(ctx, proj.ID, domain.CreateEpicInput{
					Name:        ep.Name,
					Description: ep.Description,
				})
				if err != nil {
					return nil, fmt.Errorf("tool/scaffold_project: epic %d: %w", i, err)
				}
				epicResult := scaffoldEpicResult{ID: epic.ID.String(), Name: epic.Name}

				for j, ft := range ep.Features {
					ftype := domain.FeatureType(ft.Type)
					if ftype == "" {
						ftype = domain.FeatureTypeFeature
					}
					created, err := svcs.Feature.Create(ctx, proj.ID, domain.CreateFeatureInput{
						EpicID:          &epic.ID,
						Type:            ftype,
						Name:            ft.Name,
						Description:     ft.Description,
						Scope:           ft.Scope,
						SuccessCriteria: ft.SuccessCriteria,
						TestingCriteria: ft.TestingCriteria,
						Notes:           ft.Notes,
					})
					if err != nil {
						return nil, fmt.Errorf("tool/scaffold_project: epic %d feature %d: %w", i, j, err)
					}
					epicResult.Features = append(epicResult.Features, idName{ID: created.ID.String(), Name: created.Name})
				}
				result.Epics = append(result.Epics, epicResult)
			}

			return resultJSON(result)
		},
	)
}
