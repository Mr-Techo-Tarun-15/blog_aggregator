-- name: CreatePost :one
INSERT INTO posts (id, created_at, updated_at, title, content, feed_id)
VALUES ($1, $2, $3, $4, $5, $6);