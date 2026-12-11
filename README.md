# Roadtrip

Roadtrip is an Angular web client and Go JSON API for collaboratively planning a trip playlist.

## Local development

Requirements: Docker Compose, Go, Node.js 22 or newer, and npm. Install sqlc to regenerate typed query bindings.

1. Copy `.env.example` to `.env`.
2. Generate a 32-byte key for `YOUTUBE_TOKEN_ENCRYPTION_KEY`, for example with `openssl rand -base64 32`, and put it in `.env`.
3. Run `make dev` to start the Angular static app, Go API, and Caddy. Caddy serves the app at `https://localhost` and routes `/api` to the backend. For local HTTPS, trust Caddy's local root certificate on your device.
4. In another terminal, run `make migrate` to apply pending schema migrations. The SQLite file is kept in the `roadtrip_data` Docker volume.

Google sign-in uses OpenID Connect identity scopes only. In Google Cloud, configure an OAuth web client with the authorized redirect URI `https://YOUR_DOMAIN/api/auth/google/callback`; put its client ID and secret in `.env`. Set `PUBLIC_ORIGIN` to the exact HTTPS site origin (use `https://localhost` for local Caddy). The app stores opaque sessions in SQLite and sends them in a Secure, HttpOnly cookie. `GET /api/health` checks database connectivity. Angular and JSON API routes share the same origin.

After applying migrations, signed-in users can create named trips. The creator is automatically recorded as a participant. Trips persist across sessions and appear on the home page when the creator returns.

## Database and migrations

Roadtrip uses SQLite at `DATABASE_PATH`, defaulting to `/var/lib/roadtrip/roadtrip.db` in the container. Docker Compose mounts the persistent `roadtrip_data` volume at `/var/lib/roadtrip`; the database is not stored in the container's writable layer. The API uses a single SQLite connection with foreign keys enabled.

Add versioned SQL migrations to `db/migrations` and sqlc queries to `db/queries`, then run `make sqlc`. Generated `database/sql` query bindings are written to `internal/db`. Run `make migrate` locally or `docker compose run --rm --entrypoint /usr/local/bin/migrate api` in production to apply pending migrations.

## Production deployment

The deployment target is an AWS Lightsail Linux VM running Docker Compose. No database service or database network credentials are required. Configure DNS to the VM and allow inbound ports 80 and 443; Caddy obtains and renews HTTPS certificates for `PUBLIC_DOMAIN`.

On the VM, install Docker Engine and the Compose plugin, deploy this repository, and create an untracked `.env` containing:

```dotenv
PUBLIC_DOMAIN=roadtrip.example.com
PUBLIC_ORIGIN=https://roadtrip.example.com
DATABASE_PATH=/var/lib/roadtrip/roadtrip.db
YOUTUBE_TOKEN_ENCRYPTION_KEY=BASE64_ENCODED_32_BYTE_KEY
GOOGLE_CLIENT_ID=...
GOOGLE_CLIENT_SECRET=...
SPOTIFY_CLIENT_ID=...
SPOTIFY_CLIENT_SECRET=...
```

Preserve the encryption key across deployments and rotate it only with an explicit data re-encryption plan. Do not add `.env` to source control. The `roadtrip_data` volume holds the database across container replacements. Enable daily automatic snapshots for the production Lightsail instance; the instance snapshot includes the system disk that stores this volume and any disks attached to the instance. Lightsail retains the latest seven automatic snapshots and deletes them with the source instance, so keep a manual snapshot before deleting or replacing it. Verify recovery by restoring a snapshot to a separate instance and confirming that Roadtrip can read the database.

For each release, build the images, run migrations, then start the updated services:

```sh
docker compose build
docker compose run --rm --entrypoint /usr/local/bin/migrate api
docker compose up -d
```

This changes the database format from PostgreSQL to SQLite. Compose no longer starts or connects to PostgreSQL, and the application will use a new SQLite volume. Existing PostgreSQL data is not imported automatically; preserve and migrate any data you need before switching production traffic.
