-- name: FeedFromURL :one
SELECT *
FROM feeds
WHERE url = $1;