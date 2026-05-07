//go:build integration

package postgres_test

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/karlf/project-mcp-tracker/internal/domain"
	pg "github.com/karlf/project-mcp-tracker/internal/repository/postgres"
	"github.com/karlf/project-mcp-tracker/migrations"
)

func TestBacklogRepo(t *testing.T) {
	dbURL := os.Getenv("TEST_DB_URL")
	if dbURL == "" {
		t.Skip("TEST_DB_URL not set")
	}

	ctx := context.Background()
	pool, err := pg.NewPool(ctx, dbURL)
	require.NoError(t, err)
	defer pool.Close()

	require.NoError(t, pg.RunMigrations(dbURL, migrations.FS))

	t.Cleanup(func() {
		pool.Exec(ctx, `TRUNCATE projects CASCADE`)
	})

	projectRepo := pg.NewProjectRepo(pool)
	proj, err := projectRepo.Create(ctx, domain.CreateProjectInput{Name: "Backlog Test Project"})
	require.NoError(t, err)

	repo := pg.NewBacklogRepo(pool)

	t.Run("Create and GetByID", func(t *testing.T) {
		b, err := repo.Create(ctx, proj.ID, domain.CreateBacklogInput{
			Title:    "Fix the bug",
			Type:     domain.BacklogTypeBug,
			Priority: domain.PriorityHigh,
		})
		require.NoError(t, err)
		assert.Equal(t, domain.BacklogStatusOpen, b.Status)
		assert.Equal(t, domain.BacklogTypeBug, b.Type)
		assert.Equal(t, domain.PriorityHigh, b.Priority)

		got, err := repo.GetByID(ctx, b.ID)
		require.NoError(t, err)
		assert.Equal(t, b.ID, got.ID)
	})

	t.Run("GetByID not found", func(t *testing.T) {
		_, err := repo.GetByID(ctx, nonExistentUUID())
		require.ErrorIs(t, err, pg.ErrNotFound)
	})

	t.Run("ListByProject without filters", func(t *testing.T) {
		list, err := repo.ListByProject(ctx, proj.ID, nil, nil, nil)
		require.NoError(t, err)
		assert.NotEmpty(t, list)
	})

	t.Run("ListByProject with status filter", func(t *testing.T) {
		status := domain.BacklogStatusOpen
		list, err := repo.ListByProject(ctx, proj.ID, &status, nil, nil)
		require.NoError(t, err)
		for _, b := range list {
			assert.Equal(t, domain.BacklogStatusOpen, b.Status)
		}
	})

	t.Run("ListByProject with type filter", func(t *testing.T) {
		btype := domain.BacklogTypeBug
		list, err := repo.ListByProject(ctx, proj.ID, nil, &btype, nil)
		require.NoError(t, err)
		for _, b := range list {
			assert.Equal(t, domain.BacklogTypeBug, b.Type)
		}
	})

	t.Run("Update", func(t *testing.T) {
		b, err := repo.Create(ctx, proj.ID, domain.CreateBacklogInput{Title: "Old", Type: domain.BacklogTypeFeature, Priority: domain.PriorityLow})
		require.NoError(t, err)

		updated, err := repo.Update(ctx, b.ID, domain.UpdateBacklogInput{
			Title:    "New",
			Type:     domain.BacklogTypeImprovement,
			Priority: domain.PriorityCritical,
		})
		require.NoError(t, err)
		assert.Equal(t, "New", updated.Title)
		assert.Equal(t, domain.PriorityCritical, updated.Priority)
	})

	t.Run("UpdateStatus", func(t *testing.T) {
		b, err := repo.Create(ctx, proj.ID, domain.CreateBacklogInput{Title: "Status test", Type: domain.BacklogTypeBug, Priority: domain.PriorityMedium})
		require.NoError(t, err)

		updated, err := repo.UpdateStatus(ctx, b.ID, domain.BacklogStatusResolved)
		require.NoError(t, err)
		assert.Equal(t, domain.BacklogStatusResolved, updated.Status)
	})

	t.Run("Delete", func(t *testing.T) {
		b, err := repo.Create(ctx, proj.ID, domain.CreateBacklogInput{Title: "Delete me", Type: domain.BacklogTypeQuestion, Priority: domain.PriorityLow})
		require.NoError(t, err)

		require.NoError(t, repo.Delete(ctx, b.ID))
		_, err = repo.GetByID(ctx, b.ID)
		require.ErrorIs(t, err, pg.ErrNotFound)
	})

	t.Run("Delete not found", func(t *testing.T) {
		err := repo.Delete(ctx, nonExistentUUID())
		require.ErrorIs(t, err, pg.ErrNotFound)
	})
}
