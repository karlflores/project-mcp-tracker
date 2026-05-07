CREATE TABLE task_dependencies (
    from_task_id UUID NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    to_task_id   UUID NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    kind         TEXT NOT NULL DEFAULT 'blocks' CHECK (kind IN ('blocks','relates_to')),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (from_task_id, to_task_id),
    CHECK (from_task_id <> to_task_id)
);
CREATE INDEX idx_task_deps_from ON task_dependencies(from_task_id);
CREATE INDEX idx_task_deps_to   ON task_dependencies(to_task_id);
