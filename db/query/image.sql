-- name: CreateImage :one
INSERT INTO images (
    filename,
    path,
    size
) VALUES (
    $1, $2, $3
)
RETURNING *;


-- name: GetImage :one
SELECT *
FROM images
WHERE id = $1
  AND deleted_at IS NULL
LIMIT 1;


-- name: ListImages :many
SELECT *
FROM images
ORDER BY created_at DESC;


-- name: DeleteImage :exec
UPDATE images
SET deleted_at = now()
WHERE id = $1
  AND deleted_at IS NULL;