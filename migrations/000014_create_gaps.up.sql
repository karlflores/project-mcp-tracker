CREATE TABLE gaps (
    id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id   UUID        NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    title        TEXT        NOT NULL,
    description  TEXT        NOT NULL DEFAULT '',
    kind         TEXT        NOT NULL DEFAULT 'unknown'
                             CHECK (kind IN ('technical','process','scope','dependency','performance','security','unknown')),
    status       TEXT        NOT NULL DEFAULT 'open'
                             CHECK (status IN ('open','acknowledged','resolved','wont_fix')),
    priority     TEXT        NOT NULL DEFAULT 'medium'
                             CHECK (priority IN ('low','medium','high','critical')),
    source       TEXT        NOT NULL DEFAULT 'agent'
                             CHECK (source IN ('agent','user','graph_analysis')),
    feature_id   UUID        REFERENCES features(id) ON DELETE SET NULL,
    task_id      UUID        REFERENCES tasks(id) ON DELETE SET NULL,
    user_story_id UUID       REFERENCES user_stories(id) ON DELETE SET NULL,
    epic_id      UUID        REFERENCES epics(id) ON DELETE SET NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_gaps_project_id ON gaps(project_id);
CREATE INDEX idx_gaps_status     ON gaps(project_id, status);
CREATE INDEX idx_gaps_feature_id ON gaps(feature_id) WHERE feature_id IS NOT NULL;
CREATE INDEX idx_gaps_task_id    ON gaps(task_id)    WHERE task_id    IS NOT NULL;
