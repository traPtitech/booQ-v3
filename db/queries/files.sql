-- name: CreateFile :exec
INSERT INTO files (id, name, mime_type, created_at)
VALUES (?, ?, ?, ?);

-- name: GetFile :one
SELECT * FROM files WHERE id = ?;
