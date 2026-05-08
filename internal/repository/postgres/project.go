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

// ProjectRepo implements repository.ProjectRepository using Postgres.
type ProjectRepo struct {
	pool *pgxpool.Pool
}

// NewProjectRepo creates a new ProjectRepo.
func NewProjectRepo(pool *pgxpool.Pool) *ProjectRepo {
	return &ProjectRepo{pool: pool}
}

const projectColumns = `id, name, description, status, default_branch, working_branch,
	definition_of_done, definition_of_ready, created_at, updated_at`

func scanProject(row pgx.Row) (*domain.Project, error) {
	var p domain.Project
	err := row.Scan(
		&p.ID,
		&p.Name,
		&p.Description,
		&p.Status,
		&p.DefaultBranch,
		&p.WorkingBranch,
		&p.DefinitionOfDone,
		&p.DefinitionOfReady,
		&p.CreatedAt,
		&p.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &p, nil
}

func (r *ProjectRepo) Create(ctx context.Context, input domain.CreateProjectInput) (*domain.Project, error) {
	status := input.Status
	if status == "" {
		status = domain.ProjectStatusPlanning
	}
	const q = `
		INSERT INTO projects (name, description, status, default_branch, definition_of_done, definition_of_ready)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING ` + projectColumns
	row := r.pool.QueryRow(ctx, q,
		input.Name,
		input.Description,
		status,
		input.DefaultBranch,
		input.DefinitionOfDone,
		input.DefinitionOfReady,
	)
	p, err := scanProject(row)
	if err != nil {
		return nil, fmt.Errorf("postgres/project: Create: %w", err)
	}
	return p, nil
}

func (r *ProjectRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Project, error) {
	const q = `SELECT ` + projectColumns + ` FROM projects WHERE id = $1`
	row := r.pool.QueryRow(ctx, q, id)
	p, err := scanProject(row)
	if err != nil {
		return nil, fmt.Errorf("postgres/project: GetByID: %w", err)
	}
	return p, nil
}

func (r *ProjectRepo) List(ctx context.Context, status *domain.ProjectStatus, limit, offset int) ([]*domain.Project, error) {
	var (
		rows pgx.Rows
		err  error
	)
	if status != nil {
		const q = `SELECT ` + projectColumns + ` FROM projects WHERE status = $1 ORDER BY created_at ASC LIMIT $2 OFFSET $3`
		rows, err = r.pool.Query(ctx, q, *status, limit, offset)
	} else {
		const q = `SELECT ` + projectColumns + ` FROM projects ORDER BY created_at ASC LIMIT $1 OFFSET $2`
		rows, err = r.pool.Query(ctx, q, limit, offset)
	}
	if err != nil {
		return nil, fmt.Errorf("postgres/project: List: %w", err)
	}
	defer rows.Close()

	var projects []*domain.Project
	for rows.Next() {
		var p domain.Project
		if err := rows.Scan(
			&p.ID, &p.Name, &p.Description, &p.Status,
			&p.DefaultBranch, &p.WorkingBranch,
			&p.DefinitionOfDone, &p.DefinitionOfReady,
			&p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("postgres/project: List: scan: %w", err)
		}
		projects = append(projects, &p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("postgres/project: List: rows: %w", err)
	}
	return projects, nil
}

func (r *ProjectRepo) Update(ctx context.Context, id uuid.UUID, input domain.UpdateProjectInput) (*domain.Project, error) {
	const q = `
		UPDATE projects
		SET name = $2, description = $3, status = $4, default_branch = $5,
		    definition_of_done = $6, definition_of_ready = $7, updated_at = NOW()
		WHERE id = $1
		RETURNING ` + projectColumns
	row := r.pool.QueryRow(ctx, q,
		id,
		input.Name,
		input.Description,
		input.Status,
		input.DefaultBranch,
		input.DefinitionOfDone,
		input.DefinitionOfReady,
	)
	p, err := scanProject(row)
	if err != nil {
		return nil, fmt.Errorf("postgres/project: Update: %w", err)
	}
	return p, nil
}

func (r *ProjectRepo) Delete(ctx context.Context, id uuid.UUID) error {
	const q = `DELETE FROM projects WHERE id = $1`
	ct, err := r.pool.Exec(ctx, q, id)
	if err != nil {
		return fmt.Errorf("postgres/project: Delete: %w", err)
	}
	if ct.RowsAffected() == 0 {
		return fmt.Errorf("postgres/project: Delete: %w", ErrNotFound)
	}
	return nil
}

func (r *ProjectRepo) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.ProjectStatus) (*domain.Project, error) {
	const q = `
		UPDATE projects SET status = $2, updated_at = NOW()
		WHERE id = $1
		RETURNING ` + projectColumns
	row := r.pool.QueryRow(ctx, q, id, status)
	p, err := scanProject(row)
	if err != nil {
		return nil, fmt.Errorf("postgres/project: UpdateStatus: %w", err)
	}
	return p, nil
}

func (r *ProjectRepo) UpdateWorkingBranch(ctx context.Context, id uuid.UUID, branch *string) (*domain.Project, error) {
	const q = `
		UPDATE projects SET working_branch = $2, updated_at = NOW()
		WHERE id = $1
		RETURNING ` + projectColumns
	row := r.pool.QueryRow(ctx, q, id, branch)
	p, err := scanProject(row)
	if err != nil {
		return nil, fmt.Errorf("postgres/project: UpdateWorkingBranch: %w", err)
	}
	return p, nil
}

func (r *ProjectRepo) ExistsByName(ctx context.Context, name string) (bool, error) {
	var exists bool
	const q = `SELECT EXISTS(SELECT 1 FROM projects WHERE name = $1)`
	if err := r.pool.QueryRow(ctx, q, name).Scan(&exists); err != nil {
		return false, fmt.Errorf("postgres/project: ExistsByName: %w", err)
	}
	return exists, nil
}
