ALTER TABLE tasks
    ADD COLUMN user_story_id UUID REFERENCES user_stories (id) ON DELETE SET NULL;

CREATE INDEX idx_tasks_user_story_id ON tasks (user_story_id) WHERE user_story_id IS NOT NULL;
