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

// BacklogRepo implements repository.BacklogRepository using Postgres.
type BacklogRepo struct {
	pool *pgxpool.Pool
}

// NewBacklogRepo creates a new BacklogRepo.
func NewBacklogRepo(pool *pgxpool.Pool) *BacklogRepo {
	return &BacklogRepo{pool: pool}
}

const backlogColumns = `id, project_id, feature_id, title, description, type, priority, status, source, created_at, updated_at`

func scanBacklog(row pgx.Row) (*domain.BacklogItem, error) {
	var b domain.BacklogItem
	err := row.Scan(
		&b.ID,
		&b.ProjectID,
		&b.FeatureID,
		&b.Title,
		&b.Description,
		&b.Type,
		&b.Priority,
		&b.Status,
		&b.Source,
		&b.CreatedAt,
		&b.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &b, nil
}

func (r *BacklogRepo) Create(ctx context.Context, projectID uuid.UUID, input domain.CreateBacklogInput) (*domain.BacklogItem, error) {
	btype := input.Type
	if btype == "" {
		btype = domain.BacklogTypeFeature
	}
	priority := input.Priority
	if priority == "" {
		priority = domain.PriorityMedium
	}

	var source *string
	if input.Source != "" {
		source = &input.Source
	}

	const q = `
		INSERT INTO backlog_items (project_id, feature_id, title, description, type, priority, status, source)
		VALUES ($1, $2, $3, $4, $5, $6, 'open', $7)
		RETURNING ` + backlogColumns
	row := r.pool.QueryRow(ctx, q,
		projectID,
		input.FeatureID,
		input.Title,
		input.Description,
		btype,
		priority,
		source,
	)
	b, err := scanBacklog(row)
	if err != nil {
		return nil, fmt.Errorf("postgres/backlog: Create: %w", err)
	}
	return b, nil
}

func (r *BacklogRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.BacklogItem, error) {
	const q = `SELECT ` + backlogColumns + ` FROM backlog_items WHERE id = $1`
	row := r.pool.QueryRow(ctx, q, id)
	b, err := scanBacklog(row)
	if err != nil {
		return nil, fmt.Errorf("postgres/backlog: GetByID: %w", err)
	}
	return b, nil
}

func (r *BacklogRepo) ListByProject(ctx context.Context, projectID uuid.UUID, status *domain.BacklogStatus, btype *domain.BacklogType, priority *domain.Priority, limit, offset int) ([]*domain.BacklogItem, error) {
	args := []any{projectID}
	conds := []string{"project_id = $1"}
	argIdx := 2

	if status != nil {
		conds = append(conds, fmt.Sprintf("status = $%d", argIdx))
		args = append(args, *status)
		argIdx++
	}
	if btype != nil {
		conds = append(conds, fmt.Sprintf("type = $%d", argIdx))
		args = append(args, *btype)
		argIdx++
	}
	if priority != nil {
		conds = append(conds, fmt.Sprintf("priority = $%d", argIdx))
		args = append(args, *priority)
		argIdx++
	}

	q := fmt.Sprintf(`SELECT `+backlogColumns+` FROM backlog_items WHERE `+strings.Join(conds, " AND ")+` ORDER BY created_at ASC LIMIT $%d OFFSET $%d`, argIdx, argIdx+1)
	args = append(args, limit, offset)
	rows, err := r.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("postgres/backlog: ListByProject: %w", err)
	}
	defer rows.Close()

	var items []*domain.BacklogItem
	for rows.Next() {
		var b domain.BacklogItem
		if err := rows.Scan(&b.ID, &b.ProjectID, &b.FeatureID, &b.Title, &b.Description, &b.Type, &b.Priority, &b.Status, &b.Source, &b.CreatedAt, &b.UpdatedAt); err != nil {
			return nil, fmt.Errorf("postgres/backlog: ListByProject: scan: %w", err)
		}
		items = append(items, &b)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("postgres/backlog: ListByProject: rows: %w", err)
	}
	return items, nil
}

func (r *BacklogRepo) Update(ctx context.Context, id uuid.UUID, input domain.UpdateBacklogInput) (*domain.BacklogItem, error) {
	var source *string
	if input.Source != "" {
		source = &input.Source
	}

	const q = `
		UPDATE backlog_items
		SET title = $2, description = $3, type = $4, priority = $5, source = $6, feature_id = $7, updated_at = NOW()
		WHERE id = $1
		RETURNING ` + backlogColumns
	row := r.pool.QueryRow(ctx, q,
		id,
		input.Title,
		input.Description,
		input.Type,
		input.Priority,
		source,
		input.FeatureID,
	)
	b, err := scanBacklog(row)
	if err != nil {
		return nil, fmt.Errorf("postgres/backlog: Update: %w", err)
	}
	return b, nil
}

func (r *BacklogRepo) Delete(ctx context.Context, id uuid.UUID) error {
	ct, err := r.pool.Exec(ctx, `DELETE FROM backlog_items WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("postgres/backlog: Delete: %w", err)
	}
	if ct.RowsAffected() == 0 {
		return fmt.Errorf("postgres/backlog: Delete: %w", ErrNotFound)
	}
	return nil
}

func (r *BacklogRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.BacklogStatus) (*domain.BacklogItem, error) {
	const q = `
		UPDATE backlog_items SET status = $2, updated_at = NOW()
		WHERE id = $1
		RETURNING ` + backlogColumns
	row := r.pool.QueryRow(ctx, q, id, status)
	b, err := scanBacklog(row)
	if err != nil {
		return nil, fmt.Errorf("postgres/backlog: UpdateStatus: %w", err)
	}
	return b, nil
}
