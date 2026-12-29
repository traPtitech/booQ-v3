-- name: CreateComment :execresult
INSERT INTO comments (item_id, user_id, text, created_at, updated_at)
VALUES (?, ?, ?, ?, ?);

-- name: GetCommentByID :one
SELECT *
FROM comments
WHERE id = ? AND deleted_at IS NULL;

-- name: ListItemComments :many
SELECT * FROM comments
WHERE item_id = ? AND deleted_at IS NULL
ORDER BY created_at, id;
