-- name: GetItemByID :one
SELECT i.*, b.isbn
FROM items AS i
LEFT JOIN item_isbns AS b ON b.item_id = i.id
WHERE i.id = ? AND i.deleted_at IS NULL;

-- name: LockItem :one
SELECT id FROM items
WHERE id = ? AND deleted_at IS NULL
FOR UPDATE;

-- name: CreateItem :execresult
INSERT INTO items (name, description, img_url, created_at, updated_at)
VALUES (?, ?, ?, ?, ?);

-- name: UpdateItem :exec
UPDATE items
SET name = ?, description = ?, img_url = ?, updated_at = ?
WHERE id = ? AND deleted_at IS NULL;

-- name: DeleteItem :exec
UPDATE items
SET deleted_at = ?, updated_at = ?
WHERE id = ? AND deleted_at IS NULL;

-- name: SetItemISBN :exec
INSERT INTO item_isbns (item_id, isbn) VALUES (?, ?)
ON DUPLICATE KEY UPDATE isbn = VALUES(isbn);

-- name: DeleteItemISBN :exec
DELETE FROM item_isbns WHERE item_id = ?;

-- name: ListItemTags :many
SELECT name FROM tags WHERE item_id = ? ORDER BY name;

-- name: CreateItemTag :exec
INSERT INTO tags (item_id, name) VALUES (?, ?);

-- name: DeleteItemTags :exec
DELETE FROM tags WHERE item_id = ?;

-- name: ListItemComments :many
SELECT * FROM comments
WHERE item_id = ? AND deleted_at IS NULL
ORDER BY created_at, id;

-- name: ListItemLikes :many
SELECT * FROM likes WHERE item_id = ? ORDER BY user_id;

-- name: ListItemOwnerships :many
SELECT * FROM ownerships WHERE item_id = ? ORDER BY owner_kind, owner_id;

-- name: LockItemOwnerships :many
SELECT owner_id FROM ownerships WHERE item_id = ? FOR UPDATE;

-- name: IsItemInUse :one
SELECT EXISTS (
    SELECT 1 FROM transactions AS t WHERE t.item_id = sqlc.arg(item_id) AND t.status = 'borrowed'
) OR EXISTS (
    SELECT 1 FROM transaction_requests AS r WHERE r.item_id = sqlc.arg(item_id) AND r.status = 'pending'
) AS in_use;
