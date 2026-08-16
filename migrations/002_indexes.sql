CREATE INDEX IF NOT EXISTS idx_tasks_project_status ON tasks(project_id,status) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_tasks_creator ON tasks(creator_id,created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_tasks_tags ON tasks USING gin(tags);
CREATE INDEX IF NOT EXISTS idx_comments_task_time ON comments(task_id,created_at);
CREATE INDEX IF NOT EXISTS idx_audit_project_time ON audit_events(project_id,created_at DESC);
CREATE INDEX IF NOT EXISTS idx_refresh_family ON refresh_tokens(family_id) WHERE revoked_at IS NULL;
