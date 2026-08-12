# MySpace Go

Go modular-monolith migration.

## Run locally

Install tooling once with `task setup`, then run `task dev`. It starts PostgreSQL, Redis, applies migrations, and starts both the API and worker. The API is available at `http://localhost:8080/health`.

Use `task dev:up` to run in the background, `task dev:logs` to follow service logs, and `task dev:down` to stop it. `task dev:reset` also removes the local PostgreSQL volume.
