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

func TestGoalRepo(t *testing.T) {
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
	proj, err := projectRepo.Create(ctx, domain.CreateProjectInput{Name: "Goal Test Project"})
	require.NoError(t, err)

	repo := pg.NewGoalRepo(pool)

	t.Run("Create appends in order", func(t *testing.T) {
		g1, err := repo.Create(ctx, proj.ID, domain.CreateGoalInput{Description: "Goal 1"})
		require.NoError(t, err)
		assert.Equal(t, 1, g1.OrderIndex)

		g2, err := repo.Create(ctx, proj.ID, domain.CreateGoalInput{Description: "Goal 2"})
		require.NoError(t, err)
		assert.Equal(t, 2, g2.OrderIndex)
	})

	t.Run("Create with explicit order shifts siblings", func(t *testing.T) {
		pool.Exec(ctx, `DELETE FROM project_goals WHERE project_id = $1`, proj.ID)

		repo.Create(ctx, proj.ID, domain.CreateGoalInput{Description: "A"})
		repo.Create(ctx, proj.ID, domain.CreateGoalInput{Description: "B"})
		repo.Create(ctx, proj.ID, domain.CreateGoalInput{Description: "C"})

		idx := 2
		g, err := repo.Create(ctx, proj.ID, domain.CreateGoalInput{Description: "Inserted", OrderIndex: &idx})
		require.NoError(t, err)
		assert.Equal(t, 2, g.OrderIndex)

		list, err := repo.ListByProject(ctx, proj.ID)
		require.NoError(t, err)
		for i, item := range list {
			assert.Equal(t, i+1, item.OrderIndex)
		}
	})

	t.Run("GetByID", func(t *testing.T) {
		g, err := repo.Create(ctx, proj.ID, domain.CreateGoalInput{Description: "Fetch me"})
		require.NoError(t, err)

		got, err := repo.GetByID(ctx, g.ID)
		require.NoError(t, err)
		assert.Equal(t, g.ID, got.ID)
	})

	t.Run("GetByID not found", func(t *testing.T) {
		_, err := repo.GetByID(ctx, nonExistentUUID())
		require.ErrorIs(t, err, pg.ErrNotFound)
	})

	t.Run("Update", func(t *testing.T) {
		g, err := repo.Create(ctx, proj.ID, domain.CreateGoalInput{Description: "Original"})
		require.NoError(t, err)

		updated, err := repo.Update(ctx, g.ID, domain.UpdateGoalInput{Description: "Updated"})
		require.NoError(t, err)
		assert.Equal(t, "Updated", updated.Description)
	})

	t.Run("MarkAchieved", func(t *testing.T) {
		g, err := repo.Create(ctx, proj.ID, domain.CreateGoalInput{Description: "Achieve me"})
		require.NoError(t, err)
		assert.False(t, g.Achieved)

		updated, err := repo.MarkAchieved(ctx, g.ID, true)
		require.NoError(t, err)
		assert.True(t, updated.Achieved)
	})

	t.Run("Delete reorders", func(t *testing.T) {
		pool.Exec(ctx, `DELETE FROM project_goals WHERE project_id = $1`, proj.ID)

		g1, _ := repo.Create(ctx, proj.ID, domain.CreateGoalInput{Description: "Del A"})
		g2, _ := repo.Create(ctx, proj.ID, domain.CreateGoalInput{Description: "Del B"})
		repo.Create(ctx, proj.ID, domain.CreateGoalInput{Description: "Del C"})

		// Delete g1, then check g2 moves to 1
		require.NoError(t, repo.Delete(ctx, g1.ID))

		got, err := repo.GetByID(ctx, g2.ID)
		require.NoError(t, err)
		assert.Equal(t, 1, got.OrderIndex)
	})

	t.Run("Move", func(t *testing.T) {
		pool.Exec(ctx, `DELETE FROM project_goals WHERE project_id = $1`, proj.ID)

		g1, _ := repo.Create(ctx, proj.ID, domain.CreateGoalInput{Description: "Move A"})
		repo.Create(ctx, proj.ID, domain.CreateGoalInput{Description: "Move B"})
		repo.Create(ctx, proj.ID, domain.CreateGoalInput{Description: "Move C"})

		// Move g1 to position 3
		require.NoError(t, repo.Move(ctx, g1.ID, 3))

		list, err := repo.ListByProject(ctx, proj.ID)
		require.NoError(t, err)
		require.Len(t, list, 3)
		for i, item := range list {
			assert.Equal(t, i+1, item.OrderIndex)
		}
		assert.Equal(t, g1.ID, list[2].ID)
	})

	t.Run("BulkReorder", func(t *testing.T) {
		pool.Exec(ctx, `DELETE FROM project_goals WHERE project_id = $1`, proj.ID)

		g1, _ := repo.Create(ctx, proj.ID, domain.CreateGoalInput{Description: "Bulk A"})
		g2, _ := repo.Create(ctx, proj.ID, domain.CreateGoalInput{Description: "Bulk B"})
		g3, _ := repo.Create(ctx, proj.ID, domain.CreateGoalInput{Description: "Bulk C"})

		require.NoError(t, repo.BulkReorder(ctx, proj.ID, []uuid.UUID{g3.ID, g1.ID, g2.ID}))

		list, err := repo.ListByProject(ctx, proj.ID)
		require.NoError(t, err)
		assert.Equal(t, g3.ID, list[0].ID)
		assert.Equal(t, g1.ID, list[1].ID)
		assert.Equal(t, g2.ID, list[2].ID)
	})

	t.Run("BulkReorder bad ID", func(t *testing.T) {
		err := repo.BulkReorder(ctx, proj.ID, []uuid.UUID{nonExistentUUID()})
		require.ErrorIs(t, err, pg.ErrNotFound)
	})
}
