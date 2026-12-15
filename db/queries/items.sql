-- name: GetItemByID :one
SELECT *
FROM items
WHERE id = ?
  AND deleted_at IS NULL;
