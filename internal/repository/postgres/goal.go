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

// GoalRepo implements repository.GoalRepository using Postgres.
type GoalRepo struct {
	pool *pgxpool.Pool
}

// NewGoalRepo creates a new GoalRepo.
func NewGoalRepo(pool *pgxpool.Pool) *GoalRepo {
	return &GoalRepo{pool: pool}
}

const goalColumns = `id, project_id, description, achieved, order_index, created_at, updated_at`

func scanGoal(row pgx.Row) (*domain.ProjectGoal, error) {
	var g domain.ProjectGoal
	err := row.Scan(
		&g.ID,
		&g.ProjectID,
		&g.Description,
		&g.Achieved,
		&g.OrderIndex,
		&g.CreatedAt,
		&g.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &g, nil
}

func (r *GoalRepo) Create(ctx context.Context, projectID uuid.UUID, input domain.CreateGoalInput) (*domain.ProjectGoal, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("postgres/goal: Create: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var orderIndex int
	if input.OrderIndex != nil {
		orderIndex = *input.OrderIndex
		if _, err := tx.Exec(ctx, `
			UPDATE project_goals SET order_index = order_index + 1
			WHERE project_id = $1 AND order_index >= $2
		`, projectID, orderIndex); err != nil {
			return nil, fmt.Errorf("postgres/goal: Create: shift: %w", err)
		}
	} else {
		row := tx.QueryRow(ctx, `
			SELECT COALESCE(MAX(order_index), 0) + 1 FROM project_goals WHERE project_id = $1
		`, projectID)
		if err := row.Scan(&orderIndex); err != nil {
			return nil, fmt.Errorf("postgres/goal: Create: max order: %w", err)
		}
	}

	const q = `
		INSERT INTO project_goals (project_id, description, achieved, order_index)
		VALUES ($1, $2, FALSE, $3)
		RETURNING ` + goalColumns
	row := tx.QueryRow(ctx, q, projectID, input.Description, orderIndex)
	g, err := scanGoal(row)
	if err != nil {
		return nil, fmt.Errorf("postgres/goal: Create: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("postgres/goal: Create: commit: %w", err)
	}
	return g, nil
}

func (r *GoalRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.ProjectGoal, error) {
	const q = `SELECT ` + goalColumns + ` FROM project_goals WHERE id = $1`
	row := r.pool.QueryRow(ctx, q, id)
	g, err := scanGoal(row)
	if err != nil {
		return nil, fmt.Errorf("postgres/goal: GetByID: %w", err)
	}
	return g, nil
}

func (r *GoalRepo) ListByProject(ctx context.Context, projectID uuid.UUID) ([]*domain.ProjectGoal, error) {
	const q = `SELECT ` + goalColumns + ` FROM project_goals WHERE project_id = $1 ORDER BY order_index ASC LIMIT 1000`
	rows, err := r.pool.Query(ctx, q, projectID)
	if err != nil {
		return nil, fmt.Errorf("postgres/goal: ListByProject: %w", err)
	}
	defer rows.Close()

	var goals []*domain.ProjectGoal
	for rows.Next() {
		var g domain.ProjectGoal
		if err := rows.Scan(&g.ID, &g.ProjectID, &g.Description, &g.Achieved, &g.OrderIndex, &g.CreatedAt, &g.UpdatedAt); err != nil {
			return nil, fmt.Errorf("postgres/goal: ListByProject: scan: %w", err)
		}
		goals = append(goals, &g)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("postgres/goal: ListByProject: rows: %w", err)
	}
	return goals, nil
}

func (r *GoalRepo) Update(ctx context.Context, id uuid.UUID, input domain.UpdateGoalInput) (*domain.ProjectGoal, error) {
	const q = `
		UPDATE project_goals SET description = $2, updated_at = NOW()
		WHERE id = $1
		RETURNING ` + goalColumns
	row := r.pool.QueryRow(ctx, q, id, input.Description)
	g, err := scanGoal(row)
	if err != nil {
		return nil, fmt.Errorf("postgres/goal: Update: %w", err)
	}
	return g, nil
}

func (r *GoalRepo) Delete(ctx context.Context, id uuid.UUID) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("postgres/goal: Delete: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	// Get project_id and order_index before deleting.
	var projectID uuid.UUID
	var orderIndex int
	row := tx.QueryRow(ctx, `SELECT project_id, order_index FROM project_goals WHERE id = $1`, id)
	if err := row.Scan(&projectID, &orderIndex); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("postgres/goal: Delete: %w", ErrNotFound)
		}
		return fmt.Errorf("postgres/goal: Delete: fetch: %w", err)
	}

	if _, err := tx.Exec(ctx, `DELETE FROM project_goals WHERE id = $1`, id); err != nil {
		return fmt.Errorf("postgres/goal: Delete: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		UPDATE project_goals SET order_index = order_index - 1
		WHERE project_id = $1 AND order_index > $2
	`, projectID, orderIndex); err != nil {
		return fmt.Errorf("postgres/goal: Delete: reorder: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("postgres/goal: Delete: commit: %w", err)
	}
	return nil
}

func (r *GoalRepo) MarkAchieved(ctx context.Context, id uuid.UUID, achieved bool) (*domain.ProjectGoal, error) {
	const q = `
		UPDATE project_goals SET achieved = $2, updated_at = NOW()
		WHERE id = $1
		RETURNING ` + goalColumns
	row := r.pool.QueryRow(ctx, q, id, achieved)
	g, err := scanGoal(row)
	if err != nil {
		return nil, fmt.Errorf("postgres/goal: MarkAchieved: %w", err)
	}
	return g, nil
}

func (r *GoalRepo) Move(ctx context.Context, id uuid.UUID, targetIndex int) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("postgres/goal: Move: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var projectID uuid.UUID
	var currentIndex int
	row := tx.QueryRow(ctx, `SELECT project_id, order_index FROM project_goals WHERE id = $1`, id)
	if err := row.Scan(&projectID, &currentIndex); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("postgres/goal: Move: %w", ErrNotFound)
		}
		return fmt.Errorf("postgres/goal: Move: fetch: %w", err)
	}

	// Collect all sibling IDs ordered by order_index, excluding the moving item.
	rows, err := tx.Query(ctx, `
		SELECT id FROM project_goals
		WHERE project_id = $1 AND id != $2
		ORDER BY order_index ASC
	`, projectID, id)
	if err != nil {
		return fmt.Errorf("postgres/goal: Move: query siblings: %w", err)
	}
	var siblings []uuid.UUID
	for rows.Next() {
		var sid uuid.UUID
		if err := rows.Scan(&sid); err != nil {
			rows.Close()
			return fmt.Errorf("postgres/goal: Move: scan sibling: %w", err)
		}
		siblings = append(siblings, sid)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return fmt.Errorf("postgres/goal: Move: siblings rows: %w", err)
	}

	// Insert the moving item at targetIndex (1-based, clamp).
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
			UPDATE project_goals SET order_index = $2, updated_at = NOW() WHERE id = $1
		`, sid, i+1); err != nil {
			return fmt.Errorf("postgres/goal: Move: renumber: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("postgres/goal: Move: commit: %w", err)
	}
	return nil
}

func (r *GoalRepo) BulkReorder(ctx context.Context, projectID uuid.UUID, orderedIDs []uuid.UUID) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("postgres/goal: BulkReorder: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	for i, id := range orderedIDs {
		ct, err := tx.Exec(ctx, `
			UPDATE project_goals SET order_index = $3, updated_at = NOW()
			WHERE id = $1 AND project_id = $2
		`, id, projectID, i+1)
		if err != nil {
			return fmt.Errorf("postgres/goal: BulkReorder: update: %w", err)
		}
		if ct.RowsAffected() == 0 {
			return fmt.Errorf("postgres/goal: BulkReorder: id %s not found in project: %w", id, ErrNotFound)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("postgres/goal: BulkReorder: commit: %w", err)
	}
	return nil
}
