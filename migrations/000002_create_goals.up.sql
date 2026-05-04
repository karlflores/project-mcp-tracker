CREATE TABLE project_goals (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id  UUID        NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    description TEXT        NOT NULL,
    achieved    BOOLEAN     NOT NULL DEFAULT FALSE,
    order_index INTEGER     NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_project_goals_project_id ON project_goals (project_id);
CREATE INDEX idx_project_goals_order      ON project_goals (project_id, order_index);
