DROP INDEX IF EXISTS idx_features_scope;

ALTER TABLE features DROP COLUMN IF EXISTS scope;
