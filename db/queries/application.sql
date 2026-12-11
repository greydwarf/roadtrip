-- name: UpsertUser :exec
INSERT INTO users (google_sub, email, display_name)
VALUES (sqlc.arg(google_sub), sqlc.arg(email), sqlc.arg(display_name))
ON CONFLICT (google_sub) DO UPDATE
SET email = excluded.email,
    display_name = excluded.display_name;

-- name: CreateSession :exec
INSERT INTO sessions (id, user_google_sub, expires_at)
VALUES (sqlc.arg(id), sqlc.arg(user_google_sub), sqlc.arg(expires_at));

-- name: GetCurrentUser :one
SELECT u.google_sub, u.email, u.display_name
FROM sessions AS s
JOIN users AS u ON u.google_sub = s.user_google_sub
WHERE s.id = sqlc.arg(session_id)
  AND s.expires_at > sqlc.arg(now_unix);

-- name: DeleteSession :exec
DELETE FROM sessions
WHERE id = sqlc.arg(id);

-- name: ListTrips :many
SELECT t.id, t.name, t.created_at
FROM trips AS t
JOIN participants AS p ON p.trip_id = t.id
WHERE p.user_google_sub = sqlc.arg(user_google_sub)
ORDER BY t.created_at DESC;

-- name: CreateTrip :exec
INSERT INTO trips (id, name, creator_google_sub)
VALUES (sqlc.arg(id), sqlc.arg(name), sqlc.arg(creator_google_sub));

-- name: CreateParticipant :exec
INSERT INTO participants (trip_id, user_google_sub)
VALUES (sqlc.arg(trip_id), sqlc.arg(user_google_sub));
