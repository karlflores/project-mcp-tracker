package tools

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// RegisterExportTools registers the export_project MCP tool.
func RegisterExportTools(s *server.MCPServer, svcs Services) {
	// export_project
	s.AddTool(
		mcp.NewTool("export_project",
			mcp.WithDescription("Export the full project as a Markdown string"),
			mcp.WithString("project_id",
				mcp.Required(),
				mcp.Description("Project UUID"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := getUUID(req, "project_id")
			if err != nil {
				return nil, fmt.Errorf("tool/export_project: %w", err)
			}
			markdown, err := svcs.Export.ExportProject(ctx, id)
			if err != nil {
				return nil, fmt.Errorf("tool/export_project: %w", err)
			}
			return mcp.NewToolResultText(markdown), nil
		},
	)
}
