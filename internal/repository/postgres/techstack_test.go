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

func TestTechStackRepo(t *testing.T) {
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
	proj, err := projectRepo.Create(ctx, domain.CreateProjectInput{Name: "TechStack Test Project"})
	require.NoError(t, err)

	repo := pg.NewTechStackRepo(pool)

	t.Run("Create and list in order", func(t *testing.T) {
		pool.Exec(ctx, `DELETE FROM tech_stack_entries WHERE project_id = $1`, proj.ID)

		t1, err := repo.Create(ctx, proj.ID, domain.CreateTechStackInput{Concern: "DB", Choice: "Postgres"})
		require.NoError(t, err)
		assert.Equal(t, 1, t1.OrderIndex)

		t2, err := repo.Create(ctx, proj.ID, domain.CreateTechStackInput{Concern: "Lang", Choice: "Go"})
		require.NoError(t, err)
		assert.Equal(t, 2, t2.OrderIndex)

		list, err := repo.ListByProject(ctx, proj.ID)
		require.NoError(t, err)
		require.Len(t, list, 2)
		assert.Equal(t, "DB", list[0].Concern)
	})

	t.Run("GetByID not found", func(t *testing.T) {
		_, err := repo.GetByID(ctx, nonExistentUUID())
		require.ErrorIs(t, err, pg.ErrNotFound)
	})

	t.Run("Update", func(t *testing.T) {
		pool.Exec(ctx, `DELETE FROM tech_stack_entries WHERE project_id = $1`, proj.ID)
		ts, err := repo.Create(ctx, proj.ID, domain.CreateTechStackInput{Concern: "C", Choice: "Old"})
		require.NoError(t, err)

		updated, err := repo.Update(ctx, ts.ID, domain.UpdateTechStackInput{Concern: "C", Choice: "New", Rationale: "Better"})
		require.NoError(t, err)
		assert.Equal(t, "New", updated.Choice)
	})

	t.Run("Delete reorders", func(t *testing.T) {
		pool.Exec(ctx, `DELETE FROM tech_stack_entries WHERE project_id = $1`, proj.ID)

		ts1, _ := repo.Create(ctx, proj.ID, domain.CreateTechStackInput{Concern: "A", Choice: "1"})
		ts2, _ := repo.Create(ctx, proj.ID, domain.CreateTechStackInput{Concern: "B", Choice: "2"})
		repo.Create(ctx, proj.ID, domain.CreateTechStackInput{Concern: "C", Choice: "3"})

		require.NoError(t, repo.Delete(ctx, ts1.ID))

		got, err := repo.GetByID(ctx, ts2.ID)
		require.NoError(t, err)
		assert.Equal(t, 1, got.OrderIndex)
	})

	t.Run("BulkReorder", func(t *testing.T) {
		pool.Exec(ctx, `DELETE FROM tech_stack_entries WHERE project_id = $1`, proj.ID)

		ts1, _ := repo.Create(ctx, proj.ID, domain.CreateTechStackInput{Concern: "X", Choice: "1"})
		ts2, _ := repo.Create(ctx, proj.ID, domain.CreateTechStackInput{Concern: "Y", Choice: "2"})
		ts3, _ := repo.Create(ctx, proj.ID, domain.CreateTechStackInput{Concern: "Z", Choice: "3"})

		require.NoError(t, repo.BulkReorder(ctx, proj.ID, []uuid.UUID{ts3.ID, ts1.ID, ts2.ID}))

		list, err := repo.ListByProject(ctx, proj.ID)
		require.NoError(t, err)
		assert.Equal(t, ts3.ID, list[0].ID)
	})
}
