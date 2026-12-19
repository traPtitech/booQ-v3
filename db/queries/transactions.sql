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

-- name: GetTransaction :one
SELECT * FROM transactions WHERE id = ?;

-- name: ListTransactions :many
SELECT * FROM transactions
WHERE sqlc.narg(item_id) IS NULL OR item_id = sqlc.narg(item_id)
ORDER BY checked_out_at DESC, id;

-- name: SumBorrowedQuantity :one
SELECT CAST(COALESCE(SUM(quantity), 0) AS SIGNED) AS borrowed
FROM transactions
WHERE item_id = ? AND owner_kind = ? AND owner_id = ?
  AND status = 'borrowed';

-- name: CreateTransaction :execrows
INSERT INTO transactions (
    id, item_id, owner_kind, owner_id, borrower_id, quantity, purpose,
    due_at, borrow_in_club_room, request_id, status, checked_out_at, return_message
)
SELECT sqlc.arg(id), o.item_id, o.owner_kind, o.owner_id, sqlc.arg(borrower_id),
       sqlc.arg(quantity), sqlc.arg(purpose), sqlc.arg(due_at), sqlc.arg(borrow_in_club_room),
       sqlc.narg(request_id), 'borrowed', sqlc.arg(checked_out_at), ''
FROM ownerships o JOIN items i ON i.id = o.item_id
WHERE o.item_id = ? AND o.owner_kind = ? AND o.owner_id = ? AND i.deleted_at IS NULL;

-- name: UpdateTransactionAsReturned :execrows
UPDATE transactions
SET status = 'returned', returned_at = ?, return_message = ?
WHERE id = ? AND status = 'borrowed';
