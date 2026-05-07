package tools_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/karlf/project-mcp-tracker/internal/domain"
	"github.com/karlf/project-mcp-tracker/internal/service"
	"github.com/karlf/project-mcp-tracker/mcp/tools"
)

// callTool invokes the named tool on the MCPServer via HandleMessage and
// returns either the CallToolResult or an error (protocol or tool-level).
func callTool(t *testing.T, s *server.MCPServer, name string, args map[string]any) (*mcp.CallToolResult, error) {
	t.Helper()
	reqMsg := struct {
		JSONRPC string         `json:"jsonrpc"`
		ID      int            `json:"id"`
		Method  string         `json:"method"`
		Params  map[string]any `json:"params"`
	}{
		JSONRPC: "2.0",
		ID:      1,
		Method:  "tools/call",
		Params: map[string]any{
			"name":      name,
			"arguments": args,
		},
	}
	raw, err := json.Marshal(reqMsg)
	require.NoError(t, err)

	resp := s.HandleMessage(context.Background(), raw)
	respBytes, err := json.Marshal(resp)
	require.NoError(t, err)

	// Decode as a generic map to check for error vs result.
	var generic struct {
		Error  *mcp.JSONRPCErrorDetails `json:"error"`
		Result *mcp.CallToolResult      `json:"result"`
	}
	require.NoError(t, json.Unmarshal(respBytes, &generic))
	if generic.Error != nil {
		return nil, errors.New(generic.Error.Message)
	}
	return generic.Result, nil
}

// --- Project: list_projects ---

func TestListProjects_HappyPath(t *testing.T) {
	projectID := uuid.New()
	want := []*domain.Project{{ID: projectID, Name: "test"}}

	s := server.NewMCPServer("test", "0")
	svcs := tools.Services{
		Project: service.NewProjectService(&testProjectRepo{
			listFn: func(_ context.Context, _ *domain.ProjectStatus, _, _ int) ([]*domain.Project, error) {
				return want, nil
			},
		}),
	}
	tools.RegisterProjectTools(s, svcs)

	result, err := callTool(t, s, "list_projects", map[string]any{})
	require.NoError(t, err)
	require.NotNil(t, result)
	require.False(t, result.IsError)
	var projects []*domain.Project
	require.NoError(t, json.Unmarshal([]byte(mcp.GetTextFromContent(result.Content[0])), &projects))
	assert.Equal(t, projectID, projects[0].ID)
}

func TestListProjects_ServiceError(t *testing.T) {
	s := server.NewMCPServer("test", "0")
	svcs := tools.Services{
		Project: service.NewProjectService(&testProjectRepo{
			listFn: func(_ context.Context, _ *domain.ProjectStatus, _, _ int) ([]*domain.Project, error) {
				return nil, errors.New("db error")
			},
		}),
	}
	tools.RegisterProjectTools(s, svcs)

	result, err := callTool(t, s, "list_projects", map[string]any{})
	assert.True(t, err != nil || (result != nil && result.IsError))
}

// --- Project: get_project ---

func TestGetProject(t *testing.T) {
	projectID := uuid.New()
	want := &domain.Project{ID: projectID, Name: "proj"}

	tests := []struct {
		name    string
		args    map[string]any
		fn      func(context.Context, uuid.UUID) (*domain.Project, error)
		wantErr bool
	}{
		{
			name: "happy path",
			args: map[string]any{"project_id": projectID.String()},
			fn: func(_ context.Context, _ uuid.UUID) (*domain.Project, error) {
				return want, nil
			},
		},
		{
			name:    "invalid UUID",
			args:    map[string]any{"project_id": "not-a-uuid"},
			wantErr: true,
		},
		{
			name: "service error",
			args: map[string]any{"project_id": projectID.String()},
			fn: func(_ context.Context, _ uuid.UUID) (*domain.Project, error) {
				return nil, errors.New("not found")
			},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := server.NewMCPServer("test", "0")
			svcs := tools.Services{
				Project: service.NewProjectService(&testProjectRepo{getByIDFn: tc.fn}),
			}
			tools.RegisterProjectTools(s, svcs)

			result, err := callTool(t, s, "get_project", tc.args)
			if tc.wantErr {
				assert.True(t, err != nil || (result != nil && result.IsError))
			} else {
				require.NoError(t, err)
				require.False(t, result.IsError)
				var p domain.Project
				require.NoError(t, json.Unmarshal([]byte(mcp.GetTextFromContent(result.Content[0])), &p))
				assert.Equal(t, projectID, p.ID)
			}
		})
	}
}

// --- Goals: list_goals ---

func TestListGoals(t *testing.T) {
	projectID := uuid.New()
	want := []*domain.ProjectGoal{{ID: uuid.New(), Description: "goal 1"}}

	tests := []struct {
		name    string
		fn      func(context.Context, uuid.UUID) ([]*domain.ProjectGoal, error)
		wantErr bool
	}{
		{
			name: "happy path",
			fn: func(_ context.Context, _ uuid.UUID) ([]*domain.ProjectGoal, error) {
				return want, nil
			},
		},
		{
			name:    "service error",
			fn:      func(_ context.Context, _ uuid.UUID) ([]*domain.ProjectGoal, error) { return nil, errors.New("fail") },
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := server.NewMCPServer("test", "0")
			svcs := tools.Services{
				Goal: service.NewGoalService(&testGoalRepo{listByProjectFn: tc.fn}, noopProjectRepo{}),
			}
			tools.RegisterProjectTools(s, svcs)

			result, err := callTool(t, s, "list_goals", map[string]any{
				"project_id": projectID.String(),
			})
			if tc.wantErr {
				assert.True(t, err != nil || (result != nil && result.IsError))
			} else {
				require.NoError(t, err)
				var goals []*domain.ProjectGoal
				require.NoError(t, json.Unmarshal([]byte(mcp.GetTextFromContent(result.Content[0])), &goals))
				assert.Len(t, goals, 1)
			}
		})
	}
}

