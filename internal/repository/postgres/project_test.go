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

func TestProjectRepo(t *testing.T) {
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

	repo := pg.NewProjectRepo(pool)

	t.Run("Create and GetByID", func(t *testing.T) {
		input := domain.CreateProjectInput{
			Name:          "Test Project",
			Description:   "A test",
			DefaultBranch: "main",
		}
		p, err := repo.Create(ctx, input)
		require.NoError(t, err)
		assert.NotEmpty(t, p.ID)
		assert.Equal(t, input.Name, p.Name)
		assert.Equal(t, domain.ProjectStatusPlanning, p.Status)

		got, err := repo.GetByID(ctx, p.ID)
		require.NoError(t, err)
		assert.Equal(t, p.ID, got.ID)
	})

	t.Run("GetByID not found", func(t *testing.T) {
		_, err := repo.GetByID(ctx, nonExistentUUID())
		require.ErrorIs(t, err, pg.ErrNotFound)
	})

	t.Run("List without filter", func(t *testing.T) {
		list, err := repo.List(ctx, nil)
		require.NoError(t, err)
		assert.NotEmpty(t, list)
	})

	t.Run("List with status filter", func(t *testing.T) {
		status := domain.ProjectStatusPlanning
		list, err := repo.List(ctx, &status)
		require.NoError(t, err)
		for _, p := range list {
			assert.Equal(t, domain.ProjectStatusPlanning, p.Status)
		}
	})

	t.Run("Update", func(t *testing.T) {
		p, err := repo.Create(ctx, domain.CreateProjectInput{Name: "Update Me"})
		require.NoError(t, err)

		updated, err := repo.Update(ctx, p.ID, domain.UpdateProjectInput{
			Name:          "Updated Name",
			Status:        domain.ProjectStatusActive,
			DefaultBranch: "main",
		})
		require.NoError(t, err)
		assert.Equal(t, "Updated Name", updated.Name)
		assert.Equal(t, domain.ProjectStatusActive, updated.Status)
	})

	t.Run("UpdateStatus", func(t *testing.T) {
		p, err := repo.Create(ctx, domain.CreateProjectInput{Name: "Status Test"})
		require.NoError(t, err)

		updated, err := repo.UpdateStatus(ctx, p.ID, domain.ProjectStatusOnHold)
		require.NoError(t, err)
		assert.Equal(t, domain.ProjectStatusOnHold, updated.Status)
	})

	t.Run("UpdateWorkingBranch set and clear", func(t *testing.T) {
		p, err := repo.Create(ctx, domain.CreateProjectInput{Name: "Branch Test"})
		require.NoError(t, err)

		branch := "feature/xyz"
		updated, err := repo.UpdateWorkingBranch(ctx, p.ID, &branch)
		require.NoError(t, err)
		require.NotNil(t, updated.WorkingBranch)
		assert.Equal(t, branch, *updated.WorkingBranch)

		cleared, err := repo.UpdateWorkingBranch(ctx, p.ID, nil)
		require.NoError(t, err)
		assert.Nil(t, cleared.WorkingBranch)
	})

	t.Run("Delete", func(t *testing.T) {
		p, err := repo.Create(ctx, domain.CreateProjectInput{Name: "Delete Me"})
		require.NoError(t, err)

		require.NoError(t, repo.Delete(ctx, p.ID))
		_, err = repo.GetByID(ctx, p.ID)
		require.ErrorIs(t, err, pg.ErrNotFound)
	})

	t.Run("Delete not found", func(t *testing.T) {
		err := repo.Delete(ctx, nonExistentUUID())
		require.ErrorIs(t, err, pg.ErrNotFound)
	})
}
