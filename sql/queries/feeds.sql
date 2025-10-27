-- name: CreateFeed :one
INSERT INTO feeds (id, created_at, updated_at, url, user_id, name)
VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6
)
RETURNING *;

-- name: GetFeeds :many
SELECT feeds.name, feeds.url, users.name FROM feeds LEFT JOIN users on feeds.user_id = users.id;


-- name: GetFeedByURL :one
SELECT * FROM feeds WHERE url = $1;

-- name: MarkFeedAsFetched :exec
UPDATE feeds SET last_fetched_at = CURRENT_TIMESTAMP, updated_at = CURRENT_TIMESTAMP WHERE id = $1;

-- name: GetNextFeedToFetch :one
SELECT * FROM feeds 
WHERE last_fetched_at IS NULL OR last_fetched_at < NOW() - INTERVAL '15 seconds' 
ORDER BY last_fetched_at ASC NULLS FIRST 
LIMIT 1;
