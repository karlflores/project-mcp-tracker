package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/google/uuid"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

const contextFileName = ".mcp-tracker.json"

// projectContextFile is the schema written to / read from .mcp-tracker.json.
type projectContextFile struct {
	ProjectID string `json:"project_id"`
	Server    string `json:"server,omitempty"`
}

// RegisterContextTools registers init_project_context and get_project_context.
func RegisterContextTools(s *server.MCPServer, svcs Services) {
	// init_project_context
	s.AddTool(
		mcp.NewTool("init_project_context",
			mcp.WithDescription(
				"Write a .mcp-tracker.json file to a repository directory, linking it to a project ID. "+
					"Call this once after creating or identifying a project so that get_project_context can "+
					"resolve the project at the start of every future session without searching.",
			),
			mcp.WithString("project_id",
				mcp.Required(),
				mcp.Description("Project UUID to link to this directory"),
			),
			mcp.WithString("path",
				mcp.Required(),
				mcp.Description("Absolute path to the repository root where .mcp-tracker.json should be written"),
			),
			mcp.WithString("server",
				mcp.Description("MCP server base URL to store in the file (e.g. http://localhost:8081). Optional — useful when multiple tracker instances are running."),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := getUUID(req, "project_id")
			if err != nil {
				return nil, fmt.Errorf("tool/init_project_context: %w", err)
			}
			dir := getString(req, "path")
			if dir == "" {
				return nil, fmt.Errorf("tool/init_project_context: path is required")
			}

			// Validate the project exists before writing the file.
			if _, err := svcs.Project.GetByID(ctx, id); err != nil {
				return nil, fmt.Errorf("tool/init_project_context: %w", err)
			}

			pc := projectContextFile{
				ProjectID: id.String(),
				Server:    getString(req, "server"),
			}

			b, err := json.MarshalIndent(pc, "", "  ")
			if err != nil {
				return nil, fmt.Errorf("tool/init_project_context: marshal: %w", err)
			}
			b = append(b, '\n')

			dest := filepath.Join(dir, contextFileName)
			if err := os.WriteFile(dest, b, 0o644); err != nil {
				return nil, fmt.Errorf("tool/init_project_context: write %s: %w", dest, err)
			}

			return resultJSON(map[string]string{
				"written":    dest,
				"project_id": id.String(),
			})
		},
	)

	// get_project_context
	s.AddTool(
		mcp.NewTool("get_project_context",
			mcp.WithDescription(
				"Read .mcp-tracker.json from a repository directory and return the linked project. "+
					"Call this at the start of every session to resolve the project ID for this repository "+
					"before calling any other project tools. Returns an error with instructions if the file does not exist.",
			),
			mcp.WithString("path",
				mcp.Required(),
				mcp.Description("Absolute path to the repository root containing .mcp-tracker.json"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			dir := getString(req, "path")
			if dir == "" {
				return nil, fmt.Errorf("tool/get_project_context: path is required")
			}

			src := filepath.Join(dir, contextFileName)
			b, err := os.ReadFile(src)
			if err != nil {
				if os.IsNotExist(err) {
					return nil, fmt.Errorf(
						"tool/get_project_context: %s not found in %s — "+
							"create a project with create_project or scaffold_project, "+
							"then call init_project_context to link it to this directory",
						contextFileName, dir,
					)
				}
				return nil, fmt.Errorf("tool/get_project_context: read %s: %w", src, err)
			}

			var pc projectContextFile
			if err := json.Unmarshal(b, &pc); err != nil {
				return nil, fmt.Errorf("tool/get_project_context: parse %s: %w", src, err)
			}

			id, err := uuid.Parse(pc.ProjectID)
			if err != nil {
				return nil, fmt.Errorf("tool/get_project_context: invalid project_id in %s: %w", src, err)
			}

			project, err := svcs.Project.GetByID(ctx, id)
			if err != nil {
				return nil, fmt.Errorf("tool/get_project_context: %w", err)
			}

			return resultJSON(struct {
				Context projectContextFile `json:"context"`
				Project any                `json:"project"`
			}{pc, project})
		},
	)
}
