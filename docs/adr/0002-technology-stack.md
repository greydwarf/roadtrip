# Technology stack

Roadtrip will use Angular with TypeScript for the web client and Go for the backend. The backend will expose a JSON REST API using Go's `net/http`; Caddy will serve the Angular application, route `/api` to the backend on the same origin, and terminate HTTPS. The browser will use an opaque, secure, HTTP-only session cookie, with session state stored server-side in SQLite.

SQLite will hold application data in a persistent file on the application host. The Go service will use `sqlc` to generate typed query methods from SQL and a SQLite driver. Schema changes will use versioned SQL migration files run as a one-off deployment step. The SQLite deployment and migration details are recorded in [ADR-0003](0003-deployment-providers-and-migrations.md).

Production will run the application services with Docker Compose on a managed VM, with the SQLite database stored in a persistent volume on that host. Google authorization for sign-in will request identity only; the Trip creator will grant YouTube access separately at finalization. YouTube refresh tokens will be encrypted before being stored in SQLite, so playlist creation can be retried without keeping Google access tokens in the browser.

This keeps the browser and backend on one origin, preserves explicit SQL and relational constraints, and uses Compose for a straightforward deployment with a small resource footprint. SQLite makes the application single-instance and places backup responsibility on the deployment. ADR-0003 records the hosting and migration decisions.
