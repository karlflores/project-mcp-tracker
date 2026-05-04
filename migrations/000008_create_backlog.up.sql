CREATE TABLE backlog_items (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id  UUID        NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    feature_id  UUID        REFERENCES features (id) ON DELETE SET NULL,
    title       TEXT        NOT NULL,
    description TEXT        NOT NULL DEFAULT '',
    type        TEXT        NOT NULL DEFAULT 'feature'
                            CHECK (type IN ('bug', 'feature', 'improvement', 'tech_debt', 'question')),
    priority    TEXT        NOT NULL DEFAULT 'medium'
                            CHECK (priority IN ('low', 'medium', 'high', 'critical')),
    status      TEXT        NOT NULL DEFAULT 'open'
                            CHECK (status IN ('open', 'in_progress', 'resolved', 'wont_fix')),
    source      TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_backlog_project_id       ON backlog_items (project_id);
CREATE INDEX idx_backlog_project_status   ON backlog_items (project_id, status);
CREATE INDEX idx_backlog_project_priority ON backlog_items (project_id, priority);
CREATE INDEX idx_backlog_feature_id       ON backlog_items (feature_id);
