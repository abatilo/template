-- name: ListNotebooks :many
SELECT id, title, body, created_at, updated_at
FROM notebooks
ORDER BY created_at DESC;

-- name: GetNotebook :one
SELECT id, title, body, created_at, updated_at
FROM notebooks
WHERE id = $1;

-- name: CreateNotebook :one
INSERT INTO notebooks (title, body)
VALUES ($1, $2)
RETURNING id, title, body, created_at, updated_at;

-- name: UpdateNotebook :one
UPDATE notebooks
SET title = $2, body = $3, updated_at = now()
WHERE id = $1
RETURNING id, title, body, created_at, updated_at;

-- name: DeleteNotebook :exec
DELETE FROM notebooks WHERE id = $1;
