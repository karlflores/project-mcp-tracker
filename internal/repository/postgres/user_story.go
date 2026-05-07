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

// UserStoryRepo implements repository.UserStoryRepository using Postgres.
type UserStoryRepo struct {
	pool *pgxpool.Pool
}

// NewUserStoryRepo creates a new UserStoryRepo.
func NewUserStoryRepo(pool *pgxpool.Pool) *UserStoryRepo {
	return &UserStoryRepo{pool: pool}
}

const userStoryColumns = `id, feature_id, title, description, acceptance_criteria, order_index, created_at, updated_at`

func scanUserStory(row pgx.Row) (*domain.UserStory, error) {
	var s domain.UserStory
	err := row.Scan(
		&s.ID,
		&s.FeatureID,
		&s.Title,
		&s.Description,
		&s.AcceptanceCriteria,
		&s.OrderIndex,
		&s.CreatedAt,
		&s.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &s, nil
}

func (r *UserStoryRepo) Create(ctx context.Context, featureID uuid.UUID, input domain.CreateUserStoryInput) (*domain.UserStory, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("postgres/user_story: Create: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var orderIndex int
	if input.OrderIndex != nil {
		orderIndex = *input.OrderIndex
		if _, err := tx.Exec(ctx, `
			UPDATE user_stories SET order_index = order_index + 1
			WHERE feature_id = $1 AND order_index >= $2
		`, featureID, orderIndex); err != nil {
			return nil, fmt.Errorf("postgres/user_story: Create: shift: %w", err)
		}
	} else {
		row := tx.QueryRow(ctx, `SELECT COALESCE(MAX(order_index), 0) + 1 FROM user_stories WHERE feature_id = $1`, featureID)
		if err := row.Scan(&orderIndex); err != nil {
			return nil, fmt.Errorf("postgres/user_story: Create: max order: %w", err)
		}
	}

	const q = `
		INSERT INTO user_stories (feature_id, title, description, acceptance_criteria, order_index)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING ` + userStoryColumns
	row := tx.QueryRow(ctx, q, featureID, input.Title, input.Description, input.AcceptanceCriteria, orderIndex)
	s, err := scanUserStory(row)
	if err != nil {
		return nil, fmt.Errorf("postgres/user_story: Create: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("postgres/user_story: Create: commit: %w", err)
	}
	return s, nil
}

func (r *UserStoryRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.UserStory, error) {
	const q = `SELECT ` + userStoryColumns + ` FROM user_stories WHERE id = $1`
	row := r.pool.QueryRow(ctx, q, id)
	s, err := scanUserStory(row)
	if err != nil {
		return nil, fmt.Errorf("postgres/user_story: GetByID: %w", err)
	}
	return s, nil
}

func (r *UserStoryRepo) ListByFeature(ctx context.Context, featureID uuid.UUID) ([]*domain.UserStory, error) {
	const q = `SELECT ` + userStoryColumns + ` FROM user_stories WHERE feature_id = $1 ORDER BY order_index ASC LIMIT 1000`
	rows, err := r.pool.Query(ctx, q, featureID)
	if err != nil {
		return nil, fmt.Errorf("postgres/user_story: ListByFeature: %w", err)
	}
	defer rows.Close()

	var stories []*domain.UserStory
	for rows.Next() {
		var s domain.UserStory
		if err := rows.Scan(&s.ID, &s.FeatureID, &s.Title, &s.Description, &s.AcceptanceCriteria, &s.OrderIndex, &s.CreatedAt, &s.UpdatedAt); err != nil {
			return nil, fmt.Errorf("postgres/user_story: ListByFeature: scan: %w", err)
		}
		stories = append(stories, &s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("postgres/user_story: ListByFeature: rows: %w", err)
	}
	return stories, nil
}

func (r *UserStoryRepo) Update(ctx context.Context, id uuid.UUID, input domain.UpdateUserStoryInput) (*domain.UserStory, error) {
	const q = `
		UPDATE user_stories
		SET title = $2, description = $3, acceptance_criteria = $4, updated_at = NOW()
		WHERE id = $1
		RETURNING ` + userStoryColumns
	row := r.pool.QueryRow(ctx, q, id, input.Title, input.Description, input.AcceptanceCriteria)
	s, err := scanUserStory(row)
	if err != nil {
		return nil, fmt.Errorf("postgres/user_story: Update: %w", err)
	}
	return s, nil
}

func (r *UserStoryRepo) Delete(ctx context.Context, id uuid.UUID) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("postgres/user_story: Delete: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var featureID uuid.UUID
	var orderIndex int
	row := tx.QueryRow(ctx, `SELECT feature_id, order_index FROM user_stories WHERE id = $1`, id)
	if err := row.Scan(&featureID, &orderIndex); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("postgres/user_story: Delete: %w", ErrNotFound)
		}
		return fmt.Errorf("postgres/user_story: Delete: fetch: %w", err)
	}

	if _, err := tx.Exec(ctx, `DELETE FROM user_stories WHERE id = $1`, id); err != nil {
		return fmt.Errorf("postgres/user_story: Delete: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		UPDATE user_stories SET order_index = order_index - 1
		WHERE feature_id = $1 AND order_index > $2
	`, featureID, orderIndex); err != nil {
		return fmt.Errorf("postgres/user_story: Delete: reorder: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("postgres/user_story: Delete: commit: %w", err)
	}
	return nil
}

func (r *UserStoryRepo) Move(ctx context.Context, id uuid.UUID, targetIndex int) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("postgres/user_story: Move: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var featureID uuid.UUID
	row := tx.QueryRow(ctx, `SELECT feature_id FROM user_stories WHERE id = $1`, id)
	if err := row.Scan(&featureID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("postgres/user_story: Move: %w", ErrNotFound)
		}
		return fmt.Errorf("postgres/user_story: Move: fetch: %w", err)
	}

	rows, err := tx.Query(ctx, `
		SELECT id FROM user_stories
		WHERE feature_id = $1 AND id != $2
		ORDER BY order_index ASC
	`, featureID, id)
	if err != nil {
		return fmt.Errorf("postgres/user_story: Move: query siblings: %w", err)
	}
	var siblings []uuid.UUID
	for rows.Next() {
		var sid uuid.UUID
		if err := rows.Scan(&sid); err != nil {
			rows.Close()
			return fmt.Errorf("postgres/user_story: Move: scan sibling: %w", err)
		}
		siblings = append(siblings, sid)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return fmt.Errorf("postgres/user_story: Move: siblings rows: %w", err)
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
		if _, err := tx.Exec(ctx, `UPDATE user_stories SET order_index = $2, updated_at = NOW() WHERE id = $1`, sid, i+1); err != nil {
			return fmt.Errorf("postgres/user_story: Move: renumber: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("postgres/user_story: Move: commit: %w", err)
	}
	return nil
}

func (r *UserStoryRepo) BulkReorder(ctx context.Context, featureID uuid.UUID, orderedIDs []uuid.UUID) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("postgres/user_story: BulkReorder: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	for i, id := range orderedIDs {
		ct, err := tx.Exec(ctx, `
			UPDATE user_stories SET order_index = $3, updated_at = NOW()
			WHERE id = $1 AND feature_id = $2
		`, id, featureID, i+1)
		if err != nil {
			return fmt.Errorf("postgres/user_story: BulkReorder: update: %w", err)
		}
		if ct.RowsAffected() == 0 {
			return fmt.Errorf("postgres/user_story: BulkReorder: id %s not found in feature: %w", id, ErrNotFound)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("postgres/user_story: BulkReorder: commit: %w", err)
	}
	return nil
}
