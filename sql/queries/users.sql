-- name: CreateUser :one
INSERT INTO users (id, email, hashed_password, created_at, updated_at)
VALUES (gen_random_uuid(), $1, $2, now(), now())
RETURNING *;

-- name: DeleteUsers :exec
DELETE from users;

-- name: GetUserPassword :one
SELECT * from users where email = $1;

-- name: UpdateUser :one
UPDATE users
SET email = $2, hashed_password = $3, updated_at = now()
WHERE id = $1
RETURNING *;

-- name: UpgradeUserToChirpyRed :one
UPDATE users
SET is_chirpy_red = true
where id = $1
RETURNING *;
