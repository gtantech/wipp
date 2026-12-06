-- name: InsertActivity :one
INSERT INTO activities (id, project_id, disp_name, duration)
VALUES (?, ?, ?, ?)
RETURNING *;

-- name: FindAllActivitiesByProject :many
SELECT * FROM activities WHERE project_id = ?;

-- name: UpdateActivityDuration :one
UPDATE activities
SET 
    duration = ?
WHERE id = ?
RETURNING *;

-- name: UpdateActivityName :one
UPDATE activities
SET 
    disp_name = ?
WHERE id = ?
RETURNING *;

-- name: DeleteActivityById :one
DELETE FROM activities
WHERE id = ?
RETURNING *;