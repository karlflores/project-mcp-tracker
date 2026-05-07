package postgres

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/karlf/project-mcp-tracker/internal/domain"
)

type TaskDependencyRepo struct{ pool *pgxpool.Pool }

func NewTaskDependencyRepo(pool *pgxpool.Pool) *TaskDependencyRepo {
	return &TaskDependencyRepo{pool: pool}
}

func (r *TaskDependencyRepo) Add(ctx context.Context, fromID, toID uuid.UUID, kind domain.DependencyKind) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO task_dependencies (from_task_id, to_task_id, kind)
		 VALUES ($1, $2, $3)
		 ON CONFLICT DO NOTHING`,
		fromID, toID, string(kind),
	)
	if err != nil {
		return fmt.Errorf("task_dependency/add: %w", err)
	}
	return nil
}

func (r *TaskDependencyRepo) Remove(ctx context.Context, fromID, toID uuid.UUID) error {
	_, err := r.pool.Exec(ctx,
		`DELETE FROM task_dependencies WHERE from_task_id = $1 AND to_task_id = $2`,
		fromID, toID,
	)
	if err != nil {
		return fmt.Errorf("task_dependency/remove: %w", err)
	}
	return nil
}

func (r *TaskDependencyRepo) ListByTask(ctx context.Context, taskID uuid.UUID) ([]*domain.TaskDependency, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT from_task_id, to_task_id, kind, created_at
		 FROM task_dependencies
		 WHERE from_task_id = $1 OR to_task_id = $1
		 ORDER BY created_at`,
		taskID,
	)
	if err != nil {
		return nil, fmt.Errorf("task_dependency/list_by_task: %w", err)
	}
	defer rows.Close()
	return scanTaskDeps(rows)
}

func (r *TaskDependencyRepo) ListByFeature(ctx context.Context, featureID uuid.UUID) ([]*domain.TaskDependency, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT td.from_task_id, td.to_task_id, td.kind, td.created_at
		 FROM task_dependencies td
		 JOIN tasks t ON t.id = td.from_task_id
		 WHERE t.feature_id = $1
		 ORDER BY td.created_at`,
		featureID,
	)
	if err != nil {
		return nil, fmt.Errorf("task_dependency/list_by_feature: %w", err)
	}
	defer rows.Close()
	return scanTaskDeps(rows)
}

func scanTaskDeps(rows interface {
	Next() bool
	Scan(...any) error
	Err() error
}) ([]*domain.TaskDependency, error) {
	var deps []*domain.TaskDependency
	for rows.Next() {
		d := &domain.TaskDependency{}
		var kind string
		if err := rows.Scan(&d.FromTaskID, &d.ToTaskID, &kind, &d.CreatedAt); err != nil {
			return nil, err
		}
		d.Kind = domain.DependencyKind(kind)
		deps = append(deps, d)
	}
	return deps, rows.Err()
}
