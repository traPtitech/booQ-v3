-- name: GetOwnership :one
SELECT o.*
FROM ownerships AS o
JOIN items AS i ON i.id = o.item_id
WHERE o.item_id = ? AND o.owner_kind = ? AND o.owner_id = ?
  AND i.deleted_at IS NULL;

-- name: ListItemOwnerships :many
SELECT o.*
FROM ownerships AS o
JOIN items AS i ON i.id = o.item_id
WHERE o.item_id = ? AND i.deleted_at IS NULL
ORDER BY o.owner_kind, o.owner_id;

-- name: LockOwnership :one
SELECT owner_id FROM ownerships
WHERE item_id = ? AND owner_kind = ? AND owner_id = ?
FOR UPDATE;

-- name: CreateOwnership :exec
INSERT INTO ownerships (item_id, owner_kind, owner_id, quantity, policy, memo)
VALUES (?, ?, ?, ?, ?, ?);

-- name: UpdateOwnership :exec
UPDATE ownerships
SET quantity = ?, policy = ?, memo = ?
WHERE item_id = ? AND owner_kind = ? AND owner_id = ?;

-- name: DeleteOwnership :exec
DELETE FROM ownerships
WHERE item_id = ? AND owner_kind = ? AND owner_id = ?;
