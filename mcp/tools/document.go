package tools

import (
	"context"
	"fmt"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"

	"github.com/karlf/project-mcp-tracker/internal/domain"
)

// RegisterDocumentTools registers document-related MCP tools.
func RegisterDocumentTools(s *server.MCPServer, svcs Services) {
	// list_documents
	s.AddTool(
		mcp.NewTool("list_documents",
			mcp.WithDescription("List documents for a project, filterable by type and tag"),
			mcp.WithString("project_id",
				mcp.Required(),
				mcp.Description("Project UUID"),
			),
			mcp.WithString("type",
				mcp.Description("Filter by type (coding_style|architecture|paradigm|pattern|general)"),
			),
			mcp.WithString("tag",
				mcp.Description("Filter by tag label"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			projectID, err := getUUID(req, "project_id")
			if err != nil {
				return nil, fmt.Errorf("tool/list_documents: %w", err)
			}
			var typePtr *domain.DocumentType
			if t := getString(req, "type"); t != "" {
				dt := domain.DocumentType(t)
				typePtr = &dt
			}
			tagPtr := getOptionalString(req, "tag")
			docs, err := svcs.Document.ListByProject(ctx, projectID, typePtr, tagPtr, 200, 0)
			if err != nil {
				return nil, fmt.Errorf("tool/list_documents: %w", err)
			}
			return resultJSON(docs)
		},
	)

	// get_document
	s.AddTool(
		mcp.NewTool("get_document",
			mcp.WithDescription("Get the full content of a document by ID"),
			mcp.WithString("document_id",
				mcp.Required(),
				mcp.Description("Document UUID"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			id, err := getUUID(req, "document_id")
			if err != nil {
				return nil, fmt.Errorf("tool/get_document: %w", err)
			}
			doc, err := svcs.Document.GetByID(ctx, id)
			if err != nil {
				return nil, fmt.Errorf("tool/get_document: %w", err)
			}
			return resultJSON(doc)
		},
	)

	// search_documents
	s.AddTool(
		mcp.NewTool("search_documents",
			mcp.WithDescription("Full-text search across document content for a project"),
			mcp.WithString("project_id",
				mcp.Required(),
				mcp.Description("Project UUID"),
			),
			mcp.WithString("query",
				mcp.Required(),
				mcp.Description("Search query string"),
			),
		),
		func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			projectID, err := getUUID(req, "project_id")
			if err != nil {
				return nil, fmt.Errorf("tool/search_documents: %w", err)
			}
			query := getString(req, "query")
			docs, err := svcs.Document.Search(ctx, projectID, query)
			if err != nil {
				return nil, fmt.Errorf("tool/search_documents: %w", err)
			}
			return resultJSON(docs)
		},
	)
}
