-- name: CreateUser :one
INSERT INTO users (id, created_at, updated_at, name)
VALUES ($1, $2, $3, $4)
RETURNING *;
-- name: GetUser :one
SELECT id,
    created_at,
    updated_at,
    name
FROM users
WHERE name = $1;
-- name: DeleteAllUsers :exec
DELETE FROM users;
-- name: GetAllUsers :many
SELECT id,
    created_at,
    updated_at,
    name
FROM users;
-- name: CreateFeed :one
INSERT INTO feeds (id, created_at, updated_at, name, url, user_id)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;
-- name: GetAllFeeds :many
SELECT 
    feeds.name AS feed_name,
    feeds.url AS feed_url,
    users.name AS user_name
FROM feeds
INNER JOIN users ON feeds.user_id = users.id;