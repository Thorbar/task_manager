-- Run ONCE on an existing v1 schema, after backing up and checking for duplicate
-- usernames or emails. Do not execute this on a fresh v2 schema.
-- SELECT username, COUNT(*) FROM users GROUP BY username HAVING COUNT(*) > 1;
-- SELECT email, COUNT(*) FROM users GROUP BY email HAVING COUNT(*) > 1;
ALTER TABLE users MODIFY email VARCHAR(254) NOT NULL;
ALTER TABLE users ADD UNIQUE KEY uq_users_username (username), ADD UNIQUE KEY uq_users_email (email);
-- Existing reset links are invalidated because v2 stores token digests.
UPDATE users SET password_reset_token = NULL, password_reset_expiration = NULL;
ALTER TABLE tasks ADD INDEX idx_user_tasks (user_id, created_at, id);
