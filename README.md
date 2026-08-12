# Avenly

Avenly is a developer companion that brings together upcoming coding contests, job discovery, coding-profile data, and developer news in one mobile-first application.

The repository is a Go modular monolith with a Flutter client. PostgreSQL stores durable data, Redis backs caching and Asynq jobs, and a separate worker process performs background sync work.

## Repository layout

```text
apps/api/       HTTP API and feature modules
apps/worker/    Asynq background worker
internal/       Shared configuration and infrastructure
migrations/     PostgreSQL schema migrations
infra/          Docker Compose, Dockerfile, Render blueprint
mobile/         Flutter application
docs/           Architecture, API, deployment, and OpenAPI docs
```

## Requirements

- Docker and Docker Compose
- Go 1.22+
- Flutter SDK, only when running the mobile app
- [Task](https://taskfile.dev/) for the developer commands below

## Quick start

```bash
git clone https://github.com/IamPritamAcharya/Avenly.git
cd Avenly
task setup
task dev
```

`task dev` starts PostgreSQL, Redis, applies database migrations, then starts the API and worker. The API is available at <http://localhost:8080>.

```bash
curl http://localhost:8080/health
curl http://localhost:8080/ready
```

Run in the background with `task dev:up`; inspect API and worker logs with `task dev:logs`; stop with `task dev:down`. `task dev:reset` also removes local PostgreSQL data.

## Configuration

Copy `.env.example` when running the Go processes outside Docker:

```bash
cp .env.example .env
```

`DATABASE_URL` and `REDIS_URL` are required by both the API and worker. Set `ADZUNA_APP_ID` and `ADZUNA_APP_KEY` before running job syncs. `AUTH_SECRET` protects manual sync requests when set. Do not commit `.env` files or credentials.

## Useful commands

```bash
task api          # Run only the API process
task worker       # Run only the worker process
task typecheck    # Compile packages and test files without running tests
task test         # Run Go tests
task lint         # Run golangci-lint
task check        # Format check, lint, vet, tests, and builds
task build        # Build API and worker binaries
task db:migrate   # Apply migrations using DATABASE_URL
task db:backup    # Create backup.sql using pg_dump
```

`task setup` installs `goimports`, `golangci-lint`, `govulncheck`, and Lefthook. The tracked hooks format staged Go files and run `go vet` before commits; they run `task check` before pushes.

## API

All application endpoints are versioned under `/api/v1`.

| Endpoint | Purpose |
| --- | --- |
| `GET /health` | Process liveness |
| `GET /ready` | PostgreSQL readiness |
| `GET /metrics` | Prometheus metrics |
| `GET /api/v1/contests` | Upcoming contests |
| `GET /api/v1/jobs/search` | Paginated job search |
| `POST /api/v1/jobs/sync` | Enqueue a job sync |
| `GET /api/v1/jobs/status` | Job-sync cursor and state |
| `GET /api/v1/news` | News feed |
| `GET /api/v1/leetcode/...` | LeetCode profile data |
| `GET /api/v1/gfg/heatmap/{handle}` | GFG activity heatmap |

See [docs/openapi.yaml](docs/openapi.yaml) and [docs/api.md](docs/api.md) for the API contract.

## Flutter app

The client lives in `mobile/` and calls the Go API. For an Android emulator:

```bash
cd mobile
flutter pub get
flutter run --dart-define=API_BASE_URL=http://10.0.2.2:8080
```

For a physical device, replace the URL with your computer's LAN IP, for example `http://192.168.1.10:8080`.

## Documentation

- [Architecture](docs/architecture.md)
- [Development](docs/development.md)
- [Database](docs/database.md)
- [Deployment](docs/deployment.md)
- [Migration report](docs/migration-report.md)

## Notes

The old Gemini-based news summarization pipeline is intentionally not part of Avenly. The application uses provider data, normalization, ranking, deduplication, and persistent storage instead.
