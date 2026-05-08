package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"golang.org/x/sync/errgroup"

	"strings"

	"github.com/karlf/project-mcp-tracker/internal/api"
	"github.com/karlf/project-mcp-tracker/internal/config"
	"github.com/karlf/project-mcp-tracker/internal/realtime"
	pgstore "github.com/karlf/project-mcp-tracker/internal/repository/postgres"
	"github.com/karlf/project-mcp-tracker/internal/service"
	mcpserver "github.com/karlf/project-mcp-tracker/mcp"
	"github.com/karlf/project-mcp-tracker/migrations"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "api: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("config: %w", err)
	}

	slog.SetDefault(newLogger(cfg))

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	if cfg.AutoMigrate {
		slog.Info("running migrations")
		if err := pgstore.RunMigrations(cfg.DBURL, migrations.FS); err != nil {
			return fmt.Errorf("migrations: %w", err)
		}
		slog.Info("migrations complete")
	}

	pool, err := pgstore.NewPool(ctx, cfg.DBURL)
	if err != nil {
		return fmt.Errorf("database: %w", err)
	}
	defer pool.Close()
	slog.Info("database connected")

	// --- Repositories ---
	projectRepo := pgstore.NewProjectRepo(pool)
	goalRepo := pgstore.NewGoalRepo(pool)
	techRepo := pgstore.NewTechStackRepo(pool)
	decisionRepo := pgstore.NewDecisionRepo(pool)
	epicRepo := pgstore.NewEpicRepo(pool)
	featureRepo := pgstore.NewFeatureRepo(pool)
	taskRepo := pgstore.NewTaskRepo(pool)
	backlogRepo := pgstore.NewBacklogRepo(pool)
	userStoryRepo := pgstore.NewUserStoryRepo(pool)
	documentRepo := pgstore.NewDocumentRepo(pool)

	// --- Services ---
	projectSvc := service.NewProjectService(projectRepo)
	goalSvc := service.NewGoalService(goalRepo, projectRepo)
	techSvc := service.NewTechStackService(techRepo, projectRepo)
	decisionSvc := service.NewDecisionService(decisionRepo, projectRepo)
	epicSvc := service.NewEpicService(epicRepo, projectRepo)
	featureSvc := service.NewFeatureService(featureRepo, projectRepo, epicRepo)
	taskSvc := service.NewTaskService(taskRepo, featureRepo)
	backlogSvc := service.NewBacklogService(backlogRepo, featureRepo, projectRepo)
	userStorySvc := service.NewUserStoryService(userStoryRepo, featureRepo)
	documentSvc := service.NewDocumentService(documentRepo, projectRepo)
	roadmapSvc := service.NewRoadmapService(projectRepo, epicRepo, featureRepo, taskRepo)
	exportSvc := service.NewExportService(projectRepo, goalRepo, techRepo, decisionRepo, epicRepo, featureRepo, taskRepo, userStoryRepo, documentRepo)
	gitSvc := service.NewGitService(featureRepo, projectRepo)
	featureDepRepo := pgstore.NewFeatureDependencyRepo(pool)
	taskDepRepo := pgstore.NewTaskDependencyRepo(pool)
	dependencySvc := service.NewDependencyService(featureDepRepo, taskDepRepo, featureRepo)
	gapRepo := pgstore.NewGapRepo(pool)
	gapSvc := service.NewGapService(gapRepo, projectRepo)

	// --- MCP server ---
	mcpSvcs := &mcpserver.Services{
		Project:    projectSvc,
		Goal:       goalSvc,
		TechStack:  techSvc,
		Decision:   decisionSvc,
		Epic:       epicSvc,
		Feature:    featureSvc,
		Task:       taskSvc,
		UserStory:  userStorySvc,
		Backlog:    backlogSvc,
		Document:   documentSvc,
		Roadmap:    roadmapSvc,
		Export:     exportSvc,
		Git:        gitSvc,
		Dependency: dependencySvc,
		Gap:        gapSvc,
	}
	mcpSrv := mcpserver.NewMCPServer(mcpSvcs)

	// --- HTTP router ---
	corsOrigins := strings.Split(cfg.CORSAllowedOrigins, ",")
	apiSvcs := api.Services{
		Project:    projectSvc,
		Goal:       goalSvc,
		TechStack:  techSvc,
		Decision:   decisionSvc,
		Epic:       epicSvc,
		Feature:    featureSvc,
		Task:       taskSvc,
		UserStory:  userStorySvc,
		Backlog:    backlogSvc,
		Document:   documentSvc,
		Roadmap:    roadmapSvc,
		Export:     exportSvc,
		Dependency: dependencySvc,
		Gap:        gapSvc,
	}
	apiRepos := api.Repos{
		Feature: featureRepo,
	}
	chiRouter := api.NewRouter(apiSvcs, apiRepos, corsOrigins, slog.Default())

	// --- Real-time hub + notifier ---
	hub := realtime.NewHub()
	notifier := realtime.NewNotifier(cfg.DBURL, hub)
	wsHandler := realtime.NewWebSocketHandler(hub)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", handleHealth(pool))
	mux.Handle("GET /api/v1/ws", wsHandler)
	mux.Handle("/api/", chiRouter)
	if cfg.WebDistDir != "" {
		slog.Info("serving frontend", "dir", cfg.WebDistDir)
		mux.Handle("/", spaHandler(cfg.WebDistDir))
	}

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Port),
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	slog.Info("server starting", "addr", srv.Addr, "env", cfg.Env)
	slog.Info("api docs", "url", fmt.Sprintf("http://localhost:%d/docs/", cfg.Port))
	slog.Info("mcp server starting", "port", cfg.MCPPort, "transport", cfg.MCPTransport)

	eg, egCtx := errgroup.WithContext(ctx)

	// Start real-time hub.
	eg.Go(func() error {
		hub.Run(egCtx)
		return nil
	})

	// Start Postgres LISTEN notifier.
	eg.Go(func() error {
		if err := notifier.Run(egCtx); err != nil {
			return fmt.Errorf("realtime notifier: %w", err)
		}
		return nil
	})

	// Start HTTP server.
	eg.Go(func() error {
		errCh := make(chan error, 1)
		go func() {
			if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
				errCh <- err
			}
			close(errCh)
		}()
		select {
		case <-egCtx.Done():
			shutCtx, shutCancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer shutCancel()
			if err := srv.Shutdown(shutCtx); err != nil {
				return fmt.Errorf("http server shutdown: %w", err)
			}
			slog.Info("http server stopped")
			return nil
		case err := <-errCh:
			return fmt.Errorf("http server: %w", err)
		}
	})

	// Start MCP server.
	eg.Go(func() error {
		mcpAddr := fmt.Sprintf(":%d", cfg.MCPPort)
		mcpBaseURL := cfg.MCPBaseURL
		if mcpBaseURL == "" {
			mcpBaseURL = fmt.Sprintf("http://localhost:%d", cfg.MCPPort)
		}
		if err := mcpserver.StartMCPServer(egCtx, mcpSrv, mcpAddr, mcpBaseURL); err != nil {
			return fmt.Errorf("mcp server: %w", err)
		}
		return nil
	})

	if err := eg.Wait(); err != nil {
		return err
	}

	slog.Info("server stopped")
	return nil
}

type pinger interface {
	Ping(context.Context) error
}

func handleHealth(db pinger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := db.Ping(r.Context()); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			fmt.Fprint(w, `{"status":"error","db":"unreachable"}`)
			return
		}
		fmt.Fprint(w, `{"status":"ok","db":"ok"}`)
	}
}

// spaHandler serves a React SPA: static files for known paths, index.html for all others.
func spaHandler(distDir string) http.Handler {
	fileServer := http.FileServer(http.Dir(distDir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := distDir + r.URL.Path
		_, err := os.Stat(path)
		if errors.Is(err, fs.ErrNotExist) {
			http.ServeFile(w, r, distDir+"/index.html")
			return
		}
		fileServer.ServeHTTP(w, r)
	})
}

func newLogger(cfg config.Config) *slog.Logger {
	var level slog.Level
	if err := level.UnmarshalText([]byte(cfg.LogLevel)); err != nil {
		level = slog.LevelInfo
	}
	opts := &slog.HandlerOptions{Level: level}
	if cfg.Env == "development" {
		return slog.New(slog.NewTextHandler(os.Stdout, opts))
	}
	return slog.New(slog.NewJSONHandler(os.Stdout, opts))
}
