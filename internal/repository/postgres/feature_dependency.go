package postgres

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/karlf/project-mcp-tracker/internal/domain"
)

type FeatureDependencyRepo struct{ pool *pgxpool.Pool }

func NewFeatureDependencyRepo(pool *pgxpool.Pool) *FeatureDependencyRepo {
	return &FeatureDependencyRepo{pool: pool}
}

func (r *FeatureDependencyRepo) Add(ctx context.Context, fromID, toID uuid.UUID, kind domain.DependencyKind) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO feature_dependencies (from_feature_id, to_feature_id, kind)
		 VALUES ($1, $2, $3)
		 ON CONFLICT DO NOTHING`,
		fromID, toID, string(kind),
	)
	if err != nil {
		return fmt.Errorf("feature_dependency/add: %w", err)
	}
	return nil
}

func (r *FeatureDependencyRepo) Remove(ctx context.Context, fromID, toID uuid.UUID) error {
	_, err := r.pool.Exec(ctx,
		`DELETE FROM feature_dependencies WHERE from_feature_id = $1 AND to_feature_id = $2`,
		fromID, toID,
	)
	if err != nil {
		return fmt.Errorf("feature_dependency/remove: %w", err)
	}
	return nil
}

func (r *FeatureDependencyRepo) ListByFeature(ctx context.Context, featureID uuid.UUID) ([]*domain.FeatureDependency, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT from_feature_id, to_feature_id, kind, created_at
		 FROM feature_dependencies
		 WHERE from_feature_id = $1 OR to_feature_id = $1
		 ORDER BY created_at`,
		featureID,
	)
	if err != nil {
		return nil, fmt.Errorf("feature_dependency/list_by_feature: %w", err)
	}
	defer rows.Close()
	return scanFeatureDeps(rows)
}

func (r *FeatureDependencyRepo) ListByProject(ctx context.Context, projectID uuid.UUID) ([]*domain.FeatureDependency, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT fd.from_feature_id, fd.to_feature_id, fd.kind, fd.created_at
		 FROM feature_dependencies fd
		 JOIN features f ON f.id = fd.from_feature_id
		 WHERE f.project_id = $1
		 ORDER BY fd.created_at`,
		projectID,
	)
	if err != nil {
		return nil, fmt.Errorf("feature_dependency/list_by_project: %w", err)
	}
	defer rows.Close()
	return scanFeatureDeps(rows)
}

func scanFeatureDeps(rows interface {
	Next() bool
	Scan(...any) error
	Err() error
}) ([]*domain.FeatureDependency, error) {
	var deps []*domain.FeatureDependency
	for rows.Next() {
		d := &domain.FeatureDependency{}
		var kind string
		if err := rows.Scan(&d.FromFeatureID, &d.ToFeatureID, &kind, &d.CreatedAt); err != nil {
			return nil, err
		}
		d.Kind = domain.DependencyKind(kind)
		deps = append(deps, d)
	}
	return deps, rows.Err()
}
