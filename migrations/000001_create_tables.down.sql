DROP INDEX IF EXISTS idx_tasks_created_at;
DROP INDEX IF EXISTS idx_tasks_type;
DROP INDEX IF EXISTS idx_tasks_user_id;

DROP TABLE IF EXISTS status_type;
DROP TABLE IF EXISTS task_type;
DROP TABLE IF EXISTS tasks;
DROP TABLE IF EXISTS users