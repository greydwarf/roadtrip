-- +goose Up
CREATE TABLE users (
    google_sub TEXT PRIMARY KEY,
    email TEXT NOT NULL,
    display_name TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE sessions (
    id TEXT PRIMARY KEY,
    user_google_sub TEXT NOT NULL REFERENCES users(google_sub) ON DELETE CASCADE,
    expires_at INTEGER NOT NULL,
    created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX sessions_expires_at_idx ON sessions(expires_at);

CREATE TABLE trips (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL CHECK (length(name) BETWEEN 1 AND 100),
    creator_google_sub TEXT NOT NULL REFERENCES users(google_sub),
    created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE participants (
    trip_id TEXT NOT NULL REFERENCES trips(id) ON DELETE CASCADE,
    user_google_sub TEXT NOT NULL REFERENCES users(google_sub),
    joined_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (trip_id, user_google_sub)
);

-- +goose Down
DROP TABLE participants;
DROP TABLE trips;
DROP TABLE sessions;
DROP TABLE users;
