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

func TestTaskRepo(t *testing.T) {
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
	proj, err := projectRepo.Create(ctx, domain.CreateProjectInput{Name: "Task Test Project"})
	require.NoError(t, err)

	featureRepo := pg.NewFeatureRepo(pool)
	feature, err := featureRepo.Create(ctx, proj.ID, domain.CreateFeatureInput{
		Type: domain.FeatureTypeFeature,
		Name: "Feature for tasks",
	})
	require.NoError(t, err)

	repo := pg.NewTaskRepo(pool)

	t.Run("Create appends in order", func(t *testing.T) {
		pool.Exec(ctx, `DELETE FROM tasks WHERE feature_id = $1`, feature.ID)

		t1, err := repo.Create(ctx, feature.ID, domain.CreateTaskInput{Name: "Task A"})
		require.NoError(t, err)
		assert.Equal(t, 1, t1.OrderIndex)

		t2, err := repo.Create(ctx, feature.ID, domain.CreateTaskInput{Name: "Task B"})
		require.NoError(t, err)
		assert.Equal(t, 2, t2.OrderIndex)
	})

	t.Run("GetByID not found", func(t *testing.T) {
		_, err := repo.GetByID(ctx, nonExistentUUID())
		require.ErrorIs(t, err, pg.ErrNotFound)
	})

	t.Run("ListByFeature", func(t *testing.T) {
		list, err := repo.ListByFeature(ctx, feature.ID)
		require.NoError(t, err)
		assert.NotEmpty(t, list)
	})

	t.Run("Update", func(t *testing.T) {
		pool.Exec(ctx, `DELETE FROM tasks WHERE feature_id = $1`, feature.ID)
		task, err := repo.Create(ctx, feature.ID, domain.CreateTaskInput{Name: "Old"})
		require.NoError(t, err)

		updated, err := repo.Update(ctx, task.ID, domain.UpdateTaskInput{Name: "New", Description: "desc"})
		require.NoError(t, err)
		assert.Equal(t, "New", updated.Name)
	})

	t.Run("UpdateStatus", func(t *testing.T) {
		pool.Exec(ctx, `DELETE FROM tasks WHERE feature_id = $1`, feature.ID)
		task, err := repo.Create(ctx, feature.ID, domain.CreateTaskInput{Name: "Status"})
		require.NoError(t, err)

		updated, err := repo.UpdateStatus(ctx, task.ID, domain.TaskStatusCompleted)
		require.NoError(t, err)
		assert.Equal(t, domain.TaskStatusCompleted, updated.Status)
	})

	t.Run("Delete reorders", func(t *testing.T) {
		pool.Exec(ctx, `DELETE FROM tasks WHERE feature_id = $1`, feature.ID)

		t1, _ := repo.Create(ctx, feature.ID, domain.CreateTaskInput{Name: "Del A"})
		t2, _ := repo.Create(ctx, feature.ID, domain.CreateTaskInput{Name: "Del B"})
		repo.Create(ctx, feature.ID, domain.CreateTaskInput{Name: "Del C"})

		require.NoError(t, repo.Delete(ctx, t1.ID))

		got, err := repo.GetByID(ctx, t2.ID)
		require.NoError(t, err)
		assert.Equal(t, 1, got.OrderIndex)
	})

	t.Run("Move", func(t *testing.T) {
		pool.Exec(ctx, `DELETE FROM tasks WHERE feature_id = $1`, feature.ID)

		t1, _ := repo.Create(ctx, feature.ID, domain.CreateTaskInput{Name: "Move A"})
		repo.Create(ctx, feature.ID, domain.CreateTaskInput{Name: "Move B"})
		repo.Create(ctx, feature.ID, domain.CreateTaskInput{Name: "Move C"})

		require.NoError(t, repo.Move(ctx, t1.ID, feature.ID, 3))

		list, err := repo.ListByFeature(ctx, feature.ID)
		require.NoError(t, err)
		require.Len(t, list, 3)
		for i, item := range list {
			assert.Equal(t, i+1, item.OrderIndex)
		}
		assert.Equal(t, t1.ID, list[2].ID)
	})

	t.Run("BulkReorder", func(t *testing.T) {
		pool.Exec(ctx, `DELETE FROM tasks WHERE feature_id = $1`, feature.ID)

		t1, _ := repo.Create(ctx, feature.ID, domain.CreateTaskInput{Name: "Bulk A"})
		t2, _ := repo.Create(ctx, feature.ID, domain.CreateTaskInput{Name: "Bulk B"})
		t3, _ := repo.Create(ctx, feature.ID, domain.CreateTaskInput{Name: "Bulk C"})

		require.NoError(t, repo.BulkReorder(ctx, feature.ID, []uuid.UUID{t3.ID, t1.ID, t2.ID}))

		list, err := repo.ListByFeature(ctx, feature.ID)
		require.NoError(t, err)
		assert.Equal(t, t3.ID, list[0].ID)
	})

	t.Run("BulkReorder bad ID", func(t *testing.T) {
		err := repo.BulkReorder(ctx, feature.ID, []uuid.UUID{nonExistentUUID()})
		require.ErrorIs(t, err, pg.ErrNotFound)
	})
}
