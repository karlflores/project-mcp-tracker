//go:build integration

package postgres_test

import (
	"context"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/karlf/project-mcp-tracker/internal/domain"
	pg "github.com/karlf/project-mcp-tracker/internal/repository/postgres"
	"github.com/karlf/project-mcp-tracker/migrations"
)

func TestEpicRepo(t *testing.T) {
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
	proj, err := projectRepo.Create(ctx, domain.CreateProjectInput{Name: "Epic Test Project"})
	require.NoError(t, err)

	repo := pg.NewEpicRepo(pool)

	t.Run("Create appends in order", func(t *testing.T) {
		pool.Exec(ctx, `DELETE FROM epics WHERE project_id = $1`, proj.ID)

		e1, err := repo.Create(ctx, proj.ID, domain.CreateEpicInput{Name: "Epic A"})
		require.NoError(t, err)
		assert.Equal(t, 1, e1.OrderIndex)

		e2, err := repo.Create(ctx, proj.ID, domain.CreateEpicInput{Name: "Epic B"})
		require.NoError(t, err)
		assert.Equal(t, 2, e2.OrderIndex)
	})

	t.Run("GetByID not found", func(t *testing.T) {
		_, err := repo.GetByID(ctx, nonExistentUUID())
		require.ErrorIs(t, err, pg.ErrNotFound)
	})

	t.Run("Update", func(t *testing.T) {
		pool.Exec(ctx, `DELETE FROM epics WHERE project_id = $1`, proj.ID)
		e, err := repo.Create(ctx, proj.ID, domain.CreateEpicInput{Name: "Old"})
		require.NoError(t, err)

		updated, err := repo.Update(ctx, e.ID, domain.UpdateEpicInput{Name: "New", Description: "desc"})
		require.NoError(t, err)
		assert.Equal(t, "New", updated.Name)
	})

	t.Run("Delete reorders siblings", func(t *testing.T) {
		pool.Exec(ctx, `DELETE FROM epics WHERE project_id = $1`, proj.ID)

		e1, _ := repo.Create(ctx, proj.ID, domain.CreateEpicInput{Name: "Del A"})
		e2, _ := repo.Create(ctx, proj.ID, domain.CreateEpicInput{Name: "Del B"})
		repo.Create(ctx, proj.ID, domain.CreateEpicInput{Name: "Del C"})

		require.NoError(t, repo.Delete(ctx, e1.ID))

		got, err := repo.GetByID(ctx, e2.ID)
		require.NoError(t, err)
		assert.Equal(t, 1, got.OrderIndex)
	})

	t.Run("Move", func(t *testing.T) {
		pool.Exec(ctx, `DELETE FROM epics WHERE project_id = $1`, proj.ID)

		e1, _ := repo.Create(ctx, proj.ID, domain.CreateEpicInput{Name: "Move A"})
		repo.Create(ctx, proj.ID, domain.CreateEpicInput{Name: "Move B"})
		repo.Create(ctx, proj.ID, domain.CreateEpicInput{Name: "Move C"})

		require.NoError(t, repo.Move(ctx, e1.ID, 3))

		list, err := repo.ListByProject(ctx, proj.ID)
		require.NoError(t, err)
		require.Len(t, list, 3)
		for i, item := range list {
			assert.Equal(t, i+1, item.OrderIndex)
		}
		assert.Equal(t, e1.ID, list[2].ID)
	})

	t.Run("BulkReorder", func(t *testing.T) {
		pool.Exec(ctx, `DELETE FROM epics WHERE project_id = $1`, proj.ID)

		e1, _ := repo.Create(ctx, proj.ID, domain.CreateEpicInput{Name: "Bulk A"})
		e2, _ := repo.Create(ctx, proj.ID, domain.CreateEpicInput{Name: "Bulk B"})
		e3, _ := repo.Create(ctx, proj.ID, domain.CreateEpicInput{Name: "Bulk C"})

		require.NoError(t, repo.BulkReorder(ctx, proj.ID, []uuid.UUID{e3.ID, e1.ID, e2.ID}))

		list, err := repo.ListByProject(ctx, proj.ID)
		require.NoError(t, err)
		assert.Equal(t, e3.ID, list[0].ID)
	})
}
