-- name: FindAllProjects :many
SELECT * FROM projects;

-- name: FindProjectById :one
SELECT * FROM projects
WHERE id = ?;

-- name: InsertProject :one
INSERT INTO projects (id, disp_name) VALUES (?, ?)
RETURNING *;

-- name: UpdateProjectName :one
UPDATE projects
SET 
    disp_name = ?
WHERE id = ?
RETURNING *;

-- name: DeleteProjectById :one
DELETE FROM projects
WHERE id = ?
RETURNING *;