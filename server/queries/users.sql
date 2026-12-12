-- name: CreateUser :one
INSERT INTO users (google_sub, email)
VALUES ($1, $2)
RETURNING id, google_sub, email, created_at;

-- name: GetUserByGoogleSub :one
SELECT id, google_sub, email, created_at
FROM users
WHERE google_sub = $1;
