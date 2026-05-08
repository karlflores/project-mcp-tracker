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

// EpicRepo implements repository.EpicRepository using Postgres.
type EpicRepo struct {
	pool *pgxpool.Pool
}

// NewEpicRepo creates a new EpicRepo.
func NewEpicRepo(pool *pgxpool.Pool) *EpicRepo {
	return &EpicRepo{pool: pool}
}

const epicColumns = `id, project_id, name, description, status, order_index, created_at, updated_at`

func scanEpic(row pgx.Row) (*domain.Epic, error) {
	var e domain.Epic
	err := row.Scan(
		&e.ID,
		&e.ProjectID,
		&e.Name,
		&e.Description,
		&e.Status,
		&e.OrderIndex,
		&e.CreatedAt,
		&e.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &e, nil
}

func (r *EpicRepo) Create(ctx context.Context, projectID uuid.UUID, input domain.CreateEpicInput) (*domain.Epic, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("postgres/epic: Create: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var orderIndex int
	if input.OrderIndex != nil {
		orderIndex = *input.OrderIndex
		if _, err := tx.Exec(ctx, `
			UPDATE epics SET order_index = order_index + 1
			WHERE project_id = $1 AND order_index >= $2
		`, projectID, orderIndex); err != nil {
			return nil, fmt.Errorf("postgres/epic: Create: shift: %w", err)
		}
	} else {
		row := tx.QueryRow(ctx, `SELECT COALESCE(MAX(order_index), 0) + 1 FROM epics WHERE project_id = $1`, projectID)
		if err := row.Scan(&orderIndex); err != nil {
			return nil, fmt.Errorf("postgres/epic: Create: max order: %w", err)
		}
	}

	status := domain.EpicStatusNotStarted
	if input.Status != nil {
		status = *input.Status
	}

	const q = `
		INSERT INTO epics (project_id, name, description, status, order_index)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING ` + epicColumns
	row := tx.QueryRow(ctx, q, projectID, input.Name, input.Description, status, orderIndex)
	e, err := scanEpic(row)
	if err != nil {
		return nil, fmt.Errorf("postgres/epic: Create: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("postgres/epic: Create: commit: %w", err)
	}
	return e, nil
}

func (r *EpicRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Epic, error) {
	const q = `SELECT ` + epicColumns + ` FROM epics WHERE id = $1`
	row := r.pool.QueryRow(ctx, q, id)
	e, err := scanEpic(row)
	if err != nil {
		return nil, fmt.Errorf("postgres/epic: GetByID: %w", err)
	}
	return e, nil
}

func (r *EpicRepo) ListByProject(ctx context.Context, projectID uuid.UUID) ([]*domain.Epic, error) {
	const q = `SELECT ` + epicColumns + ` FROM epics WHERE project_id = $1 ORDER BY order_index ASC LIMIT 1000`
	rows, err := r.pool.Query(ctx, q, projectID)
	if err != nil {
		return nil, fmt.Errorf("postgres/epic: ListByProject: %w", err)
	}
	defer rows.Close()

	var epics []*domain.Epic
	for rows.Next() {
		var e domain.Epic
		if err := rows.Scan(
			&e.ID, &e.ProjectID, &e.Name, &e.Description, &e.Status, &e.OrderIndex, &e.CreatedAt, &e.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("postgres/epic: ListByProject: scan: %w", err)
		}
		epics = append(epics, &e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("postgres/epic: ListByProject: rows: %w", err)
	}
	return epics, nil
}

func (r *EpicRepo) Update(ctx context.Context, id uuid.UUID, input domain.UpdateEpicInput) (*domain.Epic, error) {
	const q = `
		UPDATE epics SET name = $2, description = $3, status = COALESCE($4, status), updated_at = NOW()
		WHERE id = $1
		RETURNING ` + epicColumns
	row := r.pool.QueryRow(ctx, q, id, input.Name, input.Description, input.Status)
	e, err := scanEpic(row)
	if err != nil {
		return nil, fmt.Errorf("postgres/epic: Update: %w", err)
	}
	return e, nil
}

func (r *EpicRepo) Delete(ctx context.Context, id uuid.UUID) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("postgres/epic: Delete: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var projectID uuid.UUID
	var orderIndex int
	row := tx.QueryRow(ctx, `SELECT project_id, order_index FROM epics WHERE id = $1`, id)
	if err := row.Scan(&projectID, &orderIndex); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("postgres/epic: Delete: %w", ErrNotFound)
		}
		return fmt.Errorf("postgres/epic: Delete: fetch: %w", err)
	}

	if _, err := tx.Exec(ctx, `DELETE FROM epics WHERE id = $1`, id); err != nil {
		return fmt.Errorf("postgres/epic: Delete: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		UPDATE epics SET order_index = order_index - 1
		WHERE project_id = $1 AND order_index > $2
	`, projectID, orderIndex); err != nil {
		return fmt.Errorf("postgres/epic: Delete: reorder: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("postgres/epic: Delete: commit: %w", err)
	}
	return nil
}

func (r *EpicRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.EpicStatus) (*domain.Epic, error) {
	const q = `UPDATE epics SET status = $2, updated_at = NOW() WHERE id = $1 RETURNING ` + epicColumns
	row := r.pool.QueryRow(ctx, q, id, status)
	e, err := scanEpic(row)
	if err != nil {
		return nil, fmt.Errorf("postgres/epic: UpdateStatus: %w", err)
	}
	return e, nil
}

func (r *EpicRepo) Move(ctx context.Context, id uuid.UUID, targetIndex int) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("postgres/epic: Move: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var projectID uuid.UUID
	var currentIndex int
	row := tx.QueryRow(ctx, `SELECT project_id, order_index FROM epics WHERE id = $1`, id)
	if err := row.Scan(&projectID, &currentIndex); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("postgres/epic: Move: %w", ErrNotFound)
		}
		return fmt.Errorf("postgres/epic: Move: fetch: %w", err)
	}

	rows, err := tx.Query(ctx, `
		SELECT id FROM epics
		WHERE project_id = $1 AND id != $2
		ORDER BY order_index ASC
	`, projectID, id)
	if err != nil {
		return fmt.Errorf("postgres/epic: Move: query siblings: %w", err)
	}
	var siblings []uuid.UUID
	for rows.Next() {
		var sid uuid.UUID
		if err := rows.Scan(&sid); err != nil {
			rows.Close()
			return fmt.Errorf("postgres/epic: Move: scan sibling: %w", err)
		}
		siblings = append(siblings, sid)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return fmt.Errorf("postgres/epic: Move: siblings rows: %w", err)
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
		if _, err := tx.Exec(ctx, `UPDATE epics SET order_index = $2, updated_at = NOW() WHERE id = $1`, sid, i+1); err != nil {
			return fmt.Errorf("postgres/epic: Move: renumber: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("postgres/epic: Move: commit: %w", err)
	}
	return nil
}

func (r *EpicRepo) BulkReorder(ctx context.Context, projectID uuid.UUID, orderedIDs []uuid.UUID) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("postgres/epic: BulkReorder: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	for i, id := range orderedIDs {
		ct, err := tx.Exec(ctx, `
			UPDATE epics SET order_index = $3, updated_at = NOW()
			WHERE id = $1 AND project_id = $2
		`, id, projectID, i+1)
		if err != nil {
			return fmt.Errorf("postgres/epic: BulkReorder: update: %w", err)
		}
		if ct.RowsAffected() == 0 {
			return fmt.Errorf("postgres/epic: BulkReorder: id %s not found in project: %w", id, ErrNotFound)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("postgres/epic: BulkReorder: commit: %w", err)
	}
	return nil
}