// --- Goals: mark_goal_achieved ---

func TestMarkGoalAchieved(t *testing.T) {
	goalID := uuid.New()
	want := &domain.ProjectGoal{ID: goalID, Achieved: true}

	tests := []struct {
		name    string
		fn      func(context.Context, uuid.UUID, bool) (*domain.ProjectGoal, error)
		wantErr bool
	}{
		{
			name: "happy path",
			fn: func(_ context.Context, id uuid.UUID, achieved bool) (*domain.ProjectGoal, error) {
				assert.Equal(t, goalID, id)
				assert.True(t, achieved)
				return want, nil
			},
		},
		{
			name: "service error",
			fn: func(_ context.Context, _ uuid.UUID, _ bool) (*domain.ProjectGoal, error) {
				return nil, errors.New("fail")
			},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := server.NewMCPServer("test", "0")
			svcs := tools.Services{
				Goal: service.NewGoalService(&testGoalRepo{markAchievedFn: tc.fn}, noopProjectRepo{}),
			}
			tools.RegisterProjectTools(s, svcs)

			result, err := callTool(t, s, "mark_goal_achieved", map[string]any{
				"goal_id":  goalID.String(),
				"achieved": true,
			})
			if tc.wantErr {
				assert.True(t, err != nil || (result != nil && result.IsError))
			} else {
				require.NoError(t, err)
				var g domain.ProjectGoal
				require.NoError(t, json.Unmarshal([]byte(mcp.GetTextFromContent(result.Content[0])), &g))
				assert.Equal(t, goalID, g.ID)
			}
		})
	}
}

// --- Decisions: resolve_decision ---

func TestResolveDecision(t *testing.T) {
	decisionID := uuid.New()
	outcome := "use postgres"
	rationale := "best choice"
	want := &domain.Decision{
		ID:      decisionID,
		Status:  domain.DecisionStatusDecided,
		Outcome: &outcome,
	}

	tests := []struct {
		name    string
		fn      func(context.Context, uuid.UUID, domain.DecisionStatus, *string, *string) (*domain.Decision, error)
		wantErr bool
	}{
		{
			name: "happy path",
			fn: func(_ context.Context, _ uuid.UUID, _ domain.DecisionStatus, _, _ *string) (*domain.Decision, error) {
				return want, nil
			},
		},
		{
			name: "service error",
			fn: func(_ context.Context, _ uuid.UUID, _ domain.DecisionStatus, _, _ *string) (*domain.Decision, error) {
				return nil, errors.New("fail")
			},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := server.NewMCPServer("test", "0")
			svcs := tools.Services{
				Decision: service.NewDecisionService(&testDecisionRepo{
					getByIDFn: func(_ context.Context, _ uuid.UUID) (*domain.Decision, error) {
						return &domain.Decision{ID: decisionID, Status: domain.DecisionStatusOpen}, nil
					},
					updateStatusFn: tc.fn,
				}, noopProjectRepo{}),
			}
			tools.RegisterProjectTools(s, svcs)

			result, err := callTool(t, s, "resolve_decision", map[string]any{
				"decision_id": decisionID.String(),
				"outcome":     outcome,
				"rationale":   rationale,
			})
			if tc.wantErr {
				assert.True(t, err != nil || (result != nil && result.IsError))
			} else {
				require.NoError(t, err)
				var d domain.Decision
				require.NoError(t, json.Unmarshal([]byte(mcp.GetTextFromContent(result.Content[0])), &d))
				assert.Equal(t, decisionID, d.ID)
			}
		})
	}
}

// --- Roadmap: get_roadmap ---

func TestGetRoadmap(t *testing.T) {
	projectID := uuid.New()

	tests := []struct {
		name    string
		fn      func(context.Context, uuid.UUID) (*domain.Project, error)
		wantErr bool
	}{
		{
			name: "happy path",
			fn: func(_ context.Context, _ uuid.UUID) (*domain.Project, error) {
				return &domain.Project{ID: projectID, Name: "test-project"}, nil
			},
		},
		{
			name:    "service error",
			fn:      func(_ context.Context, _ uuid.UUID) (*domain.Project, error) { return nil, errors.New("fail") },
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s := server.NewMCPServer("test", "0")
			svcs := tools.Services{
				Roadmap: service.NewRoadmapService(
					&testProjectRepo{getByIDFn: tc.fn},
					noopEpicRepo{},
					noopFeatureRepo{},
					noopTaskRepo{},
				),
			}
			tools.RegisterProjectTools(s, svcs)

			result, err := callTool(t, s, "get_roadmap", map[string]any{
				"project_id": projectID.String(),
			})
			if tc.wantErr {
				assert.True(t, err != nil || (result != nil && result.IsError))
			} else {
				require.NoError(t, err)
				var rv service.RoadmapView
				require.NoError(t, json.Unmarshal([]byte(mcp.GetTextFromContent(result.Content[0])), &rv))
				assert.Equal(t, "test-project", rv.ProjectName)
			}
		})
	}
}
