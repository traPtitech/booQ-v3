-- name: GetGroup :many
SELECT g.id, a.user_id
FROM owner_groups AS g
LEFT JOIN group_admins AS a ON a.group_id = g.id
WHERE g.id = ?
ORDER BY a.user_id;

-- name: ListGroups :many
SELECT g.id, a.user_id
FROM owner_groups AS g
LEFT JOIN group_admins AS a ON a.group_id = g.id
ORDER BY g.id, a.user_id;

-- name: ListGroupsByAdminID :many
SELECT g.id, a.user_id
FROM owner_groups AS g
LEFT JOIN group_admins AS a ON a.group_id = g.id
WHERE EXISTS (
    SELECT 1 FROM group_admins AS member
    WHERE member.group_id = g.id AND member.user_id = sqlc.arg(admin_id)
)
ORDER BY g.id, a.user_id;

-- name: CreateGroup :exec
INSERT INTO owner_groups (id) VALUES (?);

-- name: AddGroupAdmin :execrows
INSERT INTO group_admins (group_id, user_id)
SELECT id, sqlc.arg(user_id) FROM owner_groups WHERE id = sqlc.arg(group_id);

-- name: RemoveGroupAdmin :execrows
DELETE FROM group_admins WHERE group_id = ? AND user_id = ?;
