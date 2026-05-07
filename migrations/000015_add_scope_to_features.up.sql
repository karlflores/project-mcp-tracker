ALTER TABLE features ADD COLUMN scope TEXT NOT NULL DEFAULT '';

CREATE INDEX idx_features_scope ON features (project_id, scope) WHERE scope != '';
