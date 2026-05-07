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

func TestDocumentRepo(t *testing.T) {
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
	proj, err := projectRepo.Create(ctx, domain.CreateProjectInput{Name: "Document Test Project"})
	require.NoError(t, err)

	repo := pg.NewDocumentRepo(pool)

	t.Run("Create and GetByID", func(t *testing.T) {
		d, err := repo.Create(ctx, proj.ID, domain.CreateDocumentInput{
			Type:    domain.DocumentTypeArchitecture,
			Title:   "System Design",
			Content: "We use microservices",
			Tags:    []string{"design", "architecture"},
		})
		require.NoError(t, err)
		assert.Equal(t, domain.DocumentTypeArchitecture, d.Type)
		assert.Equal(t, []string{"design", "architecture"}, d.Tags)

		got, err := repo.GetByID(ctx, d.ID)
		require.NoError(t, err)
		assert.Equal(t, d.ID, got.ID)
		assert.Equal(t, []string{"design", "architecture"}, got.Tags)
	})

	t.Run("GetByID not found", func(t *testing.T) {
		_, err := repo.GetByID(ctx, nonExistentUUID())
		require.ErrorIs(t, err, pg.ErrNotFound)
	})

	t.Run("ListByProject without filter", func(t *testing.T) {
		list, err := repo.ListByProject(ctx, proj.ID, nil, nil)
		require.NoError(t, err)
		assert.NotEmpty(t, list)
	})

	t.Run("ListByProject with type filter", func(t *testing.T) {
		docType := domain.DocumentTypeArchitecture
		list, err := repo.ListByProject(ctx, proj.ID, &docType, nil)
		require.NoError(t, err)
		for _, d := range list {
			assert.Equal(t, domain.DocumentTypeArchitecture, d.Type)
		}
	})

	t.Run("ListByProject with tag filter", func(t *testing.T) {
		tag := "design"
		list, err := repo.ListByProject(ctx, proj.ID, nil, &tag)
		require.NoError(t, err)
		for _, d := range list {
			assert.Contains(t, d.Tags, "design")
		}
	})

	t.Run("Update", func(t *testing.T) {
		d, err := repo.Create(ctx, proj.ID, domain.CreateDocumentInput{
			Type:  domain.DocumentTypeGeneral,
			Title: "Old Title",
		})
		require.NoError(t, err)

		updated, err := repo.Update(ctx, d.ID, domain.UpdateDocumentInput{
			Type:    domain.DocumentTypeCodingStyle,
			Title:   "New Title",
			Content: "Style guide",
			Tags:    []string{"style"},
		})
		require.NoError(t, err)
		assert.Equal(t, "New Title", updated.Title)
		assert.Equal(t, domain.DocumentTypeCodingStyle, updated.Type)
		assert.Equal(t, []string{"style"}, updated.Tags)
	})

	t.Run("Search matches title", func(t *testing.T) {
		repo.Create(ctx, proj.ID, domain.CreateDocumentInput{
			Type:    domain.DocumentTypeGeneral,
			Title:   "Unique Search Title XYZ",
			Content: "nothing relevant",
		})

		results, err := repo.Search(ctx, proj.ID, "Unique Search Title XYZ")
		require.NoError(t, err)
		assert.NotEmpty(t, results)
	})

	t.Run("Search matches content", func(t *testing.T) {
		repo.Create(ctx, proj.ID, domain.CreateDocumentInput{
			Type:    domain.DocumentTypeGeneral,
			Title:   "Some doc",
			Content: "special_keyword_abc",
		})

		results, err := repo.Search(ctx, proj.ID, "special_keyword_abc")
		require.NoError(t, err)
		assert.NotEmpty(t, results)
	})

	t.Run("Search no results", func(t *testing.T) {
		results, err := repo.Search(ctx, proj.ID, "zzznomatch9999")
		require.NoError(t, err)
		assert.Empty(t, results)
	})

	t.Run("Delete", func(t *testing.T) {
		d, err := repo.Create(ctx, proj.ID, domain.CreateDocumentInput{
			Type:  domain.DocumentTypeGeneral,
			Title: "Delete me",
		})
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
