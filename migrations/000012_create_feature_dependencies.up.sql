CREATE TABLE feature_dependencies (
    from_feature_id UUID NOT NULL REFERENCES features(id) ON DELETE CASCADE,
    to_feature_id   UUID NOT NULL REFERENCES features(id) ON DELETE CASCADE,
    kind            TEXT NOT NULL DEFAULT 'blocks' CHECK (kind IN ('blocks','relates_to')),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (from_feature_id, to_feature_id),
    CHECK (from_feature_id <> to_feature_id)
);
CREATE INDEX idx_feature_deps_from ON feature_dependencies(from_feature_id);
CREATE INDEX idx_feature_deps_to   ON feature_dependencies(to_feature_id);
