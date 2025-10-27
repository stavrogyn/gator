-- name: CreateFeedFollow :one
WITH inserted AS (
    INSERT INTO feed_follow (id, created_at, updated_at, feed_id, user_id)
    VALUES ($1, $2, $3, $4, $5)
    RETURNING *
)
SELECT 
    i.id,
    i.created_at,
    i.updated_at,
    i.feed_id,
    i.user_id,
    f.name AS feed_name,
    f.url AS feed_url,
    u.name AS user_name
FROM inserted i
JOIN feeds f ON i.feed_id = f.id
JOIN users u ON i.user_id = u.id;


-- name: GetFeedFollowsByUserID :many
SELECT
    feed_follow.id,
    feed_follow.created_at,
    feed_follow.updated_at,
    feeds.name,
    feeds.url,
    users.name
FROM feed_follow
JOIN feeds ON feed_follow.feed_id = feeds.id
JOIN users ON feed_follow.user_id = users.id
WHERE 
    feed_follow.user_id = $1;

-- name: DeleteFeedFollowByUserIDAndFeedID :exec
DELETE FROM feed_follow WHERE user_id = $1 AND feed_id = $2;
