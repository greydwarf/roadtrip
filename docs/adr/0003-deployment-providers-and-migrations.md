# Deployment storage and migration tool

## Status

Accepted

## Decision

- Run the Docker Compose application on an AWS Lightsail Linux instance.
- Store application data in SQLite on the Lightsail instance. Keep the database file in a dedicated persistent Docker volume mounted at `/var/lib/roadtrip`; configure the API with the database file path. Do not provision a separate database service.
- Use Goose with sequential, versioned SQL files under `db/migrations`. Run migrations as a one-off Compose task before updating the application.
- Use the same SQLite file-based setup for local development and production. Local development keeps the file in a Docker volume; production keeps it in the persistent application data volume.
- Enable daily automatic Lightsail snapshots for the production instance. The SQLite file is in the persistent Docker volume on the instance's system disk, which is included in the instance snapshot.
- Verify recovery by restoring a snapshot to a separate instance and confirming the app can read the SQLite database. Keep a snapshot manually before deleting the production instance, because automatic snapshots are removed with their source resource.

## Rationale

Lightsail keeps the Docker Compose deployment shape while SQLite removes the separate database service, network connection, managed database instance, and associated credentials. A file-backed database uses fewer resources and is simpler to operate for the current scale. Daily Lightsail snapshots provide a low-maintenance, whole-instance recovery point; restoring one brings back the instance as well as its database, rather than providing a database-only restore. Automatic snapshots retain the latest seven daily copies and are deleted with their source instance, so keep a manual snapshot before replacing or deleting that instance. Goose continues to provide ordered, versioned SQL migrations.

## References

- [Amazon Lightsail instances](https://docs.aws.amazon.com/lightsail/latest/userguide/amazon-lightsail-instances.html)
- [Lightsail automatic snapshots](https://docs.aws.amazon.com/lightsail/latest/userguide/amazon-lightsail-configuring-automatic-snapshots.html)
- [Restore Lightsail instances from snapshots](https://docs.aws.amazon.com/lightsail/latest/userguide/lightsail-how-to-create-instance-from-snapshot.html)
- [Goose documentation](https://pressly.github.io/goose/)
