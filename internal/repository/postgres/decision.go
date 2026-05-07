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

// DecisionRepo implements repository.DecisionRepository using Postgres.
type DecisionRepo struct {
	pool *pgxpool.Pool
}

// NewDecisionRepo creates a new DecisionRepo.
func NewDecisionRepo(pool *pgxpool.Pool) *DecisionRepo {
	return &DecisionRepo{pool: pool}
}

const decisionColumns = `id, project_id, title, description, status, outcome, rationale, order_index, created_at, updated_at`

func scanDecision(row pgx.Row) (*domain.Decision, error) {
	var d domain.Decision
	err := row.Scan(
		&d.ID,
		&d.ProjectID,
		&d.Title,
		&d.Description,
		&d.Status,
		&d.Outcome,
		&d.Rationale,
		&d.OrderIndex,
		&d.CreatedAt,
		&d.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &d, nil
}

func (r *DecisionRepo) Create(ctx context.Context, projectID uuid.UUID, input domain.CreateDecisionInput) (*domain.Decision, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("postgres/decision: Create: begin: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var orderIndex int
	row := tx.QueryRow(ctx, `SELECT COALESCE(MAX(order_index), 0) + 1 FROM decisions WHERE project_id = $1`, projectID)
	if err := row.Scan(&orderIndex); err != nil {
		return nil, fmt.Errorf("postgres/decision: Create: max order: %w", err)
	}

	const q = `
		INSERT INTO decisions (project_id, title, description, status, order_index)
		VALUES ($1, $2, $3, 'open', $4)
		RETURNING ` + decisionColumns
	row2 := tx.QueryRow(ctx, q, projectID, input.Title, input.Description, orderIndex)
	d, err := scanDecision(row2)
	if err != nil {
		return nil, fmt.Errorf("postgres/decision: Create: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("postgres/decision: Create: commit: %w", err)
	}
	return d, nil
}

func (r *DecisionRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Decision, error) {
	const q = `SELECT ` + decisionColumns + ` FROM decisions WHERE id = $1`
	row := r.pool.QueryRow(ctx, q, id)
	d, err := scanDecision(row)
	if err != nil {
		return nil, fmt.Errorf("postgres/decision: GetByID: %w", err)
	}
	return d, nil
}

func (r *DecisionRepo) ListByProject(ctx context.Context, projectID uuid.UUID, status *domain.DecisionStatus) ([]*domain.Decision, error) {
	var (
		rows pgx.Rows
		err  error
	)
	if status != nil {
		const q = `SELECT ` + decisionColumns + ` FROM decisions WHERE project_id = $1 AND status = $2 ORDER BY order_index ASC LIMIT 1000`
		rows, err = r.pool.Query(ctx, q, projectID, *status)
	} else {
		const q = `SELECT ` + decisionColumns + ` FROM decisions WHERE project_id = $1 ORDER BY order_index ASC LIMIT 1000`
		rows, err = r.pool.Query(ctx, q, projectID)
	}
	if err != nil {
		return nil, fmt.Errorf("postgres/decision: ListByProject: %w", err)
	}
	defer rows.Close()

	var decisions []*domain.Decision
	for rows.Next() {
		var d domain.Decision
		if err := rows.Scan(&d.ID, &d.ProjectID, &d.Title, &d.Description, &d.Status, &d.Outcome, &d.Rationale, &d.OrderIndex, &d.CreatedAt, &d.UpdatedAt); err != nil {
			return nil, fmt.Errorf("postgres/decision: ListByProject: scan: %w", err)
		}
		decisions = append(decisions, &d)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("postgres/decision: ListByProject: rows: %w", err)
	}
	return decisions, nil
}

func (r *DecisionRepo) Update(ctx context.Context, id uuid.UUID, input domain.CreateDecisionInput) (*domain.Decision, error) {
	const q = `
		UPDATE decisions SET title = $2, description = $3, updated_at = NOW()
		WHERE id = $1
		RETURNING ` + decisionColumns
	row := r.pool.QueryRow(ctx, q, id, input.Title, input.Description)
	d, err := scanDecision(row)
	if err != nil {
		return nil, fmt.Errorf("postgres/decision: Update: %w", err)
	}
	return d, nil
}

func (r *DecisionRepo) Delete(ctx context.Context, id uuid.UUID) error {
	ct, err := r.pool.Exec(ctx, `DELETE FROM decisions WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("postgres/decision: Delete: %w", err)
	}
	if ct.RowsAffected() == 0 {
		return fmt.Errorf("postgres/decision: Delete: %w", ErrNotFound)
	}
	return nil
}

func (r *DecisionRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.DecisionStatus, outcome, rationale *string) (*domain.Decision, error) {
	const q = `
		UPDATE decisions SET status = $2, outcome = $3, rationale = $4, updated_at = NOW()
		WHERE id = $1
		RETURNING ` + decisionColumns
	row := r.pool.QueryRow(ctx, q, id, status, outcome, rationale)
	d, err := scanDecision(row)
	if err != nil {
		return nil, fmt.Errorf("postgres/decision: UpdateStatus: %w", err)
	}
	return d, nil
}
