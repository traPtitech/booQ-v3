-- name: IsItemInUse :one
SELECT EXISTS (
    SELECT 1 FROM transactions AS t WHERE t.item_id = sqlc.arg(item_id) AND t.status = 'borrowed'
) OR EXISTS (
    SELECT 1 FROM transaction_requests AS r WHERE r.item_id = sqlc.arg(item_id) AND r.status = 'pending'
) AS in_use;

-- name: IsOwnershipInUse :one
SELECT EXISTS (
    SELECT 1 FROM transactions AS t
    WHERE t.item_id = o.item_id AND t.owner_kind = o.owner_kind
      AND t.owner_id = o.owner_id AND t.status = 'borrowed'
) OR EXISTS (
    SELECT 1 FROM transaction_requests AS r
    WHERE r.item_id = o.item_id AND r.owner_kind = o.owner_kind
      AND r.owner_id = o.owner_id AND r.status = 'pending'
) AS in_use
FROM ownerships AS o
WHERE o.item_id = ? AND o.owner_kind = ? AND o.owner_id = ?;
