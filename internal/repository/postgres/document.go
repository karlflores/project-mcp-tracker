package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/karlf/project-mcp-tracker/internal/domain"
)

// DocumentRepo implements repository.DocumentRepository using Postgres.
type DocumentRepo struct {
	pool *pgxpool.Pool
}

// NewDocumentRepo creates a new DocumentRepo.
func NewDocumentRepo(pool *pgxpool.Pool) *DocumentRepo {
	return &DocumentRepo{pool: pool}
}

const documentColumns = `id, project_id, type, title, content, tags, created_at, updated_at`

func scanDocument(row pgx.Row) (*domain.Document, error) {
	var d domain.Document
	err := row.Scan(
		&d.ID,
		&d.ProjectID,
		&d.Type,
		&d.Title,
		&d.Content,
		&d.Tags,
		&d.CreatedAt,
		&d.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if d.Tags == nil {
		d.Tags = []string{}
	}
	return &d, nil
}

func (r *DocumentRepo) Create(ctx context.Context, projectID uuid.UUID, input domain.CreateDocumentInput) (*domain.Document, error) {
	tags := input.Tags
	if tags == nil {
		tags = []string{}
	}

	const q = `
		INSERT INTO documents (project_id, type, title, content, tags)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING ` + documentColumns
	row := r.pool.QueryRow(ctx, q, projectID, input.Type, input.Title, input.Content, tags)
	d, err := scanDocument(row)
	if err != nil {
		return nil, fmt.Errorf("postgres/document: Create: %w", err)
	}
	return d, nil
}

func (r *DocumentRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Document, error) {
	const q = `SELECT ` + documentColumns + ` FROM documents WHERE id = $1`
	row := r.pool.QueryRow(ctx, q, id)
	d, err := scanDocument(row)
	if err != nil {
		return nil, fmt.Errorf("postgres/document: GetByID: %w", err)
	}
	return d, nil
}

func (r *DocumentRepo) ListByProject(ctx context.Context, projectID uuid.UUID, docType *domain.DocumentType, tag *string, limit, offset int) ([]*domain.Document, error) {
	args := []any{projectID}
	conds := []string{"project_id = $1"}
	argIdx := 2

	if docType != nil {
		conds = append(conds, fmt.Sprintf("type = $%d", argIdx))
		args = append(args, *docType)
		argIdx++
	}
	if tag != nil {
		conds = append(conds, fmt.Sprintf("$%d = ANY(tags)", argIdx))
		args = append(args, *tag)
		argIdx++
	}

	q := fmt.Sprintf(`SELECT `+documentColumns+` FROM documents WHERE `+strings.Join(conds, " AND ")+` ORDER BY created_at ASC LIMIT $%d OFFSET $%d`, argIdx, argIdx+1)
	args = append(args, limit, offset)
	rows, err := r.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("postgres/document: ListByProject: %w", err)
	}
	defer rows.Close()

	var docs []*domain.Document
	for rows.Next() {
		var d domain.Document
		if err := rows.Scan(&d.ID, &d.ProjectID, &d.Type, &d.Title, &d.Content, &d.Tags, &d.CreatedAt, &d.UpdatedAt); err != nil {
			return nil, fmt.Errorf("postgres/document: ListByProject: scan: %w", err)
		}
		if d.Tags == nil {
			d.Tags = []string{}
		}
		docs = append(docs, &d)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("postgres/document: ListByProject: rows: %w", err)
	}
	return docs, nil
}

func (r *DocumentRepo) Update(ctx context.Context, id uuid.UUID, input domain.UpdateDocumentInput) (*domain.Document, error) {
	tags := input.Tags
	if tags == nil {
		tags = []string{}
	}

	const q = `
		UPDATE documents
		SET type = $2, title = $3, content = $4, tags = $5, updated_at = NOW()
		WHERE id = $1
		RETURNING ` + documentColumns
	row := r.pool.QueryRow(ctx, q, id, input.Type, input.Title, input.Content, tags)
	d, err := scanDocument(row)
	if err != nil {
		return nil, fmt.Errorf("postgres/document: Update: %w", err)
	}
	return d, nil
}

func (r *DocumentRepo) Delete(ctx context.Context, id uuid.UUID) error {
	ct, err := r.pool.Exec(ctx, `DELETE FROM documents WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("postgres/document: Delete: %w", err)
	}
	if ct.RowsAffected() == 0 {
		return fmt.Errorf("postgres/document: Delete: %w", ErrNotFound)
	}
	return nil
}

func (r *DocumentRepo) Search(ctx context.Context, projectID uuid.UUID, query string) ([]*domain.Document, error) {
	const q = `
		SELECT ` + documentColumns + `
		FROM documents
		WHERE project_id = $1
		  AND (content ILIKE '%' || $2 || '%' OR title ILIKE '%' || $2 || '%')
		ORDER BY created_at ASC`
	rows, err := r.pool.Query(ctx, q, projectID, query)
	if err != nil {
		return nil, fmt.Errorf("postgres/document: Search: %w", err)
	}
	defer rows.Close()

	var docs []*domain.Document
	for rows.Next() {
		var d domain.Document
		if err := rows.Scan(&d.ID, &d.ProjectID, &d.Type, &d.Title, &d.Content, &d.Tags, &d.CreatedAt, &d.UpdatedAt); err != nil {
			return nil, fmt.Errorf("postgres/document: Search: scan: %w", err)
		}
		if d.Tags == nil {
			d.Tags = []string{}
		}
		docs = append(docs, &d)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("postgres/document: Search: rows: %w", err)
	}
	return docs, nil
}
