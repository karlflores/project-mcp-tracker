CREATE TABLE tasks (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    feature_id  UUID        NOT NULL REFERENCES features (id) ON DELETE CASCADE,
    name        TEXT        NOT NULL,
    description TEXT        NOT NULL DEFAULT '',
    status      TEXT        NOT NULL DEFAULT 'not_started'
                            CHECK (status IN ('not_started', 'in_progress', 'completed', 'failed')),
    order_index INTEGER     NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_tasks_feature_id    ON tasks (feature_id);
CREATE INDEX idx_tasks_order         ON tasks (feature_id, order_index);
CREATE INDEX idx_tasks_feature_status ON tasks (feature_id, status);
