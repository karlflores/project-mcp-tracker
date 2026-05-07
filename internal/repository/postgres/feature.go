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

// FeatureRepo implements repository.FeatureRepository using Postgres.
type FeatureRepo struct {
	pool *pgxpool.Pool
}

// NewFeatureRepo creates a new FeatureRepo.
func NewFeatureRepo(pool *pgxpool.Pool) *FeatureRepo {
	return &FeatureRepo{pool: pool}
}

const featureColumns = `id, project_id, epic_id, type, name, description, status, scope,
	success_criteria, testing_criteria, notes, order_index,
	branch_name, base_branch, commit_hash, created_at, updated_at`

func scanFeature(row pgx.Row) (*domain.Feature, error) {
	var f domain.Feature
	err := row.Scan(
		&f.ID,
		&f.ProjectID,
		&f.EpicID,
		&f.Type,
		&f.Name,
		&f.Description,
		&f.Status,
		&f.Scope,
		&f.SuccessCriteria,
		&f.TestingCriteria,
		&f.Notes,
		&f.OrderIndex,
		&f.BranchName,
		&f.BaseBranch,
		&f.CommitHash,
		&f.CreatedAt,
		&f.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &f, nil
}

func (r *FeatureRepo) Create(ctx context.Context, projectID uuid.UUID, input domain.CreateFeatureInput) (*domain.Feature, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("postgres/feature: Create: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var orderIndex int
	if input.OrderIndex != nil {
		orderIndex = *input.OrderIndex
		if _, err := tx.Exec(ctx, `
			UPDATE features SET order_index = order_index + 1
			WHERE project_id = $1 AND order_index >= $2
		`, projectID, orderIndex); err != nil {
			return nil, fmt.Errorf("postgres/feature: Create: shift: %w", err)
		}
	} else {
		row := tx.QueryRow(ctx, `SELECT COALESCE(MAX(order_index), 0) + 1 FROM features WHERE project_id = $1`, projectID)
		if err := row.Scan(&orderIndex); err != nil {
			return nil, fmt.Errorf("postgres/feature: Create: max order: %w", err)
		}
	}

	const q = `
		INSERT INTO features (project_id, epic_id, type, name, description, status, scope,
		                      success_criteria, testing_criteria, notes, order_index)
		VALUES ($1, $2, $3, $4, $5, 'not_started', $6, $7, $8, $9, $10)
		RETURNING ` + featureColumns
	row := tx.QueryRow(ctx, q,
		projectID,
		input.EpicID,
		input.Type,
		input.Name,
		input.Description,
		input.Scope,
		input.SuccessCriteria,
		input.TestingCriteria,
		input.Notes,
		orderIndex,
	)
	f, err := scanFeature(row)
	if err != nil {
		return nil, fmt.Errorf("postgres/feature: Create: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("postgres/feature: Create: commit: %w", err)
	}
	return f, nil
}

func (r *FeatureRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Feature, error) {
	const q = `SELECT ` + featureColumns + ` FROM features WHERE id = $1`
	row := r.pool.QueryRow(ctx, q, id)
	f, err := scanFeature(row)
	if err != nil {
		return nil, fmt.Errorf("postgres/feature: GetByID: %w", err)
	}
	return f, nil
}

func (r *FeatureRepo) ListByProject(ctx context.Context, projectID uuid.UUID, epicID *uuid.UUID, status *domain.FeatureStatus, ftype *domain.FeatureType) ([]*domain.Feature, error) {
	args := []any{projectID}
	conds := []string{"project_id = $1"}
	argIdx := 2

	if epicID != nil {
		conds = append(conds, fmt.Sprintf("epic_id = $%d", argIdx))
		args = append(args, *epicID)
		argIdx++
	}
	if status != nil {
		conds = append(conds, fmt.Sprintf("status = $%d", argIdx))
		args = append(args, *status)
		argIdx++
	}
	if ftype != nil {
		conds = append(conds, fmt.Sprintf("type = $%d", argIdx))
		args = append(args, *ftype)
	}

	q := `SELECT ` + featureColumns + ` FROM features WHERE ` + strings.Join(conds, " AND ") + ` ORDER BY order_index ASC LIMIT 1000`
	rows, err := r.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("postgres/feature: ListByProject: %w", err)
	}
	defer rows.Close()

	var features []*domain.Feature
	for rows.Next() {
		var f domain.Feature
		if err := rows.Scan(
			&f.ID, &f.ProjectID, &f.EpicID, &f.Type, &f.Name, &f.Description, &f.Status, &f.Scope,
			&f.SuccessCriteria, &f.TestingCriteria, &f.Notes, &f.OrderIndex,
			&f.BranchName, &f.BaseBranch, &f.CommitHash, &f.CreatedAt, &f.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("postgres/feature: ListByProject: scan: %w", err)
		}
		features = append(features, &f)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("postgres/feature: ListByProject: rows: %w", err)
	}
	return features, nil
}

func (r *FeatureRepo) Update(ctx context.Context, id uuid.UUID, input domain.UpdateFeatureInput) (*domain.Feature, error) {
	const q = `
		UPDATE features
		SET epic_id = $2, type = $3, name = $4, description = $5, scope = $6,
		    success_criteria = $7, testing_criteria = $8, notes = $9, updated_at = NOW()
		WHERE id = $1
		RETURNING ` + featureColumns
	row := r.pool.QueryRow(ctx, q,
		id,
		input.EpicID,
		input.Type,
		input.Name,
		input.Description,
		input.Scope,
		input.SuccessCriteria,
		input.TestingCriteria,
		input.Notes,
	)
	f, err := scanFeature(row)
	if err != nil {
		return nil, fmt.Errorf("postgres/feature: Update: %w", err)
	}
	return f, nil
}

func (r *FeatureRepo) Delete(ctx context.Context, id uuid.UUID) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("postgres/feature: Delete: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var projectID uuid.UUID
	var orderIndex int
	row := tx.QueryRow(ctx, `SELECT project_id, order_index FROM features WHERE id = $1`, id)
	if err := row.Scan(&projectID, &orderIndex); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("postgres/feature: Delete: %w", ErrNotFound)
		}
		return fmt.Errorf("postgres/feature: Delete: fetch: %w", err)
	}

	if _, err := tx.Exec(ctx, `DELETE FROM features WHERE id = $1`, id); err != nil {
		return fmt.Errorf("postgres/feature: Delete: %w", err)
	}

	if _, err := tx.Exec(ctx, `
		UPDATE features SET order_index = order_index - 1
		WHERE project_id = $1 AND order_index > $2
	`, projectID, orderIndex); err != nil {
		return fmt.Errorf("postgres/feature: Delete: reorder: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("postgres/feature: Delete: commit: %w", err)
	}
	return nil
}

func (r *FeatureRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.FeatureStatus) (*domain.Feature, error) {
	const q = `UPDATE features SET status = $2, updated_at = NOW() WHERE id = $1 RETURNING ` + featureColumns
	row := r.pool.QueryRow(ctx, q, id, status)
	f, err := scanFeature(row)
	if err != nil {
		return nil, fmt.Errorf("postgres/feature: UpdateStatus: %w", err)
	}
	return f, nil
}

func (r *FeatureRepo) UpdateBranch(ctx context.Context, id uuid.UUID, branchName, baseBranch *string) (*domain.Feature, error) {
	const q = `
		UPDATE features SET branch_name = $2, base_branch = $3, updated_at = NOW()
		WHERE id = $1
		RETURNING ` + featureColumns
	row := r.pool.QueryRow(ctx, q, id, branchName, baseBranch)
	f, err := scanFeature(row)
	if err != nil {
		return nil, fmt.Errorf("postgres/feature: UpdateBranch: %w", err)
	}
	return f, nil
}

func (r *FeatureRepo) UpdateCommit(ctx context.Context, id uuid.UUID, commitHash string) (*domain.Feature, error) {
	const q = `UPDATE features SET commit_hash = $2, updated_at = NOW() WHERE id = $1 RETURNING ` + featureColumns
	row := r.pool.QueryRow(ctx, q, id, commitHash)
	f, err := scanFeature(row)
	if err != nil {
		return nil, fmt.Errorf("postgres/feature: UpdateCommit: %w", err)
	}
	return f, nil
}

func (r *FeatureRepo) Move(ctx context.Context, id uuid.UUID, projectID uuid.UUID, targetIndex int) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("postgres/feature: Move: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	// Verify feature belongs to the given project.
	var storedProjectID uuid.UUID
	var currentIndex int
	row := tx.QueryRow(ctx, `SELECT project_id, order_index FROM features WHERE id = $1`, id)
	if err := row.Scan(&storedProjectID, &currentIndex); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("postgres/feature: Move: %w", ErrNotFound)
		}
		return fmt.Errorf("postgres/feature: Move: fetch: %w", err)
	}

	rows, err := tx.Query(ctx, `
		SELECT id FROM features
		WHERE project_id = $1 AND id != $2
		ORDER BY order_index ASC
	`, projectID, id)
	if err != nil {
		return fmt.Errorf("postgres/feature: Move: query siblings: %w", err)
	}
	var siblings []uuid.UUID
	for rows.Next() {
		var sid uuid.UUID
		if err := rows.Scan(&sid); err != nil {
			rows.Close()
			return fmt.Errorf("postgres/feature: Move: scan sibling: %w", err)
		}
		siblings = append(siblings, sid)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return fmt.Errorf("postgres/feature: Move: siblings rows: %w", err)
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
		if _, err := tx.Exec(ctx, `UPDATE features SET order_index = $2, updated_at = NOW() WHERE id = $1`, sid, i+1); err != nil {
			return fmt.Errorf("postgres/feature: Move: renumber: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("postgres/feature: Move: commit: %w", err)
	}
	return nil
}

func (r *FeatureRepo) Search(ctx context.Context, projectID *uuid.UUID, query string, limit, offset int) ([]*domain.Feature, error) {
	const q = `
		SELECT ` + featureColumns + `
		FROM features
		WHERE ($1::uuid IS NULL OR project_id = $1)
		  AND name ILIKE '%' || $2 || '%'
		ORDER BY project_id, order_index
		LIMIT $3 OFFSET $4`
	rows, err := r.pool.Query(ctx, q, projectID, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("postgres/feature: Search: %w", err)
	}
	defer rows.Close()

	var features []*domain.Feature
	for rows.Next() {
		f, err := scanFeature(rows)
		if err != nil {
			return nil, fmt.Errorf("postgres/feature: Search: scan: %w", err)
		}
		features = append(features, f)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("postgres/feature: Search: rows: %w", err)
	}
	return features, nil
}

func (r *FeatureRepo) BulkReorder(ctx context.Context, projectID uuid.UUID, orderedIDs []uuid.UUID) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("postgres/feature: BulkReorder: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	for i, id := range orderedIDs {
		ct, err := tx.Exec(ctx, `
			UPDATE features SET order_index = $3, updated_at = NOW()
			WHERE id = $1 AND project_id = $2
		`, id, projectID, i+1)
		if err != nil {
			return fmt.Errorf("postgres/feature: BulkReorder: update: %w", err)
		}
		if ct.RowsAffected() == 0 {
			return fmt.Errorf("postgres/feature: BulkReorder: id %s not found in project: %w", id, ErrNotFound)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("postgres/feature: BulkReorder: commit: %w", err)
	}
	return nil
}
