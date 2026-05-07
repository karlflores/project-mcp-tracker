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

func TestFeatureRepo(t *testing.T) {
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
	proj, err := projectRepo.Create(ctx, domain.CreateProjectInput{Name: "Feature Test Project"})
	require.NoError(t, err)

	repo := pg.NewFeatureRepo(pool)

	t.Run("Create and GetByID", func(t *testing.T) {
		f, err := repo.Create(ctx, proj.ID, domain.CreateFeatureInput{
			Type: domain.FeatureTypeFeature,
			Name: "Login",
		})
		require.NoError(t, err)
		assert.Equal(t, domain.FeatureStatusNotStarted, f.Status)
		assert.Equal(t, 1, f.OrderIndex)

		got, err := repo.GetByID(ctx, f.ID)
		require.NoError(t, err)
		assert.Equal(t, f.ID, got.ID)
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
		status := domain.FeatureStatusNotStarted
		list, err := repo.ListByProject(ctx, proj.ID, nil, &status, nil)
		require.NoError(t, err)
		for _, f := range list {
			assert.Equal(t, domain.FeatureStatusNotStarted, f.Status)
		}
	})

	t.Run("Update", func(t *testing.T) {
		pool.Exec(ctx, `DELETE FROM features WHERE project_id = $1`, proj.ID)
		f, err := repo.Create(ctx, proj.ID, domain.CreateFeatureInput{Type: domain.FeatureTypeFeature, Name: "Old"})
		require.NoError(t, err)

		updated, err := repo.Update(ctx, f.ID, domain.UpdateFeatureInput{
			Type: domain.FeatureTypePhase,
			Name: "New",
		})
		require.NoError(t, err)
		assert.Equal(t, "New", updated.Name)
		assert.Equal(t, domain.FeatureTypePhase, updated.Type)
	})

	t.Run("UpdateStatus", func(t *testing.T) {
		pool.Exec(ctx, `DELETE FROM features WHERE project_id = $1`, proj.ID)
		f, err := repo.Create(ctx, proj.ID, domain.CreateFeatureInput{Type: domain.FeatureTypeFeature, Name: "Status"})
		require.NoError(t, err)

		updated, err := repo.UpdateStatus(ctx, f.ID, domain.FeatureStatusInProgress)
		require.NoError(t, err)
		assert.Equal(t, domain.FeatureStatusInProgress, updated.Status)
	})

	t.Run("UpdateBranch set and clear", func(t *testing.T) {
		pool.Exec(ctx, `DELETE FROM features WHERE project_id = $1`, proj.ID)
		f, err := repo.Create(ctx, proj.ID, domain.CreateFeatureInput{Type: domain.FeatureTypeFeature, Name: "Branch"})
		require.NoError(t, err)

		branch := "feature/login"
		base := "main"
		updated, err := repo.UpdateBranch(ctx, f.ID, &branch, &base)
		require.NoError(t, err)
		require.NotNil(t, updated.BranchName)
		assert.Equal(t, branch, *updated.BranchName)

		cleared, err := repo.UpdateBranch(ctx, f.ID, nil, nil)
		require.NoError(t, err)
		assert.Nil(t, cleared.BranchName)
	})

	t.Run("UpdateCommit", func(t *testing.T) {
		pool.Exec(ctx, `DELETE FROM features WHERE project_id = $1`, proj.ID)
		f, err := repo.Create(ctx, proj.ID, domain.CreateFeatureInput{Type: domain.FeatureTypeFeature, Name: "Commit"})
		require.NoError(t, err)

		updated, err := repo.UpdateCommit(ctx, f.ID, "abc123")
		require.NoError(t, err)
		require.NotNil(t, updated.CommitHash)
		assert.Equal(t, "abc123", *updated.CommitHash)
	})

	t.Run("Delete reorders", func(t *testing.T) {
		pool.Exec(ctx, `DELETE FROM features WHERE project_id = $1`, proj.ID)

		f1, _ := repo.Create(ctx, proj.ID, domain.CreateFeatureInput{Type: domain.FeatureTypeFeature, Name: "Del A"})
		f2, _ := repo.Create(ctx, proj.ID, domain.CreateFeatureInput{Type: domain.FeatureTypeFeature, Name: "Del B"})
		repo.Create(ctx, proj.ID, domain.CreateFeatureInput{Type: domain.FeatureTypeFeature, Name: "Del C"})

		require.NoError(t, repo.Delete(ctx, f1.ID))

		got, err := repo.GetByID(ctx, f2.ID)
		require.NoError(t, err)
		assert.Equal(t, 1, got.OrderIndex)
	})

	t.Run("Move", func(t *testing.T) {
		pool.Exec(ctx, `DELETE FROM features WHERE project_id = $1`, proj.ID)

		f1, _ := repo.Create(ctx, proj.ID, domain.CreateFeatureInput{Type: domain.FeatureTypeFeature, Name: "Move A"})
		repo.Create(ctx, proj.ID, domain.CreateFeatureInput{Type: domain.FeatureTypeFeature, Name: "Move B"})
		repo.Create(ctx, proj.ID, domain.CreateFeatureInput{Type: domain.FeatureTypeFeature, Name: "Move C"})

		require.NoError(t, repo.Move(ctx, f1.ID, proj.ID, 3))

		list, err := repo.ListByProject(ctx, proj.ID, nil, nil, nil)
		require.NoError(t, err)
		require.Len(t, list, 3)
		for i, item := range list {
			assert.Equal(t, i+1, item.OrderIndex)
		}
		assert.Equal(t, f1.ID, list[2].ID)
	})

	t.Run("BulkReorder", func(t *testing.T) {
		pool.Exec(ctx, `DELETE FROM features WHERE project_id = $1`, proj.ID)

		f1, _ := repo.Create(ctx, proj.ID, domain.CreateFeatureInput{Type: domain.FeatureTypeFeature, Name: "Bulk A"})
		f2, _ := repo.Create(ctx, proj.ID, domain.CreateFeatureInput{Type: domain.FeatureTypeFeature, Name: "Bulk B"})
		f3, _ := repo.Create(ctx, proj.ID, domain.CreateFeatureInput{Type: domain.FeatureTypeFeature, Name: "Bulk C"})

		require.NoError(t, repo.BulkReorder(ctx, proj.ID, []uuid.UUID{f3.ID, f1.ID, f2.ID}))

		list, err := repo.ListByProject(ctx, proj.ID, nil, nil, nil)
		require.NoError(t, err)
		assert.Equal(t, f3.ID, list[0].ID)
	})
}
