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

// TaskRepo implements repository.TaskRepository using Postgres.
type TaskRepo struct {
	pool *pgxpool.Pool
}

// NewTaskRepo creates a new TaskRepo.
func NewTaskRepo(pool *pgxpool.Pool) *TaskRepo {
	return &TaskRepo{pool: pool}
}

const taskColumns = `id, feature_id, user_story_id, name, description, testing_criteria, status, order_index, created_at, updated_at`

func scanTask(row pgx.Row) (*domain.Task, error) {
	var t domain.Task
	err := row.Scan(
		&t.ID,
		&t.FeatureID,
		&t.UserStoryID,
		&t.Name,
		&t.Description,
		&t.TestingCriteria,
		&t.Status,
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

func (r *TaskRepo) Create(ctx context.Context, featureID uuid.UUID, input domain.CreateTaskInput) (*domain.Task, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("postgres/task: Create: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var orderIndex int
	if input.OrderIndex != nil {
		orderIndex = *input.OrderIndex
		if _, err := tx.Exec(ctx, `
			UPDATE tasks SET order_index = order_index + 1
			WHERE feature_id = $1 AND order_index >= $2
		`, featureID, orderIndex); err != nil {
			return nil, fmt.Errorf("postgres/task: Create: shift: %w", err)
		}
	} else {
		row := tx.QueryRow(ctx, `SELECT COALESCE(MAX(order_index), 0) + 1 FROM tasks WHERE feature_id = $1`, featureID)
		if err := row.Scan(&orderIndex); err != nil {
			return nil, fmt.Errorf("postgres/task: Create: max order: %w", err)
		}
	}

	const q = `
		INSERT INTO tasks (feature_id, user_story_id, name, description, testing_criteria, status, order_index)
		VALUES ($1, $2, $3, $4, $5, 'not_started', $6)
		RETURNING ` + taskColumns
	row := tx.QueryRow(ctx, q, featureID, input.UserStoryID, input.Name, input.Description, input.TestingCriteria, orderIndex)
	t, err := scanTask(row)
	if err != nil {
		return nil, fmt.Errorf("postgres/task: Create: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("postgres/task: Create: commit: %w", err)
	}
	return t, nil
}

func (r *TaskRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Task, error) {
	const q = `SELECT ` + taskColumns + ` FROM tasks WHERE id = $1`
	row := r.pool.QueryRow(ctx, q, id)
	t, err := scanTask(row)
	if err != nil {
		return nil, fmt.Errorf("postgres/task: GetByID: %w", err)
	}
	return t, nil
}

func (r *TaskRepo) ListByFeature(ctx context.Context, featureID uuid.UUID) ([]*domain.Task, error) {
	const q = `SELECT ` + taskColumns + ` FROM tasks WHERE feature_id = $1 ORDER BY order_index ASC LIMIT 1000`
	rows, err := r.pool.Query(ctx, q, featureID)
	if err != nil {
		return nil, fmt.Errorf("postgres/task: ListByFeature: %w", err)
	}
	defer rows.Close()

	var tasks []*domain.Task
	for rows.Next() {
		var t domain.Task
		if err := rows.Scan(
			&t.ID, &t.FeatureID, &t.UserStoryID, &t.Name, &t.Description,
			&t.TestingCriteria, &t.Status, &t.OrderIndex, &t.CreatedAt, &t.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("postgres/task: ListByFeature: scan: %w", err)
		}
		tasks = append(tasks, &t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("postgres/task: ListByFeature: rows: %w", err)
	}
	return tasks, nil
}

func (r *TaskRepo) Update(ctx context.Context, id uuid.UUID, input domain.UpdateTaskInput) (*domain.Task, error) {
	const q = `
		UPDATE tasks SET user_story_id = $2, name = $3, description = $4, testing_criteria = $5, updated_at = NOW()
		WHERE id = $1
		RETURNING ` + taskColumns
	row := r.pool.QueryRow(ctx, q, id, input.UserStoryID, input.Name, input.Description, input.TestingCriteria)
	t, err := scanTask(row)
	if err != nil {
		return nil, fmt.Errorf("postgres/task: Update: %w", err)
	}
	return t, nil
}

func (r *TaskRepo) Delete(ctx context.Context, id uuid.UUID) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("postgres/task: Delete: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var featureID uuid.UUID
	var orderIndex int
	row := tx.QueryRow(ctx, `SELECT feature_id, order_index FROM tasks WHERE id = $1`, id)
	if err := row.Scan(&featureID, &orderIndex); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("postgres/task: Delete: %w", ErrNotFound)
		}
		return fmt.Errorf("postgres/task: Delete: fetch: %w", err)
	}

	if _, err := tx.Exec(ctx, `DELETE FROM tasks WHERE id = $1`, id); err != nil {
		return fmt.Errorf("postgres/task: Delete: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		UPDATE tasks SET order_index = order_index - 1
		WHERE feature_id = $1 AND order_index > $2
	`, featureID, orderIndex); err != nil {
		return fmt.Errorf("postgres/task: Delete: reorder: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("postgres/task: Delete: commit: %w", err)
	}
	return nil
}

func (r *TaskRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.TaskStatus) (*domain.Task, error) {
	const q = `UPDATE tasks SET status = $2, updated_at = NOW() WHERE id = $1 RETURNING ` + taskColumns
	row := r.pool.QueryRow(ctx, q, id, status)
	t, err := scanTask(row)
	if err != nil {
		return nil, fmt.Errorf("postgres/task: UpdateStatus: %w", err)
	}
	return t, nil
}

func (r *TaskRepo) BulkUpdateStatus(ctx context.Context, ids []uuid.UUID, status domain.TaskStatus) ([]*domain.Task, error) {
	const q = `
		UPDATE tasks SET status = $1, updated_at = NOW()
		WHERE id = ANY($2)
		RETURNING ` + taskColumns
	rows, err := r.pool.Query(ctx, q, status, ids)
	if err != nil {
		return nil, fmt.Errorf("postgres/task: BulkUpdateStatus: %w", err)
	}
	defer rows.Close()

	var tasks []*domain.Task
	for rows.Next() {
		var t domain.Task
		if err := rows.Scan(
			&t.ID, &t.FeatureID, &t.UserStoryID, &t.Name, &t.Description,
			&t.TestingCriteria, &t.Status, &t.OrderIndex, &t.CreatedAt, &t.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("postgres/task: BulkUpdateStatus: scan: %w", err)
		}
		tasks = append(tasks, &t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("postgres/task: BulkUpdateStatus: rows: %w", err)
	}
	return tasks, nil
}

func (r *TaskRepo) Move(ctx context.Context, id uuid.UUID, featureID uuid.UUID, targetIndex int) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("postgres/task: Move: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var storedFeatureID uuid.UUID
	var currentIndex int
	row := tx.QueryRow(ctx, `SELECT feature_id, order_index FROM tasks WHERE id = $1`, id)
	if err := row.Scan(&storedFeatureID, &currentIndex); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("postgres/task: Move: %w", ErrNotFound)
		}
		return fmt.Errorf("postgres/task: Move: fetch: %w", err)
	}

	rows, err := tx.Query(ctx, `
		SELECT id FROM tasks
		WHERE feature_id = $1 AND id != $2
		ORDER BY order_index ASC
	`, featureID, id)
	if err != nil {
		return fmt.Errorf("postgres/task: Move: query siblings: %w", err)
	}
	var siblings []uuid.UUID
	for rows.Next() {
		var sid uuid.UUID
		if err := rows.Scan(&sid); err != nil {
			rows.Close()
			return fmt.Errorf("postgres/task: Move: scan sibling: %w", err)
		}
		siblings = append(siblings, sid)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return fmt.Errorf("postgres/task: Move: siblings rows: %w", err)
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
		if _, err := tx.Exec(ctx, `UPDATE tasks SET order_index = $2, updated_at = NOW() WHERE id = $1`, sid, i+1); err != nil {
			return fmt.Errorf("postgres/task: Move: renumber: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("postgres/task: Move: commit: %w", err)
	}
	return nil
}

func (r *TaskRepo) Search(ctx context.Context, projectID *uuid.UUID, query string, limit, offset int) ([]*domain.TaskSearchResult, error) {
	const q = `
		SELECT t.id, t.feature_id, t.user_story_id, t.name, t.description, t.testing_criteria, t.status,
		       t.order_index, t.created_at, t.updated_at,
		       f.project_id, f.name AS feature_name
		FROM tasks t
		JOIN features f ON t.feature_id = f.id
		WHERE ($1::uuid IS NULL OR f.project_id = $1)
		  AND t.name ILIKE '%' || $2 || '%'
		ORDER BY f.project_id, t.order_index
		LIMIT $3 OFFSET $4`
	rows, err := r.pool.Query(ctx, q, projectID, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("postgres/task: Search: %w", err)
	}
	defer rows.Close()

	var results []*domain.TaskSearchResult
	for rows.Next() {
		var r domain.TaskSearchResult
		if err := rows.Scan(
			&r.ID, &r.FeatureID, &r.UserStoryID, &r.Name, &r.Description, &r.TestingCriteria, &r.Status,
			&r.OrderIndex, &r.CreatedAt, &r.UpdatedAt,
			&r.ProjectID, &r.FeatureName,
		); err != nil {
			return nil, fmt.Errorf("postgres/task: Search: scan: %w", err)
		}
		results = append(results, &r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("postgres/task: Search: rows: %w", err)
	}
	return results, nil
}

func (r *TaskRepo) BulkReorder(ctx context.Context, featureID uuid.UUID, orderedIDs []uuid.UUID) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("postgres/task: BulkReorder: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	for i, id := range orderedIDs {
		ct, err := tx.Exec(ctx, `
			UPDATE tasks SET order_index = $3, updated_at = NOW()
			WHERE id = $1 AND feature_id = $2
		`, id, featureID, i+1)
		if err != nil {
			return fmt.Errorf("postgres/task: BulkReorder: update: %w", err)
		}
		if ct.RowsAffected() == 0 {
			return fmt.Errorf("postgres/task: BulkReorder: id %s not found in feature: %w", id, ErrNotFound)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("postgres/task: BulkReorder: commit: %w", err)
	}
	return nil
}
