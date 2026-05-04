CREATE TABLE tech_stack_entries (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id  UUID        NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    concern     TEXT        NOT NULL,
    choice      TEXT        NOT NULL,
    rationale   TEXT        NOT NULL DEFAULT '',
    order_index INTEGER     NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_tech_stack_project_id ON tech_stack_entries (project_id);
CREATE INDEX idx_tech_stack_order      ON tech_stack_entries (project_id, order_index);
