CREATE TABLE documents (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID        NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
    type       TEXT        NOT NULL DEFAULT 'general'
                           CHECK (type IN ('coding_style', 'architecture', 'paradigm', 'pattern', 'general')),
    title      TEXT        NOT NULL,
    content    TEXT        NOT NULL DEFAULT '',
    tags       TEXT[]      NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_documents_project_id   ON documents (project_id);
CREATE INDEX idx_documents_project_type ON documents (project_id, type);
CREATE INDEX idx_documents_tags         ON documents USING GIN (tags);
CREATE INDEX idx_documents_fts          ON documents USING GIN (
    to_tsvector('english', title || ' ' || content)
);
