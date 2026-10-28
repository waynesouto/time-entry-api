ALTER TABLE user_permissions
RENAME COLUMN project_id TO resource_id;

ALTER TABLE user_permissions
DROP CONSTRAINT fk_user_permissions_project;