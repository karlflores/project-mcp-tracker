package mcp

import (
	"context"
	"fmt"
	"os"

	"github.com/mark3labs/mcp-go/server"

	"github.com/karlf/project-mcp-tracker/internal/service"
	"github.com/karlf/project-mcp-tracker/mcp/tools"
)

// Services holds all service pointers needed by the MCP tool layer.
type Services struct {
	Project    *service.ProjectService
	Goal       *service.GoalService
	TechStack  *service.TechStackService
	Decision   *service.DecisionService
	Epic       *service.EpicService
	Feature    *service.FeatureService
	Task       *service.TaskService
	UserStory  *service.UserStoryService
	Backlog    *service.BacklogService
	Document   *service.DocumentService
	Roadmap    *service.RoadmapService
	Export     *service.ExportService
	Git        *service.GitService
	Dependency *service.DependencyService
	Gap        *service.GapService
}

// NewMCPServer initialises the MCP server, registers all tools, and returns it.
func NewMCPServer(svcs *Services) *server.MCPServer {
	s := server.NewMCPServer("project-mcp-tracker", "1.0.0")

	ts := tools.Services{
		Project:    svcs.Project,
		Goal:       svcs.Goal,
		TechStack:  svcs.TechStack,
		Decision:   svcs.Decision,
		Epic:       svcs.Epic,
		Feature:    svcs.Feature,
		Task:       svcs.Task,
		UserStory:  svcs.UserStory,
		Backlog:    svcs.Backlog,
		Document:   svcs.Document,
		Roadmap:    svcs.Roadmap,
		Export:     svcs.Export,
		Git:        svcs.Git,
		Dependency: svcs.Dependency,
		Gap:        svcs.Gap,
	}

	tools.RegisterProjectTools(s, ts)
	tools.RegisterFeatureTools(s, ts)
	tools.RegisterTaskTools(s, ts)
	tools.RegisterUserStoryTools(s, ts)
	tools.RegisterBacklogTools(s, ts)
	tools.RegisterDocumentTools(s, ts)
	tools.RegisterExportTools(s, ts)
	tools.RegisterDependencyTools(s, ts)
	tools.RegisterGapTools(s, ts)
	tools.RegisterScaffoldTools(s, ts)
	tools.RegisterContextTools(s, ts)
	tools.RegisterWorkflowTools(s, ts)

	return s
}

// StartMCPServer starts the MCP server using the transport configured by
// MCP_TRANSPORT env var (stdio | sse | streamable-http). addr is used only for
// HTTP-based transports. baseURL must be set for SSE so clients receive a
// fully-qualified message endpoint URL (e.g. "http://localhost:8081").
func StartMCPServer(ctx context.Context, mcpSrv *server.MCPServer, addr, baseURL string) error {
	transport := os.Getenv("MCP_TRANSPORT")
	if transport == "" {
		transport = "sse"
	}

	switch transport {
	case "stdio":
		return server.ServeStdio(mcpSrv)
	case "streamable-http":
		httpSrv := server.NewStreamableHTTPServer(mcpSrv)
		return runHTTPTransport(ctx, httpSrv, addr, "mcp/streamable-http")
	default: // sse
		var opts []server.SSEOption
		if baseURL != "" {
			opts = append(opts, server.WithBaseURL(baseURL))
		}
		sseSrv := server.NewSSEServer(mcpSrv, opts...)
		return runHTTPTransport(ctx, sseSrv, addr, "mcp/sse")
	}
}

type httpTransport interface {
	Start(addr string) error
	Shutdown(ctx context.Context) error
}

func runHTTPTransport(ctx context.Context, t httpTransport, addr, label string) error {
	errCh := make(chan error, 1)
	go func() {
		if err := t.Start(addr); err != nil {
			errCh <- err
		}
		close(errCh)
	}()
	select {
	case <-ctx.Done():
		return t.Shutdown(context.Background())
	case err := <-errCh:
		if err != nil {
			return fmt.Errorf("%s: %w", label, err)
		}
		return nil
	}
}
