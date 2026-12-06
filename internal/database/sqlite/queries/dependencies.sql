-- name: InsertDependency :one
INSERT INTO dependencies (id, project_id, relationship, predecessor_activity_id, successor_activity_id, lag) 
VALUES (?, ?, ?, ?, ?, ?)
RETURNING *;

-- name: FindAllDependenciesByProject :many
SELECT * FROM dependencies WHERE project_id = ?;

-- name: FindAllPredecessorNamesByProjectId :many
SELECT
    d.id AS dependency_id,
    d.relationship,
    d.successor_activity_id AS successor_activity_id,
    predecessor.id AS predecessor_activity_id,
    predecessor.disp_name AS predecessor_activity_name
FROM dependencies d
JOIN activities predecessor
    ON predecessor.id = d.predecessor_activity_id
   AND predecessor.project_id = d.project_id
WHERE d.project_id = ?;

-- name: DeleteDependenciesByPredecessorIdAndSuccessorId :one
DELETE FROM dependencies
WHERE successor_activity_id = ? and predecessor_activity_id = ?
RETURNING *;