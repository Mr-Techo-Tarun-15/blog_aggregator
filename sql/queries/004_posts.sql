-- name: GetPosts :many
SELECT posts.*
FROM posts
LIMIT $1;