CREATE TABLE projects (
    id                  UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    name                TEXT        NOT NULL,
    description         TEXT        NOT NULL DEFAULT '',
    status              TEXT        NOT NULL DEFAULT 'planning'
                                    CHECK (status IN ('planning', 'active', 'on_hold', 'completed', 'archived')),
    default_branch      TEXT        NOT NULL DEFAULT 'main',
    working_branch      TEXT,
    definition_of_done  TEXT        NOT NULL DEFAULT '',
    definition_of_ready TEXT        NOT NULL DEFAULT '',
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_projects_status ON projects (status);
