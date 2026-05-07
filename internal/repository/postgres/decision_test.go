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

func TestDecisionRepo(t *testing.T) {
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
	proj, err := projectRepo.Create(ctx, domain.CreateProjectInput{Name: "Decision Test Project"})
	require.NoError(t, err)

	repo := pg.NewDecisionRepo(pool)

	t.Run("Create and GetByID", func(t *testing.T) {
		d, err := repo.Create(ctx, proj.ID, domain.CreateDecisionInput{Title: "Use Go", Description: "We pick Go"})
		require.NoError(t, err)
		assert.Equal(t, domain.DecisionStatusOpen, d.Status)
		assert.Nil(t, d.Outcome)

		got, err := repo.GetByID(ctx, d.ID)
		require.NoError(t, err)
		assert.Equal(t, d.ID, got.ID)
	})

	t.Run("GetByID not found", func(t *testing.T) {
		_, err := repo.GetByID(ctx, nonExistentUUID())
		require.ErrorIs(t, err, pg.ErrNotFound)
	})

	t.Run("ListByProject without filter", func(t *testing.T) {
		list, err := repo.ListByProject(ctx, proj.ID, nil)
		require.NoError(t, err)
		assert.NotEmpty(t, list)
	})

	t.Run("ListByProject with status filter", func(t *testing.T) {
		status := domain.DecisionStatusOpen
		list, err := repo.ListByProject(ctx, proj.ID, &status)
		require.NoError(t, err)
		for _, d := range list {
			assert.Equal(t, domain.DecisionStatusOpen, d.Status)
		}
	})

	t.Run("Update", func(t *testing.T) {
		d, err := repo.Create(ctx, proj.ID, domain.CreateDecisionInput{Title: "Old Title"})
		require.NoError(t, err)

		updated, err := repo.Update(ctx, d.ID, domain.CreateDecisionInput{Title: "New Title", Description: "desc"})
		require.NoError(t, err)
		assert.Equal(t, "New Title", updated.Title)
	})

	t.Run("UpdateStatus with outcome and rationale", func(t *testing.T) {
		d, err := repo.Create(ctx, proj.ID, domain.CreateDecisionInput{Title: "Decide this"})
		require.NoError(t, err)

		outcome := "We went with Postgres"
		rationale := "Proven tech"
		updated, err := repo.UpdateStatus(ctx, d.ID, domain.DecisionStatusDecided, &outcome, &rationale)
		require.NoError(t, err)
		assert.Equal(t, domain.DecisionStatusDecided, updated.Status)
		require.NotNil(t, updated.Outcome)
		assert.Equal(t, outcome, *updated.Outcome)
		require.NotNil(t, updated.Rationale)
		assert.Equal(t, rationale, *updated.Rationale)
	})

	t.Run("UpdateStatus clears outcome", func(t *testing.T) {
		d, err := repo.Create(ctx, proj.ID, domain.CreateDecisionInput{Title: "Reopen"})
		require.NoError(t, err)

		updated, err := repo.UpdateStatus(ctx, d.ID, domain.DecisionStatusDeferred, nil, nil)
		require.NoError(t, err)
		assert.Equal(t, domain.DecisionStatusDeferred, updated.Status)
		assert.Nil(t, updated.Outcome)
	})

	t.Run("Delete", func(t *testing.T) {
		d, err := repo.Create(ctx, proj.ID, domain.CreateDecisionInput{Title: "Delete me"})
		require.NoError(t, err)

		require.NoError(t, repo.Delete(ctx, d.ID))
		_, err = repo.GetByID(ctx, d.ID)
		require.ErrorIs(t, err, pg.ErrNotFound)
	})

	t.Run("Delete not found", func(t *testing.T) {
		err := repo.Delete(ctx, nonExistentUUID())
		require.ErrorIs(t, err, pg.ErrNotFound)
	})
}
