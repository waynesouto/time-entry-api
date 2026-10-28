ALTER TABLE user_permissions
RENAME COLUMN resource_id TO project_id;

ALTER TABLE user_permissions
ADD CONSTRAINT fk_user_permissions_project FOREIGN KEY (project_id) REFERENCES projects (id) ON DELETE CASCADE;