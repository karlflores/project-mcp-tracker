package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/karlf/project-mcp-tracker/internal/domain"
)

// TechStackRepo implements repository.TechStackRepository using Postgres.
type TechStackRepo struct {
	pool *pgxpool.Pool
}

// NewTechStackRepo creates a new TechStackRepo.
func NewTechStackRepo(pool *pgxpool.Pool) *TechStackRepo {
	return &TechStackRepo{pool: pool}
}

const techStackColumns = `id, project_id, concern, choice, rationale, order_index, created_at, updated_at`

func scanTechStack(row pgx.Row) (*domain.TechStackEntry, error) {
	var t domain.TechStackEntry
	err := row.Scan(
		&t.ID,
		&t.ProjectID,
		&t.Concern,
		&t.Choice,
		&t.Rationale,
		&t.OrderIndex,
		&t.CreatedAt,
		&t.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &t, nil
}

func (r *TechStackRepo) Create(ctx context.Context, projectID uuid.UUID, input domain.CreateTechStackInput) (*domain.TechStackEntry, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("postgres/techstack: Create: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var orderIndex int
	if input.OrderIndex != nil {
		orderIndex = *input.OrderIndex
		if _, err := tx.Exec(ctx, `
			UPDATE tech_stack_entries SET order_index = order_index + 1
			WHERE project_id = $1 AND order_index >= $2
		`, projectID, orderIndex); err != nil {
			return nil, fmt.Errorf("postgres/techstack: Create: shift: %w", err)
		}
	} else {
		row := tx.QueryRow(ctx, `
			SELECT COALESCE(MAX(order_index), 0) + 1 FROM tech_stack_entries WHERE project_id = $1
		`, projectID)
		if err := row.Scan(&orderIndex); err != nil {
			return nil, fmt.Errorf("postgres/techstack: Create: max order: %w", err)
		}
	}

	const q = `
		INSERT INTO tech_stack_entries (project_id, concern, choice, rationale, order_index)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING ` + techStackColumns
	row := tx.QueryRow(ctx, q, projectID, input.Concern, input.Choice, input.Rationale, orderIndex)
	t, err := scanTechStack(row)
	if err != nil {
		return nil, fmt.Errorf("postgres/techstack: Create: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("postgres/techstack: Create: commit: %w", err)
	}
	return t, nil
}

func (r *TechStackRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.TechStackEntry, error) {
	const q = `SELECT ` + techStackColumns + ` FROM tech_stack_entries WHERE id = $1`
	row := r.pool.QueryRow(ctx, q, id)
	t, err := scanTechStack(row)
	if err != nil {
		return nil, fmt.Errorf("postgres/techstack: GetByID: %w", err)
	}
	return t, nil
}

func (r *TechStackRepo) ListByProject(ctx context.Context, projectID uuid.UUID) ([]*domain.TechStackEntry, error) {
	const q = `SELECT ` + techStackColumns + ` FROM tech_stack_entries WHERE project_id = $1 ORDER BY order_index ASC LIMIT 1000`
	rows, err := r.pool.Query(ctx, q, projectID)
	if err != nil {
		return nil, fmt.Errorf("postgres/techstack: ListByProject: %w", err)
	}
	defer rows.Close()

	var entries []*domain.TechStackEntry
	for rows.Next() {
		var t domain.TechStackEntry
		if err := rows.Scan(&t.ID, &t.ProjectID, &t.Concern, &t.Choice, &t.Rationale, &t.OrderIndex, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, fmt.Errorf("postgres/techstack: ListByProject: scan: %w", err)
		}
		entries = append(entries, &t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("postgres/techstack: ListByProject: rows: %w", err)
	}
	return entries, nil
}

func (r *TechStackRepo) Update(ctx context.Context, id uuid.UUID, input domain.UpdateTechStackInput) (*domain.TechStackEntry, error) {
	const q = `
		UPDATE tech_stack_entries SET concern = $2, choice = $3, rationale = $4, updated_at = NOW()
		WHERE id = $1
		RETURNING ` + techStackColumns
	row := r.pool.QueryRow(ctx, q, id, input.Concern, input.Choice, input.Rationale)
	t, err := scanTechStack(row)
	if err != nil {
		return nil, fmt.Errorf("postgres/techstack: Update: %w", err)
	}
	return t, nil
}

func (r *TechStackRepo) Delete(ctx context.Context, id uuid.UUID) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("postgres/techstack: Delete: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var projectID uuid.UUID
	var orderIndex int
	row := tx.QueryRow(ctx, `SELECT project_id, order_index FROM tech_stack_entries WHERE id = $1`, id)
	if err := row.Scan(&projectID, &orderIndex); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("postgres/techstack: Delete: %w", ErrNotFound)
		}
		return fmt.Errorf("postgres/techstack: Delete: fetch: %w", err)
	}

	if _, err := tx.Exec(ctx, `DELETE FROM tech_stack_entries WHERE id = $1`, id); err != nil {
		return fmt.Errorf("postgres/techstack: Delete: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		UPDATE tech_stack_entries SET order_index = order_index - 1
		WHERE project_id = $1 AND order_index > $2
	`, projectID, orderIndex); err != nil {
		return fmt.Errorf("postgres/techstack: Delete: reorder: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("postgres/techstack: Delete: commit: %w", err)
	}
	return nil
}

func (r *TechStackRepo) Move(ctx context.Context, id uuid.UUID, targetIndex int) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("postgres/techstack: Move: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var projectID uuid.UUID
	var currentIndex int
	row := tx.QueryRow(ctx, `SELECT project_id, order_index FROM tech_stack_entries WHERE id = $1`, id)
	if err := row.Scan(&projectID, &currentIndex); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("postgres/techstack: Move: %w", ErrNotFound)
		}
		return fmt.Errorf("postgres/techstack: Move: fetch: %w", err)
	}

	rows, err := tx.Query(ctx, `
		SELECT id FROM tech_stack_entries
		WHERE project_id = $1 AND id != $2
		ORDER BY order_index ASC
	`, projectID, id)
	if err != nil {
		return fmt.Errorf("postgres/techstack: Move: query siblings: %w", err)
	}
	var siblings []uuid.UUID
	for rows.Next() {
		var sid uuid.UUID
		if err := rows.Scan(&sid); err != nil {
			rows.Close()
			return fmt.Errorf("postgres/techstack: Move: scan sibling: %w", err)
		}
		siblings = append(siblings, sid)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return fmt.Errorf("postgres/techstack: Move: siblings rows: %w", err)
	}

	pos := targetIndex - 1
	if pos < 0 {
		pos = 0
	}
	if pos > len(siblings) {
		pos = len(siblings)
	}
	ordered := make([]uuid.UUID, 0, len(siblings)+1)
	ordered = append(ordered, siblings[:pos]...)
	ordered = append(ordered, id)
	ordered = append(ordered, siblings[pos:]...)

	for i, sid := range ordered {
		if _, err := tx.Exec(ctx, `
			UPDATE tech_stack_entries SET order_index = $2, updated_at = NOW() WHERE id = $1
		`, sid, i+1); err != nil {
			return fmt.Errorf("postgres/techstack: Move: renumber: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("postgres/techstack: Move: commit: %w", err)
	}
	return nil
}

func (r *TechStackRepo) BulkReorder(ctx context.Context, projectID uuid.UUID, orderedIDs []uuid.UUID) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("postgres/techstack: BulkReorder: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	for i, id := range orderedIDs {
		ct, err := tx.Exec(ctx, `
			UPDATE tech_stack_entries SET order_index = $3, updated_at = NOW()
			WHERE id = $1 AND project_id = $2
		`, id, projectID, i+1)
		if err != nil {
			return fmt.Errorf("postgres/techstack: BulkReorder: update: %w", err)
		}
		if ct.RowsAffected() == 0 {
			return fmt.Errorf("postgres/techstack: BulkReorder: id %s not found in project: %w", id, ErrNotFound)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("postgres/techstack: BulkReorder: commit: %w", err)
	}
	return nil
}
