CREATE TABLE features (
    id               UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id       UUID        NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    epic_id          UUID        REFERENCES epics (id) ON DELETE SET NULL,
    type             TEXT        NOT NULL CHECK (type IN ('feature', 'phase')),
    name             TEXT        NOT NULL,
    description      TEXT        NOT NULL DEFAULT '',
    status           TEXT        NOT NULL DEFAULT 'not_started'
                                 CHECK (status IN ('not_started', 'in_progress', 'completed', 'failed')),
    success_criteria TEXT        NOT NULL DEFAULT '',
    testing_criteria TEXT        NOT NULL DEFAULT '',
    notes            TEXT        NOT NULL DEFAULT '',
    order_index      INTEGER     NOT NULL,
    branch_name      TEXT,
    base_branch      TEXT,
    commit_hash      TEXT,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_features_project_id    ON features (project_id);
CREATE INDEX idx_features_epic_id       ON features (epic_id);
CREATE INDEX idx_features_project_status ON features (project_id, status);
CREATE INDEX idx_features_order         ON features (project_id, order_index);
