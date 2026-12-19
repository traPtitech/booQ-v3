-- name: GetTransactionRequest :one
SELECT * FROM transaction_requests WHERE id = ?;

-- name: ListTransactionRequests :many
SELECT * FROM transaction_requests
WHERE (sqlc.narg(item_id) IS NULL OR item_id = sqlc.narg(item_id))
  AND (sqlc.narg(owner_kind) IS NULL OR owner_kind = sqlc.narg(owner_kind))
  AND (sqlc.narg(owner_id) IS NULL OR owner_id = sqlc.narg(owner_id))
  AND (sqlc.narg(borrower_id) IS NULL OR borrower_id = sqlc.narg(borrower_id))
  AND (sqlc.narg(status) IS NULL OR status = sqlc.narg(status))
ORDER BY created_at DESC, id;

-- name: HasPendingRequest :one
SELECT EXISTS (
    SELECT 1 FROM transaction_requests
    WHERE item_id = ? AND owner_kind = ? AND owner_id = ? AND status = 'pending'
) AS pending;

-- name: CreateTransactionRequest :execrows
INSERT INTO transaction_requests (
    id, item_id, owner_kind, owner_id, borrower_id, quantity, purpose,
    due_at, borrow_in_club_room, status, created_at, reply_message
)
SELECT sqlc.arg(id), o.item_id, o.owner_kind, o.owner_id, sqlc.arg(borrower_id),
       sqlc.arg(quantity), sqlc.arg(purpose), sqlc.arg(due_at), sqlc.arg(borrow_in_club_room),
       'pending', sqlc.arg(created_at), ''
FROM ownerships o JOIN items i ON i.id = o.item_id
WHERE o.item_id = ? AND o.owner_kind = ? AND o.owner_id = ? AND i.deleted_at IS NULL;

-- name: UpdateTransactionRequest :execrows
UPDATE transaction_requests
SET status = ?, decided_at = ?, decided_by = ?, reply_message = ?
WHERE id = ? AND status = 'pending';
