CREATE TABLE user_stories (
    id                  UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    feature_id          UUID        NOT NULL REFERENCES features (id) ON DELETE CASCADE,
    title               TEXT        NOT NULL,
    description         TEXT        NOT NULL DEFAULT '',
    acceptance_criteria TEXT        NOT NULL DEFAULT '',
    order_index         INTEGER     NOT NULL,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_user_stories_feature_id ON user_stories (feature_id);
CREATE INDEX idx_user_stories_order      ON user_stories (feature_id, order_index);
