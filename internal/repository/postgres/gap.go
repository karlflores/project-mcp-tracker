package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/karlf/project-mcp-tracker/internal/domain"
)

const gapColumns = `id, project_id, title, description, kind, status, priority, source,
	feature_id, task_id, user_story_id, epic_id, created_at, updated_at`

type GapRepo struct{ pool *pgxpool.Pool }

func NewGapRepo(pool *pgxpool.Pool) *GapRepo { return &GapRepo{pool: pool} }

func (r *GapRepo) Create(ctx context.Context, projectID uuid.UUID, in domain.CreateGapInput) (*domain.Gap, error) {
	kind := in.Kind
	if kind == "" {
		kind = domain.GapKindUnknown
	}
	priority := in.Priority
	if priority == "" {
		priority = domain.GapPriorityMedium
	}
	source := in.Source
	if source == "" {
		source = "agent"
	}
	row := r.pool.QueryRow(ctx,
		`INSERT INTO gaps (project_id, title, description, kind, status, priority, source,
		                   feature_id, task_id, user_story_id, epic_id)
		 VALUES ($1,$2,$3,$4,'open',$5,$6,$7,$8,$9,$10)
		 RETURNING `+gapColumns,
		projectID, in.Title, in.Description, string(kind), string(priority), source,
		in.FeatureID, in.TaskID, in.UserStoryID, in.EpicID,
	)
	g, err := scanGap(row)
	if err != nil {
		return nil, fmt.Errorf("postgres/gap: Create: %w", err)
	}
	return g, nil
}

func (r *GapRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Gap, error) {
	row := r.pool.QueryRow(ctx, `SELECT `+gapColumns+` FROM gaps WHERE id = $1`, id)
	g, err := scanGap(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("postgres/gap: GetByID: %w", ErrNotFound)
		}
		return nil, fmt.Errorf("postgres/gap: GetByID: %w", err)
	}
	return g, nil
}

func (r *GapRepo) ListByProject(ctx context.Context, projectID uuid.UUID, filter domain.GapFilter, limit, offset int) ([]*domain.Gap, error) {
	if limit <= 0 || limit > 1000 {
		limit = 100
	}
	where := []string{"project_id = $1"}
	args := []any{projectID}
	n := 2
	if filter.Status != nil {
		where = append(where, fmt.Sprintf("status = $%d", n))
		args = append(args, string(*filter.Status))
		n++
	}
	if filter.Kind != nil {
		where = append(where, fmt.Sprintf("kind = $%d", n))
		args = append(args, string(*filter.Kind))
		n++
	}
	if filter.Priority != nil {
		where = append(where, fmt.Sprintf("priority = $%d", n))
		args = append(args, string(*filter.Priority))
		n++
	}
	if filter.FeatureID != nil {
		where = append(where, fmt.Sprintf("feature_id = $%d", n))
		args = append(args, *filter.FeatureID)
		n++
	}
	if filter.EpicID != nil {
		where = append(where, fmt.Sprintf("epic_id = $%d", n))
		args = append(args, *filter.EpicID)
		n++
	}
	args = append(args, limit, offset)
	q := fmt.Sprintf(`SELECT %s FROM gaps WHERE %s ORDER BY priority DESC, created_at DESC LIMIT $%d OFFSET $%d`,
		gapColumns, strings.Join(where, " AND "), n, n+1)
	rows, err := r.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, fmt.Errorf("postgres/gap: ListByProject: %w", err)
	}
	defer rows.Close()
	var gaps []*domain.Gap
	for rows.Next() {
		g, err := scanGap(rows)
		if err != nil {
			return nil, fmt.Errorf("postgres/gap: ListByProject: scan: %w", err)
		}
		gaps = append(gaps, g)
	}
	return gaps, rows.Err()
}

func (r *GapRepo) Update(ctx context.Context, id uuid.UUID, in domain.UpdateGapInput) (*domain.Gap, error) {
	row := r.pool.QueryRow(ctx,
		`UPDATE gaps SET title=$2, description=$3, kind=$4, status=$5, priority=$6,
		                 feature_id=$7, task_id=$8, user_story_id=$9, epic_id=$10,
		                 updated_at=$11
		 WHERE id=$1 RETURNING `+gapColumns,
		id, in.Title, in.Description, string(in.Kind), string(in.Status), string(in.Priority),
		in.FeatureID, in.TaskID, in.UserStoryID, in.EpicID, time.Now(),
	)
	g, err := scanGap(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("postgres/gap: Update: %w", ErrNotFound)
		}
		return nil, fmt.Errorf("postgres/gap: Update: %w", err)
	}
	return g, nil
}

func (r *GapRepo) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM gaps WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("postgres/gap: Delete: %w", err)
	}
	return nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanGap(s rowScanner) (*domain.Gap, error) {
	g := &domain.Gap{}
	var kind, status, priority string
	err := s.Scan(
		&g.ID, &g.ProjectID, &g.Title, &g.Description,
		&kind, &status, &priority, &g.Source,
		&g.FeatureID, &g.TaskID, &g.UserStoryID, &g.EpicID,
		&g.CreatedAt, &g.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	g.Kind = domain.GapKind(kind)
	g.Status = domain.GapStatus(status)
	g.Priority = domain.GapPriority(priority)
	return g, nil
}
