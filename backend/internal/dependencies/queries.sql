-- name: CreateDependency :exec
INSERT INTO dependencies (name, version, openssf_score, last_updated_at)
VALUES (?, ?, ?, ?);

-- name: GetDependency :one
SELECT name, version, openssf_score, last_updated_at
  FROM dependencies
 WHERE name = ?
   AND COALESCE(version, '') = COALESCE(?, '');

-- name: UpdateDependencyScore :execrows
UPDATE dependencies
   SET openssf_score = ?,
       last_updated_at = ?
 WHERE name = ?
   AND COALESCE(version, '') = COALESCE(?, '');

-- name: DeleteDependency :execrows
DELETE FROM dependencies
 WHERE name = ?
   AND COALESCE(version, '') = COALESCE(?, '');

-- name: ListDependencies :many
SELECT name,
       version,
       openssf_score,
       last_updated_at
  FROM dependencies
 WHERE (sqlc.narg('name_like') IS NULL OR LOWER(name) LIKE sqlc.narg('name_like'))
   AND (sqlc.narg('min_score') IS NULL OR openssf_score >= sqlc.narg('min_score'))
 LIMIT sqlc.arg('limit_val')
OFFSET sqlc.arg('offset_val');

-- name: CountDependencies :one
SELECT COUNT(*)
  FROM dependencies
 WHERE (sqlc.narg('name_like') IS NULL OR LOWER(name) LIKE sqlc.narg('name_like'))
   AND (sqlc.narg('min_score') IS NULL OR openssf_score >= sqlc.narg('min_score'));
