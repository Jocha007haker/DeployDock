DROP TABLE IF EXISTS settings;
DROP TABLE IF EXISTS system_logs;
DROP TABLE IF EXISTS notifications;
DROP TABLE IF EXISTS backups;
DROP TABLE IF EXISTS deployments;

ALTER TABLE applications
    DROP COLUMN IF EXISTS last_deployed_at,
    DROP COLUMN IF EXISTS env_vars,
    DROP COLUMN IF EXISTS port,
    DROP COLUMN IF EXISTS compose_path,
    DROP COLUMN IF EXISTS branch;
